package fishaudio

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestNewClientDefaults(t *testing.T) {
	client := NewClient("", nil)
	if client.baseURL != defaultBaseURL {
		t.Fatalf("base URL = %q, want %q", client.baseURL, defaultBaseURL)
	}
	if client.httpClient == nil || client.httpClient.Timeout <= 0 {
		t.Fatal("default HTTP client must have a bounded timeout")
	}
}

func TestDiscoverModels(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/openapi.json" {
			t.Errorf("path = %q, want /openapi.json", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer discovery-key" {
			t.Errorf("Authorization = %q", got)
		}
		if r.Header.Get("User-Agent") == "" {
			t.Error("User-Agent is empty")
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{
			"paths": {
				"/v1/tts": {
					"post": {
						"parameters": [
							{"in": "query", "name": "model", "schema": {"enum": ["wrong"], "default": "wrong"}},
							{"in": "header", "name": "other", "schema": {"enum": ["wrong"], "default": "wrong"}},
							{"in": "header", "name": "model", "schema": {"enum": ["future-z", "future-a", "future-free"], "default": "future-a"}}
						]
					}
				}
			}
		}`)
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	client.SetAPIKey("discovery-key")
	models, defaultID, err := client.DiscoverModels(context.Background())
	if err != nil {
		t.Fatalf("DiscoverModels: %v", err)
	}
	want := []Model{{ID: "future-z"}, {ID: "future-a"}, {ID: "future-free"}}
	if !reflect.DeepEqual(models, want) {
		t.Fatalf("models = %#v, want %#v", models, want)
	}
	if defaultID != "future-a" {
		t.Fatalf("default ID = %q, want future-a", defaultID)
	}
}

func TestListVoices(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		checks := map[string]string{
			"page_size":   "2",
			"page_number": "2",
			"title":       "narrator & calm",
			"sort_by":     "score",
		}
		for name, want := range checks {
			if got := query.Get(name); got != want {
				t.Errorf("query %s = %q, want %q", name, got, want)
			}
		}
		if got := r.Header.Get("Authorization"); got != "Bearer voice-key" {
			t.Errorf("Authorization = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{
			"total": 6,
			"items": [
				{"_id": "voice-1", "type": "tts", "state": "trained", "title": "Calm narrator", "languages": ["en", "fr"], "task_count": 42},
				{"_id": "voice-2", "type": "svc", "state": "trained", "title": "Singer", "languages": ["en"], "task_count": 900},
				{"_id": "voice-3", "type": "tts", "state": "training", "title": "Not ready", "languages": [], "task_count": 0}
			]
		}`)
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	client.SetAPIKey("voice-key")
	page, err := client.ListVoices(context.Background(), "narrator & calm", 2, 2)
	if err != nil {
		t.Fatalf("ListVoices: %v", err)
	}
	if page.Total != 6 || !page.HasMore {
		t.Fatalf("page metadata = total %d, hasMore %v; want 6, true", page.Total, page.HasMore)
	}
	want := []Voice{{ID: "voice-1", Title: "Calm narrator", Languages: []string{"en", "fr"}, TaskCount: 42}}
	if !reflect.DeepEqual(page.Items, want) {
		t.Fatalf("voices = %#v, want %#v", page.Items, want)
	}
}

func TestListVoicesHonorsExplicitHasMore(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"total": 9, "items": [], "has_more": false}`)
	}))
	defer server.Close()

	page, err := NewClient(server.URL, nil).ListVoices(context.Background(), "", 1, 1)
	if err != nil {
		t.Fatalf("ListVoices: %v", err)
	}
	if page.HasMore {
		t.Fatal("HasMore = true despite explicit has_more=false")
	}
}

func TestPing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/apikey/self" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer ping-key" {
			t.Errorf("Authorization = %q", got)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	client.SetAPIKey("ping-key")
	if err := client.Ping(context.Background()); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}

func TestNetworkErrorRetainsCauseAndMasksKey(t *testing.T) {
	const key = "network-secret"
	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return nil, fmt.Errorf("dial failed for %s: %w", key, context.DeadlineExceeded)
	})}
	client := NewClient("https://example.invalid", httpClient)
	client.SetAPIKey(key)

	err := client.Ping(context.Background())
	if err == nil {
		t.Fatal("Ping succeeded, want network error")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error does not retain context cause: %v", err)
	}
	if strings.Contains(err.Error(), key) {
		t.Fatalf("error exposes API key: %v", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}
