package fishaudio

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultBaseURL  = "https://api.fish.audio"
	publicAssetBase = "https://public-platform.r2.fish.audio"
	userAgent       = "fish-audio-wrapper/1.0"
	maxSchemaBytes  = 4 << 20
	maxJSONBytes    = 16 << 20
	maxErrorBytes   = 1 << 20
)

// Model describes a TTS model advertised by the API schema.
type Model struct {
	ID string `json:"id"`
}

type VoiceSample struct {
	Title    string `json:"title"`
	Text     string `json:"text"`
	AudioURL string `json:"audioUrl"`
}

// Voice is a voice that can be passed to Generate as VoiceID.
type Voice struct {
	ID          string        `json:"id"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	CoverImage  string        `json:"coverImage"`
	Languages   []string      `json:"languages"`
	Tags        []string      `json:"tags"`
	TaskCount   int           `json:"taskCount"`
	State       string        `json:"state"`
	Samples     []VoiceSample `json:"samples"`
	AuthorID    string        `json:"authorId"`
	AuthorName  string        `json:"authorName"`
	Source      string        `json:"source"`
	Licensed    bool          `json:"licensed"`
}

type VoiceFilter struct {
	Scope     string   `json:"scope"`
	ProfileID string   `json:"profileId,omitempty"` // Fish Audio profile ID or URL for public likes
	Query     string   `json:"query"`
	Page      int      `json:"page"`
	PageSize  int      `json:"pageSize"`
	Languages []string `json:"languages"`
	Tags      []string `json:"tags"`
	Sources   []string `json:"sources"`
}

type CloneSample struct {
	Name        string
	ContentType string
	Data        []byte
}

type CloneRequest struct {
	Title               string
	Description         string
	Samples             []CloneSample
	EnhanceAudioQuality bool
	GenerateSample      bool
}

// VoicePage contains one page of voices and the API's unfiltered total.
type VoicePage struct {
	Items     []Voice `json:"items"`
	Total     int     `json:"total"`
	HasMore   bool    `json:"hasMore"`
	ProfileID string  `json:"profileId,omitempty"`
}

// WordTiming locates a word or normalized text segment in the generated audio.
type WordTiming struct {
	Text  string  `json:"text"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

// GenerateRequest contains text-to-speech input and output options.
type GenerateRequest struct {
	Text         string   `json:"text"`
	Instructions string   `json:"instructions,omitempty"`
	Model        string   `json:"model"`
	VoiceID      string   `json:"voiceId,omitempty"`
	VoiceIDs     []string `json:"voiceIds,omitempty"`
	Format       string   `json:"format"`
	Speed        float64  `json:"speed"`
	WordTiming   bool     `json:"wordTiming"`
}

// Result contains generated audio and optional alignment data.
type Result struct {
	Audio       []byte       `json:"-"`
	AudioBase64 string       `json:"audioBase64"`
	MIME        string       `json:"mime"`
	Extension   string       `json:"extension"`
	Timings     []WordTiming `json:"timings"`
	Duration    *float64     `json:"duration"`
}

// Client calls the Fish Audio HTTP API.
type Client struct {
	baseURL    string
	httpClient *http.Client

	mu             sync.RWMutex
	apiKey         string
	userID         string
	officialAuthor string
}

// NewClient creates a client. Empty base URLs and nil HTTP clients use defaults.
func NewClient(baseURL string, httpClient *http.Client) *Client {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 5 * time.Minute}
	}
	return &Client{baseURL: baseURL, httpClient: httpClient}
}

// SetAPIKey sets the bearer token used by subsequent requests.
func (c *Client) SetAPIKey(key string) {
	c.mu.Lock()
	c.apiKey = strings.TrimSpace(key)
	c.userID = ""
	c.mu.Unlock()
}

// Ping checks that the configured API key can access the API.
func (c *Client) Ping(ctx context.Context) error {
	req, err := c.newRequest(ctx, http.MethodGet, "/apikey/self", nil)
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return c.responseError(req, resp)
	}
	_, err = io.Copy(io.Discard, io.LimitReader(resp.Body, 32<<10))
	if err != nil {
		return c.networkError(req, err)
	}
	return nil
}

