package fishaudio

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGenerateRejectsJSONInAudioResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":"not audio"}`))
	}))
	defer server.Close()

	_, err := NewClient(server.URL, nil).Generate(context.Background(), GenerateRequest{
		Text: "hello", Model: "schema-model", Format: "mp3", Speed: 1,
	})
	if err == nil || !strings.Contains(err.Error(), "instead of audio") {
		t.Fatalf("Generate error = %v, want content-type mismatch", err)
	}
}

func TestGenerateRejectsJSONInTimestampStream(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":"not a stream"}`))
	}))
	defer server.Close()

	_, err := NewClient(server.URL, nil).Generate(context.Background(), GenerateRequest{
		Text: "hello", Model: "schema-model", Format: "wav", Speed: 1, WordTiming: true,
	})
	if err == nil || !strings.Contains(err.Error(), "unexpected content type") {
		t.Fatalf("Generate error = %v, want content-type mismatch", err)
	}
}
