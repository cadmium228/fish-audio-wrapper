package fishaudio

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGenerateRawRequestAndResult(t *testing.T) {
	audio := []byte("raw-mp3-audio")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/tts" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer raw-key" {
			t.Errorf("Authorization = %q", got)
		}
		if got := r.Header.Get("model"); got != "schema-model" {
			t.Errorf("model = %q, want schema-model", got)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q", got)
		}
		if r.Header.Get("User-Agent") == "" {
			t.Error("User-Agent is empty")
		}

		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if len(body) != 4 {
			t.Errorf("request fields = %v, want exactly text/reference_id/format/prosody", body)
		}
		if got := body["text"]; got != "[whisper,  slowly]\nHello there" {
			t.Errorf("text = %#v", got)
		}
		if got := body["reference_id"]; got != "voice-42" {
			t.Errorf("reference_id = %#v", got)
		}
		if got := body["format"]; got != "mp3" {
			t.Errorf("format = %#v", got)
		}
		prosody, ok := body["prosody"].(map[string]any)
		if !ok || prosody["speed"] != 1.25 {
			t.Errorf("prosody = %#v", body["prosody"])
		}
		if _, exists := body["instructions"]; exists {
			t.Error("request contains unsupported instructions field")
		}
		if _, exists := body["prompt"]; exists {
			t.Error("request contains unsupported prompt field")
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		w.Write(audio)
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	client.SetAPIKey("raw-key")
	result, err := client.Generate(context.Background(), GenerateRequest{
		Text:         "Hello there",
		Instructions: "  whisper,  slowly  ",
		Model:        "schema-model",
		VoiceID:      "voice-42",
		Format:       "mp3",
		Speed:        1.25,
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if !bytes.Equal(result.Audio, audio) {
		t.Fatalf("audio = %q, want %q", result.Audio, audio)
	}
	if result.AudioBase64 != base64.StdEncoding.EncodeToString(audio) {
		t.Fatalf("AudioBase64 = %q", result.AudioBase64)
	}
	if result.MIME != "audio/mpeg" || result.Extension != "mp3" {
		t.Fatalf("format metadata = %q %q", result.MIME, result.Extension)
	}
	if result.Duration != nil || len(result.Timings) != 0 {
		t.Fatalf("raw result unexpectedly has timings: %#v", result)
	}
}

func TestFormatInfo(t *testing.T) {
	tests := []struct {
		format, mime, extension string
	}{
		{"wav", "audio/wav", "wav"},
		{"pcm", "application/octet-stream", "pcm"},
		{"mp3", "audio/mpeg", "mp3"},
		{"opus", "audio/ogg", "opus"},
	}
	for _, test := range tests {
		t.Run(test.format, func(t *testing.T) {
			mime, extension, ok := formatInfo(test.format)
			if !ok || mime != test.mime || extension != test.extension {
				t.Fatalf("formatInfo = %q, %q, %v", mime, extension, ok)
			}
		})
	}
}

func TestGenerateWithTimestamps(t *testing.T) {
	messages := []map[string]any{
		{
			"audio_base64": base64.StdEncoding.EncodeToString([]byte("A")),
			"chunk_seq":    0, "chunk_audio_offset_sec": 0,
			"alignment": map[string]any{
				"segments":       []map[string]any{{"text": "stale", "start": 9, "end": 10}},
				"audio_duration": 0.5,
			},
		},
		{
			"audio_base64": base64.StdEncoding.EncodeToString([]byte("C")),
			"chunk_seq":    1, "chunk_audio_offset_sec": 1.5,
			"alignment": map[string]any{
				"segments":       []map[string]any{{"text": "world", "start": 0.25, "end": 0.75}},
				"audio_duration": 1.25,
			},
		},
		{
			"audio_base64": base64.StdEncoding.EncodeToString([]byte("B")),
			"chunk_seq":    0, "chunk_audio_offset_sec": 0,
			"alignment": map[string]any{
				"segments":       []map[string]any{{"text": "hello", "start": 0.25, "end": 0.5}},
				"audio_duration": 0.75,
			},
		},
	}
	var stream strings.Builder
	stream.WriteString(": keepalive\r\n")
	for _, message := range messages {
		payload, err := json.MarshalIndent(message, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		stream.WriteString("event: message\r\n")
		for _, line := range strings.Split(string(payload), "\n") {
			stream.WriteString("data: ")
			stream.WriteString(line)
			stream.WriteString("\r\n")
		}
		stream.WriteString("\r\n")
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/tts/stream/with-timestamp" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.Header.Get("Accept"); got != "text/event-stream" {
			t.Errorf("Accept = %q", got)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		payload := []byte(stream.String())
		for i := range payload {
			w.Write(payload[i : i+1])
			if flusher != nil {
				flusher.Flush()
			}
		}
	}))
	defer server.Close()

	result, err := NewClient(server.URL, nil).Generate(context.Background(), GenerateRequest{
		Text: "Hello world", Model: "schema-model", Format: "wav", Speed: 1, WordTiming: true,
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if got := string(result.Audio); got != "ACB" {
		t.Fatalf("audio arrival order = %q, want ACB", got)
	}
	if result.AudioBase64 != base64.StdEncoding.EncodeToString([]byte("ACB")) {
		t.Fatalf("AudioBase64 = %q", result.AudioBase64)
	}
	if result.MIME != "audio/wav" || result.Extension != "wav" {
		t.Fatalf("format metadata = %q %q", result.MIME, result.Extension)
	}
	wantTimings := []WordTiming{{Text: "hello", Start: 0.25, End: 0.5}, {Text: "world", Start: 1.75, End: 2.25}}
	if len(result.Timings) != len(wantTimings) {
		t.Fatalf("timings = %#v, want %#v", result.Timings, wantTimings)
	}
	for i := range wantTimings {
		if result.Timings[i] != wantTimings[i] {
			t.Errorf("timing %d = %#v, want %#v", i, result.Timings[i], wantTimings[i])
		}
	}
	if result.Duration == nil || *result.Duration != 2.75 {
		t.Fatalf("duration = %v, want 2.75", result.Duration)
	}
}

func TestTimestampDurationMissingWhenNewestChunkHasNoSnapshot(t *testing.T) {
	first := `{"audio_base64":"QQ==","chunk_seq":0,"chunk_audio_offset_sec":0,"alignment":{"segments":[],"audio_duration":1}}`
	last := `{"audio_base64":"Qg==","chunk_seq":1,"chunk_audio_offset_sec":1,"alignment":null}`
	stream := "data: " + first + "\n\ndata: " + last + "\n\n"

	audio, timings, duration, err := readTimestampStream(strings.NewReader(stream))
	if err != nil {
		t.Fatalf("readTimestampStream: %v", err)
	}
	if string(audio) != "AB" || len(timings) != 0 {
		t.Fatalf("unexpected result: audio %q, timings %#v", audio, timings)
	}
	if duration != nil {
		t.Fatalf("duration = %v, want nil", *duration)
	}
}

func TestTimestampStreamAcceptsLongDataLines(t *testing.T) {
	audio := bytes.Repeat([]byte{0x5a}, 128<<10)
	event := fmt.Sprintf(`{"audio_base64":%q,"chunk_seq":0,"chunk_audio_offset_sec":0,"alignment":{"segments":[],"audio_duration":1}}`, base64.StdEncoding.EncodeToString(audio))
	got, _, duration, err := readTimestampStream(strings.NewReader("data: " + event + "\n\n"))
	if err != nil {
		t.Fatalf("readTimestampStream: %v", err)
	}
	if !bytes.Equal(got, audio) {
		t.Fatalf("decoded audio length = %d, want %d", len(got), len(audio))
	}
	if duration == nil || *duration != 1 {
		t.Fatalf("duration = %v, want 1", duration)
	}
}

func TestGenerateSSEErrorMasksKey(t *testing.T) {
	const key = "sse-secret"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "event: error\r\ndata: {\"status\":500,\"message\":\"stream failed for %s\",\"reason\":\"bad token %s\"}\r\n\r\n", key, key)
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	client.SetAPIKey(key)
	_, err := client.Generate(context.Background(), GenerateRequest{
		Text: "hello", Model: "schema-model", Format: "opus", Speed: 1, WordTiming: true,
	})
	if err == nil {
		t.Fatal("Generate succeeded, want SSE error")
	}
	if strings.Contains(err.Error(), key) {
		t.Fatalf("error exposes API key: %v", err)
	}
	if !strings.Contains(err.Error(), "stream failed") || !strings.Contains(err.Error(), "reason:") {
		t.Fatalf("error lacks stream details: %v", err)
	}
}

func TestGenerateAPIErrorMasksKey(t *testing.T) {
	const key = "api-secret"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprintf(w, `{"status":401,"message":"invalid token %s","reason":"key %s was rejected"}`, key, key)
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	client.SetAPIKey(key)
	_, err := client.Generate(context.Background(), GenerateRequest{
		Text: "hello", Model: "schema-model", Format: "pcm", Speed: 1,
	})
	if err == nil {
		t.Fatal("Generate succeeded, want API error")
	}
	if strings.Contains(err.Error(), key) {
		t.Fatalf("error exposes API key: %v", err)
	}
	for _, want := range []string{"401", "invalid token", "reason:"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
}

func TestGenerateInvalidInputs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Generate sent an HTTP request for invalid input")
		io.WriteString(w, "unexpected")
	}))
	defer server.Close()
	client := NewClient(server.URL, nil)

	tests := []struct {
		name   string
		mutate func(*GenerateRequest)
	}{
		{"empty text", func(r *GenerateRequest) { r.Text = " \n\t " }},
		{"empty model", func(r *GenerateRequest) { r.Model = "  " }},
		{"zero speed", func(r *GenerateRequest) { r.Speed = 0 }},
		{"slow speed", func(r *GenerateRequest) { r.Speed = 0.49 }},
		{"fast speed", func(r *GenerateRequest) { r.Speed = 2.01 }},
		{"NaN speed", func(r *GenerateRequest) { r.Speed = math.NaN() }},
		{"infinite speed", func(r *GenerateRequest) { r.Speed = math.Inf(1) }},
		{"empty format", func(r *GenerateRequest) { r.Format = "" }},
		{"unknown format", func(r *GenerateRequest) { r.Format = "flac" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := GenerateRequest{Text: "hello", Model: "schema-model", Format: "mp3", Speed: 1}
			test.mutate(&request)
			if _, err := client.Generate(context.Background(), request); err == nil {
				t.Fatal("Generate succeeded, want validation error")
			}
		})
	}
}
