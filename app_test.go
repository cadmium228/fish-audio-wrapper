package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cadmium228/fish-audio-wrapper/internal/fishaudio"
	"github.com/cadmium228/fish-audio-wrapper/internal/settings"
)

type memoryCredentials map[string]string

func (m memoryCredentials) Get(service, user string) (string, error) {
	value, ok := m[service+"/"+user]
	if !ok {
		return "", errors.New("credential not found")
	}
	return value, nil
}

func (m memoryCredentials) Set(service, user, password string) error {
	m[service+"/"+user] = password
	return nil
}

func (m memoryCredentials) Delete(service, user string) error {
	delete(m, service+"/"+user)
	return nil
}

func newTestApp(t *testing.T, baseURL string) (*App, *memoryCredentials, string) {
	t.Helper()
	configPath := filepath.Join(t.TempDir(), "settings.json")
	credentials := memoryCredentials{}
	app := &App{
		ctx:         context.Background(),
		store:       settings.NewStoreAt(configPath),
		credentials: credentials,
		client:      fishaudio.NewClient(baseURL, nil),
		data:        settings.Data{Preferences: settings.DefaultPreferences()},
	}
	return app, &credentials, configPath
}

func TestConnectStoresSecretOutsideConfig(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/apikey/self" || r.Header.Get("Authorization") != "Bearer secret-key" {
			t.Errorf("unexpected request %s auth=%q", r.URL.Path, r.Header.Get("Authorization"))
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	app, credentials, configPath := newTestApp(t, server.URL)
	state, err := app.Connect("secret-key", true)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if !state.HasAPIKey || !state.KeySaved {
		t.Fatalf("state = %+v, want connected and saved", state)
	}
	if got := (*credentials)[credentialService+"/"+credentialAccount]; got != "secret-key" {
		t.Fatalf("credential = %q", got)
	}
	if err := app.SavePreferences(settings.Preferences{Model: "provider-model", Format: "mp3", Speed: 1}); err != nil {
		t.Fatalf("SavePreferences: %v", err)
	}
	config, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(config), "secret-key") {
		t.Fatalf("config contains the API key: %s", config)
	}

	if err := app.ForgetAPIKey(); err != nil {
		t.Fatalf("ForgetAPIKey: %v", err)
	}
	if app.GetState().HasAPIKey {
		t.Fatal("API key remains connected after ForgetAPIKey")
	}
}

