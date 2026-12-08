// Package agent asks an LLM to argue with a learning-path order.
// A failed or invalid call does not change the path.
package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const reasonTimeout = "timeout"

// Skill is one step the model is allowed to place.
type Skill struct {
	ID       int
	Name     string
	Parent   string
	Position int
}

// KnownSkill is something the learner already has.
type KnownSkill struct {
	Name  string
	Level string
	Years string
}

// Input is the path the model may reorder.
type Input struct {
	Goal       string
	Experience string
	Skills     []Skill
	Known      []KnownSkill
	Simulate   string
}

// Result is either a usable order or a visible fallback.
type Result struct {
	Fallback bool
	Reason   string
	Attempts int
	Stance   string
	Argument string
	Order    []int
}

// Challenger reorders a path or explains why it could not.
type Challenger interface {
	Challenge(ctx context.Context, in Input) Result
}

// Client talks to the Anthropic Messages API.
type Client struct {
	BaseURL  string
	APIKey   string
	Model    string
	Timeout  time.Duration
	Attempts int
	HTTP     *http.Client
}

const anthropicVersion = "2026-10-21"

// FromEnv reads LLM_API_KEY, LLM_BASE_URL, LLM_MODEL, and LLM_TIMEOUT.
// The key is never written to disk by this package.
func FromEnv() *Client {
	timeout := 12 * time.Second
	if raw := os.Getenv("LLM_TIMEOUT"); raw != "" {
		if parsed, err := time.ParseDuration(raw); err == nil && parsed > 0 {
			timeout = parsed
		}
	}
	model := os.Getenv("LLM_MODEL")
	if model == "" {
		model = "claude-haiku-5-5"
	}
	base := os.Getenv("LLM_BASE_URL")
	if base == "" {
		base = "https://api.anthropic.com"
	}
	return &Client{
		BaseURL:  base,
		APIKey:   os.Getenv("LLM_API_KEY"),
		Model:    model,
		Timeout:  timeout,
		Attempts: 2,
		HTTP:     &http.Client{},
	}
}

// Challenge returns a reordering, or a fallback the page can show.
// It retries once on timeout, a 429 or 5xx response, or an order that is not the current path.
func (c *Client) Challenge(ctx context.Context, in Input) Result {
	attempts := c.attempts()
	if in.Simulate == "timeout" {
		return Result{
			Fallback: true,
			Attempts: attempts,
			Reason:   fmt.Sprintf("The LLM call timed out after %d attempts (%s each, simulated). Showing the taxonomy order.", attempts, c.timeout()),
		}
	}
	if strings.TrimSpace(c.APIKey) == "" {
		return Result{Fallback: true, Reason: "No LLM_API_KEY is set. Showing the taxonomy order."}
	}
	var last Result
	for attempt := 1; attempt <= attempts; attempt++ {
		result, retry := c.once(ctx, in)
		result.Attempts = attempt
		if !retry {
			return result
		}
		last = result
	}
	last.Attempts = attempts
	last.Fallback = true
	last.Order = nil
	last.Argument = ""
	last.Stance = ""
	if last.Reason == reasonTimeout {
		last.Reason = fmt.Sprintf("The LLM call timed out after %d attempts (%s each). Showing the taxonomy order.", attempts, c.timeout())
	} else if !strings.Contains(last.Reason, "attempt") {
		last.Reason = fmt.Sprintf("After %d attempts, the call still failed. %s", attempts, last.Reason)
	}
	return last
}

func (c *Client) once(ctx context.Context, in Input) (Result, bool) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout())
	defer cancel()

	body, err := json.Marshal(messageRequest{
		Model:     c.Model,
		MaxTokens: 800,
		System:    systemPrompt,
		Messages: []message{
			{Role: "user", Content: userPrompt(in)},
		},
	})
	if err != nil {
		return Result{Fallback: true, Reason: "Could not build the LLM request. Showing the taxonomy order."}, false
	}
	endpoint := strings.TrimRight(c.BaseURL, "/") + "/v1/messages"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return Result{Fallback: true, Reason: "Could not build the LLM request. Showing the taxonomy order."}, false
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("anthropic-version", anthropicVersion)

	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return Result{Reason: reasonTimeout}, true
		}
		return Result{Fallback: true, Reason: "The LLM call failed before a response. Showing the taxonomy order."}, true
	}
	defer resp.Body.Close()
	payload, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return Result{Fallback: true, Reason: fmt.Sprintf("The LLM rejected the API key (HTTP %d). Showing the taxonomy order.", resp.StatusCode)}, false
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
		return Result{Fallback: true, Reason: fmt.Sprintf("The LLM returned HTTP %d. Showing the taxonomy order.", resp.StatusCode)}, true
	case resp.StatusCode != http.StatusOK:
		return Result{Fallback: true, Reason: httpFailure(resp.StatusCode, payload, c.APIKey)}, false
	case readErr != nil:
		return Result{Fallback: true, Reason: "The LLM response could not be read. Showing the taxonomy order."}, true
	}

	reply, err := parseReply(payload)
	if err != nil || strings.TrimSpace(reply.Argument) == "" || !ValidOrder(reply.Order, skillIDs(in)) {
		return Result{Fallback: true, Reason: "The LLM order was not exactly the skills on this path. Showing the taxonomy order."}, true
	}
	stance := reply.Stance
	if stance != "agree" && stance != "disagree" {
		if equalIDs(reply.Order, skillIDs(in)) {
			stance = "agree"
		} else {
			stance = "disagree"
		}
	}
	return Result{Stance: stance, Argument: strings.TrimSpace(reply.Argument), Order: reply.Order}, false
}

