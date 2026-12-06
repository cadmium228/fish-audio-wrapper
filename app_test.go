package main

import (
	"context"
	"encoding/base64"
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
	_, err := app.Generate(fishaudio.GenerateRequest{Text: "hello", Model: "model", Format: "mp3", Speed: 1})
	if err == nil || !strings.Contains(err.Error(), "API-ключ") {
		t.Fatalf("Generate without key error = %v", err)
	}

	app.client = fishaudio.NewClient(target.URL, nil)
	app.client.SetAPIKey("key")
	app.apiKey = "key"
	result, err := app.Generate(fishaudio.GenerateRequest{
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
