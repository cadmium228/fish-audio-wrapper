package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/cadmium228/fish-audio-wrapper/internal/fishaudio"
	"github.com/cadmium228/fish-audio-wrapper/internal/settings"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/zalando/go-keyring"
)

const (
	credentialService = "fish-audio-wrapper"
	credentialAccount = "api-key"
)

type credentialStore interface {
	Get(service, user string) (string, error)
	Set(service, user, password string) error
	Delete(service, user string) error
}

type systemCredentials struct{}

func (systemCredentials) Get(service, user string) (string, error) {
	return keyring.Get(service, user)
}

func (systemCredentials) Set(service, user, password string) error {
	return keyring.Set(service, user, password)
}

func (systemCredentials) Delete(service, user string) error {
	return keyring.Delete(service, user)
}

type State struct {
	Preferences  settings.Preferences `json:"preferences"`
	Models       []fishaudio.Model    `json:"models"`
	DefaultModel string               `json:"defaultModel"`
	HasAPIKey    bool                 `json:"hasApiKey"`
	KeySaved     bool                 `json:"keySaved"`
	StartupError string               `json:"startupError"`
}

type App struct {
	ctx context.Context

	mu           sync.RWMutex
	store        *settings.Store
	credentials  credentialStore
	client       *fishaudio.Client
	data         settings.Data
	apiKey       string
	keySaved     bool
	startupError string
	lastResult   fishaudio.Result

	generationMu     sync.Mutex
	generationCancel context.CancelFunc
}

func NewApp() *App {
	store, err := settings.NewStore()
	app := &App{
		store:       store,
		credentials: systemCredentials{},
		client:      fishaudio.NewClient("", nil),
		data:        settings.Data{Preferences: settings.DefaultPreferences()},
	}
	if err != nil {
		app.startupError = err.Error()
	}
	return app
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if a.store == nil {
		return
	}

	data, err := a.store.Load()
	a.mu.Lock()
	a.data = data
	if err != nil {
		a.startupError = err.Error()
	}
	a.mu.Unlock()

	secret, err := a.credentials.Get(credentialService, credentialAccount)
	if errors.Is(err, keyring.ErrNotFound) {
		return
	}
	if err != nil {
		a.mu.Lock()
		a.startupError = "Не удалось прочитать API-ключ из системного хранилища: " + err.Error()
		a.mu.Unlock()
		return
	}
	if secret != "" {
		a.mu.Lock()
		a.apiKey = secret
		a.keySaved = true
		a.client.SetAPIKey(secret)
		a.mu.Unlock()
	}
}

func (a *App) shutdown(context.Context) {
	a.CancelGeneration()
}

func (a *App) GetState() State {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return State{
		Preferences:  a.data.Preferences,
		Models:       append([]fishaudio.Model(nil), a.data.Models...),
		DefaultModel: a.data.DefaultModel,
		HasAPIKey:    a.apiKey != "",
		KeySaved:     a.keySaved,
		StartupError: a.startupError,
	}
}

func (a *App) SavePreferences(preferences settings.Preferences) error {
	preferences.Model = strings.TrimSpace(preferences.Model)
	preferences.VoiceID = strings.TrimSpace(preferences.VoiceID)
	preferences.VoiceTitle = strings.TrimSpace(preferences.VoiceTitle)
	preferences.Instructions = strings.TrimSpace(preferences.Instructions)
	if preferences.Speed < 0.5 || preferences.Speed > 2 {
		return fmt.Errorf("скорость должна быть от 0,5× до 2×")
	}
	switch preferences.Format {
	case "mp3", "wav", "opus", "pcm":
	default:
		return fmt.Errorf("неподдерживаемый формат %q", preferences.Format)
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	a.data.Preferences = preferences
	if a.store == nil {
		return fmt.Errorf("хранилище настроек недоступно")
	}
	return a.store.Save(a.data)
}

func (a *App) Connect(apiKey string, remember bool) (State, error) {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return a.GetState(), fmt.Errorf("введите API-ключ")
	}

	a.mu.RLock()
	previousKey := a.apiKey
	previousSaved := a.keySaved
	a.mu.RUnlock()

	a.client.SetAPIKey(apiKey)
	if err := a.client.Ping(a.ctx); err != nil {
		a.client.SetAPIKey(previousKey)
		return a.GetState(), err
	}
	if remember {
		if err := a.credentials.Set(credentialService, credentialAccount, apiKey); err != nil {
			a.client.SetAPIKey(previousKey)
			return a.GetState(), fmt.Errorf("сохранить API-ключ в системном хранилище: %w", err)
		}
	} else if previousSaved {
		if err := a.credentials.Delete(credentialService, credentialAccount); err != nil && !errors.Is(err, keyring.ErrNotFound) {
			a.client.SetAPIKey(previousKey)
			return a.GetState(), fmt.Errorf("удалить прежний API-ключ из системного хранилища: %w", err)
		}
	}

	a.mu.Lock()
	a.apiKey = apiKey
	a.keySaved = remember
	a.startupError = ""
	a.mu.Unlock()
	return a.GetState(), nil
}

