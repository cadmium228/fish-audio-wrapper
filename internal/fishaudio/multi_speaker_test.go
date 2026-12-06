package fishaudio

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGenerateMultiSpeakerReferenceID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		ids, ok := body["reference_id"].([]any)
		if !ok || len(ids) != 2 || ids[0] != "voice-a" || ids[1] != "voice-b" {
			t.Errorf("reference_id = %#v", body["reference_id"])
		}
		if body["text"] != "<|speaker:0|>Hello<|speaker:1|>Hi" {
			t.Errorf("text = %#v", body["text"])
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write([]byte("audio"))
	}))
	defer server.Close()

	_, err := NewClient(server.URL, nil).Generate(context.Background(), GenerateRequest{
		Text:     "<|speaker:0|>Hello<|speaker:1|>Hi",
		Model:    "schema-model",
		VoiceIDs: []string{"voice-a", "voice-b"},
		Format:   "mp3",
		Speed:    1,
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
}

func TestListVoicesIncludesCoverAndPublicPreview(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"total": 1,
			"items": [{
				"_id": "voice-1",
				"type": "tts",
				"state": "trained",
				"title": "Narrator",
				"description": "Warm voice",
				"cover_image": "coverimage/voice-1",
				"languages": ["ru"],
				"tags": ["calm"],
				"task_count": 7,
				"samples": [
					{"title": "Default", "text": "Hello", "audio": "https://platform.r2.fish.audio/task/sample.mp3"},
					{"title": "Unsafe", "text": "No", "audio": "http://example.test/insecure.mp3"}
				]
			}]
		}`))
	}))
	defer server.Close()

	page, err := NewClient(server.URL, nil).ListVoices(context.Background(), "", 1, 10)
	if err != nil {
		t.Fatalf("ListVoices: %v", err)
	}
	if len(page.Items) != 1 {
		t.Fatalf("items = %#v", page.Items)
	}
	voice := page.Items[0]
	if voice.CoverImage != "https://public-platform.r2.fish.audio/coverimage/voice-1" {
		t.Fatalf("cover = %q", voice.CoverImage)
	}
	if len(voice.Samples) != 1 || voice.Samples[0].AudioURL != "https://platform.r2.fish.audio/task/sample.mp3" {
		t.Fatalf("samples = %#v", voice.Samples)
	}
	if voice.Description != "Warm voice" || len(voice.Tags) != 1 || voice.Tags[0] != "calm" {
		t.Fatalf("metadata = %#v", voice)
	}
}