// DiscoverModels reads the model enum and default from the current OpenAPI schema.
func (c *Client) DiscoverModels(ctx context.Context) (models []Model, defaultID string, err error) {
	req, err := c.newRequest(ctx, http.MethodGet, "/openapi.json", nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", c.responseError(req, resp)
	}
	body, err := readLimited(resp.Body, maxSchemaBytes)
	if err != nil {
		return nil, "", fmt.Errorf("fishaudio: read OpenAPI schema: %w", c.redactError(err))
	}

	var schema struct {
		Paths map[string]struct {
			Post struct {
				Parameters []struct {
					Name   string `json:"name"`
					In     string `json:"in"`
					Schema struct {
						Enum    []string `json:"enum"`
						Default string   `json:"default"`
					} `json:"schema"`
				} `json:"parameters"`
			} `json:"post"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(body, &schema); err != nil {
		return nil, "", fmt.Errorf("fishaudio: decode OpenAPI schema: %w", err)
	}
	operation, ok := schema.Paths["/v1/tts"]
	if !ok {
		return nil, "", fmt.Errorf("fishaudio: OpenAPI schema has no POST /v1/tts operation")
	}
	for _, parameter := range operation.Post.Parameters {
		if parameter.Name != "model" || parameter.In != "header" {
			continue
		}
		if len(parameter.Schema.Enum) == 0 {
			return nil, "", fmt.Errorf("fishaudio: OpenAPI model header has no enum")
		}
		if parameter.Schema.Default == "" {
			return nil, "", fmt.Errorf("fishaudio: OpenAPI model header has no default")
		}
		models = make([]Model, len(parameter.Schema.Enum))
		for i, id := range parameter.Schema.Enum {
			models[i] = Model{ID: id}
		}
		return models, parameter.Schema.Default, nil
	}
	return nil, "", fmt.Errorf("fishaudio: OpenAPI POST /v1/tts has no model header parameter")
}

// ListVoices returns ready TTS voices, ordered by the API's popularity score.
func (c *Client) ListVoices(ctx context.Context, query string, page, pageSize int) (VoicePage, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	values := url.Values{}
	values.Set("page_size", strconv.Itoa(pageSize))
	values.Set("page_number", strconv.Itoa(page))
	values.Set("title", query)
	values.Set("sort_by", "score")
	req, err := c.newRequest(ctx, http.MethodGet, "/model?"+values.Encode(), nil)
	if err != nil {
		return VoicePage{}, err
	}
	resp, err := c.do(req)
	if err != nil {
		return VoicePage{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return VoicePage{}, c.responseError(req, resp)
	}
	body, err := readLimited(resp.Body, maxJSONBytes)
	if err != nil {
		return VoicePage{}, fmt.Errorf("fishaudio: read voice list: %w", c.redactError(err))
	}
	var payload struct {
		Items []struct {
			ID          string   `json:"_id"`
			Type        string   `json:"type"`
			State       string   `json:"state"`
			Title       string   `json:"title"`
			Description string   `json:"description"`
			CoverImage  string   `json:"cover_image"`
			Languages   []string `json:"languages"`
			Tags        []string `json:"tags"`
			TaskCount   int      `json:"task_count"`
			Samples     []struct {
				Title string `json:"title"`
				Text  string `json:"text"`
				Audio string `json:"audio"`
			} `json:"samples"`
		} `json:"items"`
		Total   int   `json:"total"`
		HasMore *bool `json:"has_more"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return VoicePage{}, fmt.Errorf("fishaudio: decode voice list: %w", err)
	}

	result := VoicePage{Items: make([]Voice, 0, len(payload.Items)), Total: payload.Total}
	for _, item := range payload.Items {
		if item.ID == "" || (item.Type != "" && item.Type != "tts") || (item.State != "" && item.State != "trained") {
			continue
		}
		var samples []VoiceSample
		for _, sample := range item.Samples {
			audioURL, ok := publicAudioURL(sample.Audio)
			if !ok {
				continue
			}
			samples = append(samples, VoiceSample{
				Title:    sample.Title,
				Text:     sample.Text,
				AudioURL: audioURL,
			})
		}
		result.Items = append(result.Items, Voice{
			ID:          item.ID,
			Title:       item.Title,
			Description: item.Description,
			CoverImage:  publicCoverURL(item.CoverImage),
			Languages:   item.Languages,
			Tags:        item.Tags,
			TaskCount:   item.TaskCount,
			Samples:     samples,
		})
	}
	if payload.HasMore != nil {
		result.HasMore = *payload.HasMore
	} else {
		result.HasMore = (page-1)*pageSize+len(payload.Items) < payload.Total
	}
	return result, nil
}

func publicCoverURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if parsed, err := url.Parse(raw); err == nil && parsed.IsAbs() {
		if parsed.Scheme != "https" {
			return ""
		}
		return parsed.String()
	}
	return strings.TrimRight(publicAssetBase, "/") + "/" + strings.TrimLeft(raw, "/")
}