func (a *App) ForgetAPIKey() error {
	if err := a.credentials.Delete(credentialService, credentialAccount); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("удалить API-ключ: %w", err)
	}
	a.mu.Lock()
	a.apiKey = ""
	a.keySaved = false
	a.client.SetAPIKey("")
	a.mu.Unlock()
	return nil
}

func (a *App) RefreshModels() ([]fishaudio.Model, error) {
	models, defaultModel, err := a.client.DiscoverModels(a.ctx)
	if err != nil {
		return nil, err
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	a.data.Models = append([]fishaudio.Model(nil), models...)
	a.data.DefaultModel = defaultModel
	a.data.ModelsUpdatedAt = time.Now().UTC()
	if a.data.Preferences.Model == "" {
		a.data.Preferences.Model = defaultModel
	}
	if a.store != nil {
		if err := a.store.Save(a.data); err != nil {
			return models, err
		}
	}
	return models, nil
}

func (a *App) SearchVoices(query string, page int) (fishaudio.VoicePage, error) {
	a.mu.RLock()
	hasKey := a.apiKey != ""
	a.mu.RUnlock()
	if !hasKey {
		return fishaudio.VoicePage{}, fmt.Errorf("сначала добавьте API-ключ")
	}
	return a.client.ListVoices(a.ctx, query, page, 24)
}

func (a *App) Generate(request fishaudio.GenerateRequest) (fishaudio.Result, error) {
	a.mu.RLock()
	hasKey := a.apiKey != ""
	a.mu.RUnlock()
	if !hasKey {
		return fishaudio.Result{}, fmt.Errorf("сначала добавьте API-ключ")
	}
	if err := a.SavePreferences(settings.Preferences{
		Model:        request.Model,
		VoiceID:      request.VoiceID,
		VoiceTitle:   request.VoiceTitle,
		Format:       request.Format,
		Speed:        request.Speed,
		WordTiming:   request.WordTiming,
		Instructions: request.Instructions,
	}); err != nil {
		return fishaudio.Result{}, err
	}

	a.generationMu.Lock()
	if a.generationCancel != nil {
		a.generationMu.Unlock()
		return fishaudio.Result{}, fmt.Errorf("другая генерация ещё выполняется")
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.generationCancel = cancel
	a.generationMu.Unlock()
	defer func() {
		cancel()
		a.generationMu.Lock()
		a.generationCancel = nil
		a.generationMu.Unlock()
	}()

	result, err := a.client.Generate(ctx, request)
	if err != nil {
		return fishaudio.Result{}, err
	}
	a.mu.Lock()
	a.lastResult = result
	a.mu.Unlock()
	return result, nil
}

func (a *App) CancelGeneration() {
	a.generationMu.Lock()
	if a.generationCancel != nil {
		a.generationCancel()
	}
	a.generationMu.Unlock()
}

func (a *App) SaveAudio() (string, error) {
	a.mu.RLock()
	result := a.lastResult
	a.mu.RUnlock()
	if len(result.Audio) == 0 {
		return "", fmt.Errorf("сначала создайте аудио")
	}

	filename := fmt.Sprintf("fish-audio-%s.%s", time.Now().Format("20060102-150405"), result.Extension)
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:                "Сохранить аудио",
		DefaultFilename:      filename,
		CanCreateDirectories: true,
		Filters: []runtime.FileFilter{{
			DisplayName: "Аудио (*." + result.Extension + ")",
			Pattern:     "*." + result.Extension,
		}},
	})
	if err != nil || path == "" {
		return path, err
	}
	if err := os.WriteFile(path, result.Audio, 0o600); err != nil {
		return "", fmt.Errorf("записать аудио: %w", err)
	}
	return path, nil
}

func (a *App) SaveTimings() (string, error) {
	a.mu.RLock()
	result := a.lastResult
	a.mu.RUnlock()
	if len(result.Timings) == 0 {
		return "", fmt.Errorf("у текущего результата нет word timing")
	}

	payload := struct {
		Duration *float64               `json:"duration"`
		Segments []fishaudio.WordTiming `json:"segments"`
	}{Duration: result.Duration, Segments: result.Timings}
	encoded, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	encoded = append(encoded, '\n')

	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:                "Сохранить Word Timing",
		DefaultFilename:      "fish-audio-timings.json",
		CanCreateDirectories: true,
		Filters:              []runtime.FileFilter{{DisplayName: "JSON (*.json)", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return path, err
	}
	if err := os.WriteFile(path, encoded, 0o600); err != nil {
		return "", fmt.Errorf("записать timings: %w", err)
	}
	return path, nil
}
