package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNoKeyDoesNotCallTheNetwork(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
	}))
	defer server.Close()
	client := &Client{BaseURL: server.URL, Model: "test", HTTP: server.Client(), Attempts: 2}
	result := client.Challenge(context.Background(), twoSkills())
	if calls != 0 {
		t.Fatalf("calls %d", calls)
	}
	if !result.Fallback || !strings.Contains(result.Reason, "LLM_API_KEY") {
		t.Fatalf("%+v", result)
	}
}

func TestTimeoutRetriesThenFallsBack(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		time.Sleep(40 * time.Millisecond)
	}))
	defer server.Close()
	client := &Client{
		BaseURL: server.URL, APIKey: "secret-key-value", Model: "test",
		Timeout: 10 * time.Millisecond, Attempts: 2, HTTP: server.Client(),
	}
	result := client.Challenge(context.Background(), twoSkills())
	if calls != 2 || !result.Fallback || result.Attempts != 2 {
		t.Fatalf("calls %d result %+v", calls, result)
	}
	if !strings.Contains(result.Reason, "timed out") || strings.Contains(result.Reason, "secret-key-value") {
		t.Fatal(result.Reason)
	}
}

func TestRejectedKeyDoesNotRetry(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("x-api-key") == "" || r.URL.Path != "/v1/messages" || r.Header.Get("anthropic-version") == "" {
			t.Fatal("missing anthropic request headers")
		}
		http.Error(w, "no", http.StatusUnauthorized)
	}))
	defer server.Close()
	client := &Client{BaseURL: server.URL, APIKey: "secret-key-value", Model: "test", Attempts: 2, HTTP: server.Client()}
	result := client.Challenge(context.Background(), twoSkills())
	if calls != 1 || !result.Fallback || !strings.Contains(result.Reason, "401") {
		t.Fatalf("calls %d %+v", calls, result)
	}
	if strings.Contains(result.Reason, "secret-key-value") {
		t.Fatal(result.Reason)
	}
}

func TestClientErrorShowsTheProviderReason(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"Your credit balance is too low."}}`))
	}))
	defer server.Close()
	client := &Client{BaseURL: server.URL, APIKey: "secret-key-value", Model: "test", Attempts: 2, HTTP: server.Client()}
	result := client.Challenge(context.Background(), twoSkills())
	if calls != 1 || !result.Fallback || !strings.Contains(result.Reason, "credit balance") || strings.Contains(result.Reason, "secret-key-value") {
		t.Fatalf("calls %d %+v", calls, result)
	}
}

func TestInvalidOrderFallsBack(t *testing.T) {
	server := replyServer(t, modelReply{Stance: "disagree", Argument: "Invented a skill.", Order: []int{1}})
	defer server.Close()
	client := &Client{BaseURL: server.URL, APIKey: "k", Model: "test", Attempts: 2, HTTP: server.Client()}
	result := client.Challenge(context.Background(), twoSkills())
	if !result.Fallback || result.Attempts != 2 || result.Order != nil {
		t.Fatalf("%+v", result)
	}
}

func TestSuccessKeepsARealReordering(t *testing.T) {
	server := replyServer(t, modelReply{
		Stance: "disagree", Argument: "Learn TypeScript before JavaScript here.", Order: []int{26, 7},
	})
	defer server.Close()
	client := &Client{BaseURL: server.URL, APIKey: "k", Model: "test", Attempts: 2, HTTP: server.Client()}
	result := client.Challenge(context.Background(), twoSkills())
	if result.Fallback || result.Attempts != 1 || result.Order[0] != 26 {
		t.Fatalf("%+v", result)
	}
}

func TestSimulatedTimeoutSkipsTheNetwork(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
	}))
	defer server.Close()
	client := &Client{BaseURL: server.URL, APIKey: "k", HTTP: server.Client()}
	in := twoSkills()
	in.Simulate = "timeout"
	result := client.Challenge(context.Background(), in)
	if calls != 0 || !result.Fallback || !strings.Contains(result.Reason, "simulated") {
		t.Fatalf("calls %d %+v", calls, result)
	}
}

func replyServer(t *testing.T, reply modelReply) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := json.Marshal(reply)
		if err != nil {
			t.Error(err)
		}
		envelope := messageResponse{Content: []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}{{Type: "text", Text: string(raw)}}}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(envelope); err != nil {
			t.Error(err)
		}
	}))
}

func twoSkills() Input {
	return Input{Goal: "UI", Skills: []Skill{
		{ID: 7, Name: "JavaScript", Position: 1},
		{ID: 26, Name: "TypeScript", Parent: "JavaScript", Position: 2},
	}}
}
