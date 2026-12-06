package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cadmium228/fish-audio-wrapper/internal/fishaudio"
	"github.com/cadmium228/fish-audio-wrapper/internal/settings"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/zalando/go-keyring"
)

const (
	credentialService   = "fish-audio-wrapper"
	credentialAccount   = "api-key"
	maxCloneFiles       = 20
	maxCloneSampleBytes = 25 << 20
	maxCloneUploadBytes = 80 << 20
	maxCloneTitleLength = 80
	maxCloneDescription = 500
)

type CloneSampleInfo struct {
	Token string `json:"token"`
	Name  string `json:"name"`
	Size  int64  `json:"size"`
}

type CloneVoiceInput struct {
	Title               string   `json:"title"`
	Description         string   `json:"description"`
	SampleTokens        []string `json:"sampleTokens"`
	EnhanceAudioQuality bool     `json:"enhanceAudioQuality"`
	GenerateSample      bool     `json:"generateSample"`
}

type approvedSample struct {
	Path        string
	Name        string
	ContentType string
	Size        int64
}

var speakerTagPattern = regexp.MustCompile(`<\|speaker:(\d+)\|>`)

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

type GenerationInput struct {
	Text            string             `json:"text"`
	Instructions    string             `json:"instructions"`
	Model           string             `json:"model"`
	VoiceID         string             `json:"voiceId"`
	VoiceTitle      string             `json:"voiceTitle"`
	VoiceCoverImage string             `json:"voiceCoverImage"`
	Format          string             `json:"format"`
	Speed           float64            `json:"speed"`
	WordTiming      bool               `json:"wordTiming"`
	MultiSpeaker    bool               `json:"multiSpeaker"`
	Speakers        []settings.Speaker `json:"speakers"`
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

	mu              sync.RWMutex
	store           *settings.Store
	credentials     credentialStore
	client          *fishaudio.Client
	data            settings.Data
	apiKey          string
	keySaved        bool
	startupError    string
	lastResult      fishaudio.Result
	approvedSamples map[string]approvedSample

	generationMu     sync.Mutex
	generationCancel context.CancelFunc
}

func NewApp() *App {
	store, err := settings.NewStore()
	app := &App{
		store:           store,
		credentials:     systemCredentials{},
		client:          fishaudio.NewClient("", nil),
		data:            settings.Data{Preferences: settings.DefaultPreferences()},
		approvedSamples: make(map[string]approvedSample),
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

func (a *App) SearchVoices(filter fishaudio.VoiceFilter) (fishaudio.VoicePage, error) {
	return a.client.SearchVoices(a.ctx, filter)
}

func (a *App) VoiceLanguages() ([]string, error) {
	return a.client.VoiceLanguages(a.ctx)
}

func (a *App) ChooseVoiceSamples() ([]CloneSampleInfo, error) {
	paths, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Выберите аудио для клонирования",
		Filters: []runtime.FileFilter{{
			DisplayName: "Аудио (*.wav;*.mp3;*.m4a;*.opus)",
			Pattern:     "*.wav;*.mp3;*.m4a;*.opus",
		}},
	})
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return []CloneSampleInfo{}, nil
	}
	if len(paths) > maxCloneFiles {
		return nil, fmt.Errorf("можно выбрать не больше %d аудиофайлов", maxCloneFiles)
	}

	approved := make(map[string]approvedSample, len(paths))
	infos := make([]CloneSampleInfo, 0, len(paths))
	var total int64
	for _, selectedPath := range paths {
		absolute, err := filepath.Abs(selectedPath)
		if err != nil {
			return nil, fmt.Errorf("определить путь к аудио: %w", err)
		}
		extension := strings.ToLower(filepath.Ext(absolute))
		contentType, ok := cloneAudioContentType(extension)
		if !ok {
			return nil, fmt.Errorf("формат %s не поддерживается: нужны WAV, MP3, M4A или Opus", extension)
		}
		info, err := os.Stat(absolute)
		if err != nil {
			return nil, fmt.Errorf("прочитать аудиофайл: %w", err)
		}
		if !info.Mode().IsRegular() || info.Size() <= 0 {
			return nil, fmt.Errorf("аудиофайл %s пуст или недоступен", filepath.Base(absolute))
		}
		if info.Size() > maxCloneSampleBytes {
			return nil, fmt.Errorf("аудиофайл %s больше 25 МБ", filepath.Base(absolute))
		}
		total += info.Size()
		if total > maxCloneUploadBytes {
			return nil, fmt.Errorf("суммарный размер аудио больше 80 МБ")
		}
		token, err := newSampleToken()
		if err != nil {
			return nil, err
		}
		name := filepath.Base(absolute)
		approved[token] = approvedSample{
			Path:        absolute,
			Name:        name,
			ContentType: contentType,
			Size:        info.Size(),
		}
		infos = append(infos, CloneSampleInfo{Token: token, Name: name, Size: info.Size()})
	}

	a.mu.Lock()
	a.approvedSamples = approved
	a.mu.Unlock()
	return infos, nil
}

