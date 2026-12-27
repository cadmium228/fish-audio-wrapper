package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/cadmium228/fish-audio-wrapper/internal/fishaudio"
)

const maxConfigSize = 4 << 20

// The desktop app and CLI share a single entry in the system keyring.
const (
	CredentialService = "fish-audio-wrapper"
	CredentialAccount = "api-key"
)

type Speaker struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	CoverImage string `json:"coverImage"`
}

type Preferences struct {
	Model           string    `json:"model"`
	VoiceID         string    `json:"voiceId"`
	VoiceTitle      string    `json:"voiceTitle"`
	VoiceCoverImage string    `json:"voiceCoverImage"`
	Format          string    `json:"format"`
	Speed           float64   `json:"speed"`
	WordTiming      bool      `json:"wordTiming"`
	Instructions    string    `json:"instructions"`
	MultiSpeaker    bool      `json:"multiSpeaker"`
	Speakers        []Speaker `json:"speakers"`
}

type Data struct {
	Preferences     Preferences       `json:"preferences"`
	Models          []fishaudio.Model `json:"models"`
	DefaultModel    string            `json:"defaultModel"`
	ModelsUpdatedAt time.Time         `json:"modelsUpdatedAt"`
}

type Store struct {
	path string
}

func DefaultPreferences() Preferences {
	return Preferences{Format: "mp3", Speed: 1}
}

func NewStore() (*Store, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("find user config directory: %w", err)
	}
	return &Store{path: filepath.Join(dir, "FishAudioWrapper", "settings.json")}, nil
}

func NewStoreAt(path string) *Store {
	return &Store{path: path}
}

func (s *Store) Load() (Data, error) {
	data := Data{Preferences: DefaultPreferences()}
	file, err := os.Open(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return data, nil
	}
	if err != nil {
		return data, fmt.Errorf("open settings: %w", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(io.LimitReader(file, maxConfigSize))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&data); err != nil {
		return Data{Preferences: DefaultPreferences()}, fmt.Errorf("decode settings: %w", err)
	}
	if data.Preferences.Format == "" {
		data.Preferences.Format = "mp3"
	}
	if data.Preferences.Speed == 0 {
		data.Preferences.Speed = 1
	}
	return data, nil
}

func (s *Store) Save(data Data) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return fmt.Errorf("create settings directory: %w", err)
	}
	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}
	encoded = append(encoded, '\n')

	temp, err := os.CreateTemp(filepath.Dir(s.path), "settings-*.json")
	if err != nil {
		return fmt.Errorf("create temporary settings: %w", err)
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)

	if err := temp.Chmod(0o600); err != nil {
		temp.Close()
		return fmt.Errorf("protect temporary settings: %w", err)
	}
	if _, err := temp.Write(encoded); err != nil {
		temp.Close()
		return fmt.Errorf("write settings: %w", err)
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return fmt.Errorf("sync settings: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("close settings: %w", err)
	}
	if err := os.Rename(tempPath, s.path); err != nil {
		return fmt.Errorf("replace settings: %w", err)
	}
	return nil
}
