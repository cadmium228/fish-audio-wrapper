package settings

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/cadmium228/fish-audio-wrapper/internal/fishaudio"
)

func TestLoadDefaultsWhenConfigMissing(t *testing.T) {
	store := NewStoreAt(filepath.Join(t.TempDir(), "settings.json"))
	data, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if data.Preferences.Format != "mp3" || data.Preferences.Speed != 1 {
		t.Fatalf("unexpected defaults: %+v", data.Preferences)
	}
}

func TestStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "settings.json")
	store := NewStoreAt(path)
	updated := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	want := Data{
		Preferences: Preferences{
			Model:           "provider-model",
			VoiceID:         "voice-id",
			VoiceTitle:      "Voice",
			VoiceCoverImage: "https://example.test/cover.jpg",
			Format:          "wav",
			Speed:           1.25,
			WordTiming:      true,
			Instructions:    "calm delivery",
			MultiSpeaker:    true,
			Speakers: []Speaker{
				{ID: "voice-id", Title: "Voice"},
				{ID: "voice-two", Title: "Second"},
			},
		},
		Models:          []fishaudio.Model{{ID: "provider-model"}},
		DefaultModel:    "provider-model",
		ModelsUpdatedAt: updated,
	}
	if err := store.Save(want); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !reflect.DeepEqual(got.Preferences, want.Preferences) {
		t.Fatalf("preferences = %+v, want %+v", got.Preferences, want.Preferences)
	}
	if len(got.Models) != 1 || got.Models[0].ID != "provider-model" {
		t.Fatalf("models = %+v", got.Models)
	}
	if got.DefaultModel != want.DefaultModel || !got.ModelsUpdatedAt.Equal(updated) {
		t.Fatalf("catalog metadata = %+v", got)
	}
}

func TestLoadMalformedConfigReturnsDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	data, err := NewStoreAt(path).Load()
	if err == nil {
		t.Fatal("Load() expected an error")
	}
	if data.Preferences.Format != "mp3" || data.Preferences.Speed != 1 {
		t.Fatalf("fallback defaults = %+v", data.Preferences)
	}
}

func TestConfigDoesNotContainCredentials(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := NewStoreAt(path)
	if err := store.Save(Data{Preferences: DefaultPreferences()}); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lower := strings.ToLower(string(content))
	if strings.Contains(lower, "apikey") || strings.Contains(lower, "api-key") || strings.Contains(lower, "authorization") {
		t.Fatalf("config contains credential-like fields: %s", content)
	}
}