func (a *App) CloneVoice(input CloneVoiceInput) (fishaudio.Voice, error) {
	a.mu.RLock()
	hasKey := a.apiKey != ""
	approved := make(map[string]approvedSample, len(a.approvedSamples))
	for token, sample := range a.approvedSamples {
		approved[token] = sample
	}
	a.mu.RUnlock()
	if !hasKey {
		return fishaudio.Voice{}, fmt.Errorf("сначала добавьте API-ключ")
	}
	title := strings.TrimSpace(input.Title)
	if title == "" || len([]rune(title)) > maxCloneTitleLength {
		return fishaudio.Voice{}, fmt.Errorf("название голоса должно быть от 1 до %d символов", maxCloneTitleLength)
	}
	description := strings.TrimSpace(input.Description)
	if len([]rune(description)) > maxCloneDescription {
		return fishaudio.Voice{}, fmt.Errorf("описание не должно превышать %d символов", maxCloneDescription)
	}
	if len(input.SampleTokens) == 0 || len(input.SampleTokens) > maxCloneFiles {
		return fishaudio.Voice{}, fmt.Errorf("выберите от 1 до %d аудиофайлов", maxCloneFiles)
	}

	seenTokens := make(map[string]struct{}, len(input.SampleTokens))
	samples := make([]fishaudio.CloneSample, 0, len(input.SampleTokens))
	var total int64
	for _, token := range input.SampleTokens {
		if _, exists := seenTokens[token]; exists {
			return fishaudio.Voice{}, fmt.Errorf("аудиофайл выбран дважды")
		}
		seenTokens[token] = struct{}{}
		sample, ok := approved[token]
		if !ok {
			return fishaudio.Voice{}, fmt.Errorf("выбранный аудиофайл больше недоступен, выберите его заново")
		}
		data, err := os.ReadFile(sample.Path)
		if err != nil {
			return fishaudio.Voice{}, fmt.Errorf("прочитать %s: %w", sample.Name, err)
		}
		total += int64(len(data))
		if total > maxCloneUploadBytes {
			return fishaudio.Voice{}, fmt.Errorf("суммарный размер аудио больше 80 МБ")
		}
		samples = append(samples, fishaudio.CloneSample{
			Name:        sample.Name,
			ContentType: sample.ContentType,
			Data:        data,
		})
	}

	voice, err := a.client.CloneVoice(a.ctx, fishaudio.CloneRequest{
		Title:               title,
		Description:         description,
		Samples:             samples,
		EnhanceAudioQuality: input.EnhanceAudioQuality,
		GenerateSample:      input.GenerateSample,
	})
	if err != nil {
		return fishaudio.Voice{}, err
	}
	a.mu.Lock()
	a.approvedSamples = make(map[string]approvedSample)
	a.mu.Unlock()
	return voice, nil
}

func cloneAudioContentType(extension string) (string, bool) {
	switch extension {
	case ".wav":
		return "audio/wav", true
	case ".mp3":
		return "audio/mpeg", true
	case ".m4a":
		return "audio/mp4", true
	case ".opus":
		return "audio/ogg", true
	default:
		return "", false
	}
}

func newSampleToken() (string, error) {
	var value [8]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("создать идентификатор аудиофайла: %w", err)
	}
	return hex.EncodeToString(value[:]), nil
}

func (a *App) Generate(request GenerationInput) (fishaudio.Result, error) {
	a.mu.RLock()
	hasKey := a.apiKey != ""
	a.mu.RUnlock()
	if !hasKey {
		return fishaudio.Result{}, fmt.Errorf("сначала добавьте API-ключ")
	}

	voiceIDs := make([]string, 0, len(request.Speakers))
	if request.MultiSpeaker {
		if len(request.Speakers) < 2 {
			return fishaudio.Result{}, fmt.Errorf("для нескольких спикеров выберите минимум два голоса")
		}
		seen := make(map[string]struct{}, len(request.Speakers))
		for index, speaker := range request.Speakers {
			id := strings.TrimSpace(speaker.ID)
			if id == "" {
				return fishaudio.Result{}, fmt.Errorf("выберите голос для спикера %d", index+1)
			}
			if _, exists := seen[id]; exists {
				return fishaudio.Result{}, fmt.Errorf("один голос нельзя назначить нескольким спикерам")
			}
			seen[id] = struct{}{}
			voiceIDs = append(voiceIDs, id)
		}
		matches := speakerTagPattern.FindAllStringSubmatch(request.Text, -1)
		if len(matches) == 0 {
			return fishaudio.Result{}, fmt.Errorf("разметьте реплики тегами <|speaker:N|>")
		}
		for _, match := range matches {
			index, err := strconv.Atoi(match[1])
			if err != nil || index < 0 || index >= len(request.Speakers) {
				return fishaudio.Result{}, fmt.Errorf("в тексте используется спикер %s, но такой голос не настроен", match[1])
			}
		}
	}
	if err := a.SavePreferences(settings.Preferences{
		Model:           request.Model,
		VoiceID:         request.VoiceID,
		VoiceTitle:      request.VoiceTitle,
		VoiceCoverImage: request.VoiceCoverImage,
		Format:          request.Format,
		Speed:           request.Speed,
		WordTiming:      request.WordTiming,
		Instructions:    request.Instructions,
		MultiSpeaker:    request.MultiSpeaker,
		Speakers:        append([]settings.Speaker(nil), request.Speakers...),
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

	result, err := a.client.Generate(ctx, fishaudio.GenerateRequest{
		Text:         request.Text,
		Instructions: request.Instructions,
		Model:        request.Model,
		VoiceID:      request.VoiceID,
		VoiceIDs:     voiceIDs,
		Format:       request.Format,
		Speed:        request.Speed,
		WordTiming:   request.WordTiming,
	})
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