func httpFailure(status int, payload []byte, apiKey string) string {
	reason := fmt.Sprintf("The LLM returned HTTP %d. Showing the taxonomy order.", status)
	detail := anthropicError(payload)
	if detail == "" || (apiKey != "" && strings.Contains(detail, apiKey)) {
		return reason
	}
	return fmt.Sprintf("The LLM returned HTTP %d: %s Showing the taxonomy order.", status, detail)
}

func anthropicError(payload []byte) string {
	var envelope struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return ""
	}
	message := strings.TrimSpace(envelope.Error.Message)
	if len(message) > 180 {
		message = message[:180]
	}
	return message
}

func (c *Client) attempts() int {
	if c.Attempts < 1 {
		return 2
	}
	return c.Attempts
}

func (c *Client) timeout() time.Duration {
	if c.Timeout <= 0 {
		return 12 * time.Second
	}
	return c.Timeout
}

// ValidOrder reports whether order is a permutation of want.
func ValidOrder(order, want []int) bool {
	if len(order) != len(want) || len(order) == 0 {
		return false
	}
	count := map[int]int{}
	for _, id := range want {
		count[id]++
	}
	for _, id := range order {
		count[id]--
		if count[id] < 0 {
			return false
		}
	}
	for _, left := range count {
		if left != 0 {
			return false
		}
	}
	return true
}

const systemPrompt = `You are a mentor arguing with the order of a learning path.
Reply with one JSON object and no markdown:
{"stance":"agree" or "disagree","argument":"2 to 4 sentences","order":[skill ids]}
The order must contain every given skill id exactly once. Do not invent ids.
Put the skill the learner should study first at the front.
A known parent makes a child easier, but you may still place the child before an unrelated skill.
If the given order is already the one you would teach, say agree and return that same order.`

func userPrompt(in Input) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Goal: %s\n", clip(in.Goal, 200))
	fmt.Fprintf(&b, "Experience: %s\n", clip(in.Experience, 500))
	b.WriteString("Known skills:\n")
	if len(in.Known) == 0 {
		b.WriteString("- none\n")
	}
	for _, skill := range in.Known {
		fmt.Fprintf(&b, "- %s, %s, %s\n", skill.Name, skill.Level, skill.Years)
	}
	b.WriteString("Current order:\n")
	for _, skill := range in.Skills {
		parent := skill.Parent
		if parent == "" {
			parent = "none"
		}
		fmt.Fprintf(&b, "%d. %s #%d, parent %s\n", skill.Position, skill.Name, skill.ID, parent)
	}
	return b.String()
}

func skillIDs(in Input) []int {
	ids := make([]int, len(in.Skills))
	for i, skill := range in.Skills {
		ids[i] = skill.ID
	}
	return ids
}

func equalIDs(left, right []int) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func clip(value string, limit int) string {
	value = strings.TrimSpace(value)
	if len(value) <= limit {
		return value
	}
	return value[:limit]
}

type messageRequest struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	System    string    `json:"system"`
	Messages  []message `json:"messages"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type messageResponse struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
}

type modelReply struct {
	Stance   string `json:"stance"`
	Argument string `json:"argument"`
	Order    []int  `json:"order"`
}

func parseReply(body []byte) (modelReply, error) {
	var envelope messageResponse
	if err := json.Unmarshal(body, &envelope); err != nil {
		return modelReply{}, err
	}
	var text strings.Builder
	for _, block := range envelope.Content {
		if block.Type == "text" {
			text.WriteString(block.Text)
		}
	}
	if text.Len() == 0 {
		return modelReply{}, errors.New("no text")
	}
	var reply modelReply
	if err := json.Unmarshal([]byte(extractJSON(text.String())), &reply); err != nil {
		return modelReply{}, err
	}
	return reply, nil
}

func extractJSON(raw string) string {
	raw = strings.TrimSpace(raw)
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start >= 0 && end > start {
		return raw[start : end+1]
	}
	return raw
}