func publicAudioURL(raw string) (string, bool) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return "", false
	}
	return parsed.String(), true
}

func (c *Client) newRequest(ctx context.Context, method, path string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, fmt.Errorf("fishaudio: create %s %s request: %w", method, path, err)
	}
	req.Header.Set("User-Agent", userAgent)
	c.mu.RLock()
	key := c.apiKey
	c.mu.RUnlock()
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	return req, nil
}

func (c *Client) do(req *http.Request) (*http.Response, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, c.networkError(req, err)
	}
	return resp, nil
}

func (c *Client) networkError(req *http.Request, err error) error {
	return fmt.Errorf("fishaudio: %s %s: %w", req.Method, req.URL.RequestURI(), c.redactError(err))
}

func (c *Client) responseError(req *http.Request, resp *http.Response) error {
	body, readErr := readLimited(resp.Body, maxErrorBytes)
	detail := c.redact(errorDetail(body))
	if readErr != nil {
		detail = strings.TrimSpace(detail + " (error response truncated)")
	}
	if detail == "" {
		detail = "no error details"
	}
	return fmt.Errorf("fishaudio: %s %s: %s: %s", req.Method, req.URL.RequestURI(), resp.Status, detail)
}

func errorDetail(body []byte) string {
	var payload struct {
		Status  any    `json:"status"`
		Message string `json:"message"`
		Reason  string `json:"reason"`
	}
	if json.Unmarshal(body, &payload) == nil {
		parts := make([]string, 0, 3)
		if payload.Status != nil {
			parts = append(parts, "status "+fmt.Sprint(payload.Status))
		}
		if strings.TrimSpace(payload.Message) != "" {
			parts = append(parts, strings.TrimSpace(payload.Message))
		}
		if strings.TrimSpace(payload.Reason) != "" {
			parts = append(parts, "reason: "+strings.TrimSpace(payload.Reason))
		}
		if len(parts) > 0 {
			return strings.Join(parts, "; ")
		}
	}
	return strings.TrimSpace(string(body))
}

func readLimited(r io.Reader, limit int64) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return body[:limit], fmt.Errorf("response exceeds %d bytes", limit)
	}
	return body, nil
}

func (c *Client) redact(s string) string {
	c.mu.RLock()
	key := c.apiKey
	c.mu.RUnlock()
	if key == "" {
		return s
	}
	s = strings.ReplaceAll(s, key, "[redacted]")
	if escaped := url.QueryEscape(key); escaped != key {
		s = strings.ReplaceAll(s, escaped, "[redacted]")
	}
	return s
}

type redactedError struct {
	message string
	cause   error
}

func (e *redactedError) Error() string { return e.message }
func (e *redactedError) Unwrap() error { return e.cause }

func (c *Client) redactError(err error) error {
	message := c.redact(err.Error())
	if message == err.Error() {
		return err
	}
	return &redactedError{message: message, cause: err}
}