func TestConnectRejectsInvalidKeyWithoutReplacingSession(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"invalid key"}`))
	}))
	defer server.Close()

	app, _, _ := newTestApp(t, server.URL)
	_, err := app.Connect("bad-key", false)
	if err == nil {
		t.Fatal("Connect succeeded, want error")
	}
	if app.GetState().HasAPIKey {
		t.Fatal("invalid key changed connected state")
	}
}

func TestSavePreferencesValidation(t *testing.T) {
	app, _, _ := newTestApp(t, "https://example.invalid")
	base := settings.Preferences{Model: "model", Format: "mp3", Speed: 1}
	for name, preferences := range map[string]settings.Preferences{
		"slow":   {Model: "model", Format: "mp3", Speed: 0.4},
		"fast":   {Model: "model", Format: "mp3", Speed: 2.1},
		"format": {Model: "model", Format: "flac", Speed: 1},
	} {
		t.Run(name, func(t *testing.T) {
			if err := app.SavePreferences(preferences); err == nil {
				t.Fatalf("SavePreferences(%+v) succeeded", preferences)
			}
		})
	}
	if err := app.SavePreferences(base); err != nil {
		t.Fatalf("SavePreferences valid: %v", err)
	}
}

func TestGenerateRequiresAPIKeyAndStoresResult(t *testing.T) {
	audio := []byte("audio-data")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/apikey/self" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write(audio)
	}))
	defer target.Close()

	app, _, _ := newTestApp(t, server.URL)
	_, err := app.Generate(GenerationInput{Text: "hello", Model: "model", Format: "mp3", Speed: 1})
	if err == nil || !strings.Contains(err.Error(), "API-ключ") {
		t.Fatalf("Generate without key error = %v", err)
	}

	app.client = fishaudio.NewClient(target.URL, nil)
	app.client.SetAPIKey("key")
	app.apiKey = "key"
	result, err := app.Generate(GenerationInput{
		Text: "hello", Model: "model", VoiceID: "voice", VoiceTitle: "Voice",
		Format: "mp3", Speed: 1.1,
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if result.AudioBase64 != base64.StdEncoding.EncodeToString(audio) {
		t.Fatalf("AudioBase64 = %q", result.AudioBase64)
	}
	if string(app.lastResult.Audio) != string(audio) {
		t.Fatalf("saved result audio = %q", app.lastResult.Audio)
	}
	if got := app.GetState().Preferences.VoiceTitle; got != "Voice" {
		t.Fatalf("saved voice title = %q", got)
	}
}

func TestGenerateMultipleSpeakers(t *testing.T) {
	var received map[string]any
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Error(err)
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write([]byte("audio"))
	}))
	defer target.Close()

	app, _, _ := newTestApp(t, "https://example.invalid")
	app.client = fishaudio.NewClient(target.URL, nil)
	app.client.SetAPIKey("key")
	app.apiKey = "key"

	speakers := []settings.Speaker{
		{ID: "voice-a", Title: "A"},
		{ID: "voice-b", Title: "B"},
	}
	result, err := app.Generate(GenerationInput{
		Text:         "<|speaker:0|>Hello<|speaker:1|>Hi",
		Model:        "model",
		Format:       "mp3",
		Speed:        1,
		MultiSpeaker: true,
		Speakers:     speakers,
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if result.AudioBase64 == "" {
		t.Fatal("result has no audio")
	}
	ids, ok := received["reference_id"].([]any)
	if !ok || len(ids) != 2 || ids[0] != "voice-a" || ids[1] != "voice-b" {
		t.Fatalf("reference_id = %#v", received["reference_id"])
	}
	saved := app.GetState().Preferences
	if !saved.MultiSpeaker || len(saved.Speakers) != 2 || saved.Speakers[1].ID != "voice-b" {
		t.Fatalf("saved preferences = %+v", saved)
	}
}

func TestSearchVoicesWorksWithoutAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Errorf("public voice request sent Authorization header")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total": 1, "items": [{"_id": "voice-1", "type": "tts", "state": "trained", "title": "Public voice"}]}`))
	}))
	defer server.Close()

	app, _, _ := newTestApp(t, "https://example.invalid")
	app.client = fishaudio.NewClient(server.URL, nil)
	page, err := app.SearchVoices(fishaudio.VoiceFilter{Scope: "public", Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("SearchVoices: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].Title != "Public voice" {
		t.Fatalf("page = %+v", page)
	}
}

func TestCloneVoiceUsesApprovedSamplesOnly(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/model" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"_id":"cloned-1","type":"tts","state":"trained","title":"Clone","author":{"_id":"u","nickname":"Me"}}`))
	}))
	defer server.Close()

	path := filepath.Join(t.TempDir(), "sample.wav")
	if err := os.WriteFile(path, []byte("RIFF-test"), 0o600); err != nil {
		t.Fatal(err)
	}
	app, _, _ := newTestApp(t, "https://example.invalid")
	app.client = fishaudio.NewClient(server.URL, nil)
	app.client.SetAPIKey("key")
	app.apiKey = "key"
	app.approvedSamples = map[string]approvedSample{
		"token-1": {Path: path, Name: "sample.wav", ContentType: "audio/wav", Size: 9},
	}
	voice, err := app.CloneVoice(CloneVoiceInput{
		Title:               "My clone",
		SampleTokens:        []string{"token-1"},
		EnhanceAudioQuality: true,
	})
	if err != nil {
		t.Fatalf("CloneVoice: %v", err)
	}
	if voice.ID != "cloned-1" {
		t.Fatalf("voice = %+v", voice)
	}
	if len(app.approvedSamples) != 0 {
		t.Fatal("approved samples were not cleared after clone")
	}

	_, err = app.CloneVoice(CloneVoiceInput{Title: "Again", SampleTokens: []string{"unknown"}})
	if err == nil || !strings.Contains(err.Error(), "больше недоступен") {
		t.Fatalf("unknown token error = %v", err)
	}
}

func TestGenerateMultipleSpeakersValidation(t *testing.T) {
	app, _, _ := newTestApp(t, "https://example.invalid")
	app.client = fishaudio.NewClient("https://example.invalid", nil)
	app.apiKey = "key"
	tests := []struct {
		name    string
		input   GenerationInput
		message string
	}{
		{
			name:    "needs two speakers",
			input:   GenerationInput{Text: "<|speaker:0|>Hello", Model: "model", Format: "mp3", Speed: 1, MultiSpeaker: true},
			message: "минимум два",
		},
		{
			name: "needs speaker voice",
			input: GenerationInput{Text: "<|speaker:0|>Hello", Model: "model", Format: "mp3", Speed: 1, MultiSpeaker: true,
				Speakers: []settings.Speaker{{ID: "voice-a"}, {}}},
			message: "выберите голос",
		},
		{
			name: "needs unique voices",
			input: GenerationInput{Text: "<|speaker:0|>Hello", Model: "model", Format: "mp3", Speed: 1, MultiSpeaker: true,
				Speakers: []settings.Speaker{{ID: "voice-a"}, {ID: "voice-a"}}},
			message: "нельзя назначить",
		},
		{
			name: "needs speaker tags",
			input: GenerationInput{Text: "Hello", Model: "model", Format: "mp3", Speed: 1, MultiSpeaker: true,
				Speakers: []settings.Speaker{{ID: "voice-a"}, {ID: "voice-b"}}},
			message: "тегами",
		},
		{
			name: "unknown speaker tag",
			input: GenerationInput{Text: "<|speaker:2|>Hello", Model: "model", Format: "mp3", Speed: 1, MultiSpeaker: true,
				Speakers: []settings.Speaker{{ID: "voice-a"}, {ID: "voice-b"}}},
			message: "не настроен",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := app.Generate(test.input)
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), test.message) {
				t.Fatalf("Generate error = %v, want containing %q", err, test.message)
			}
		})
	}
}
