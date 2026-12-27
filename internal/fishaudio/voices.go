package fishaudio

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ErrProfileRequired means the key cannot identify a profile for public likes.
var ErrProfileRequired = errors.New("Укажите ID или ссылку на профиль Fish Audio")

type rawVoice struct {
	ID          string   `json:"_id"`
	Type        string   `json:"type"`
	State       string   `json:"state"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	CoverImage  string   `json:"cover_image"`
	Languages   []string `json:"languages"`
	Tags        []string `json:"tags"`
	TaskCount   int      `json:"task_count"`
	Source      string   `json:"source"`
	Licensed    bool     `json:"licensed"`
	Author      struct {
		ID       string `json:"_id"`
		Nickname string `json:"nickname"`
	} `json:"author"`
	Samples []struct {
		Title string `json:"title"`
		Text  string `json:"text"`
		Audio string `json:"audio"`
	} `json:"samples"`
}

type rawVoicePage struct {
	Items   []rawVoice `json:"items"`
	Total   int        `json:"total"`
	HasMore *bool      `json:"has_more"`
}

func (c *Client) SearchVoices(ctx context.Context, filter VoiceFilter) (VoicePage, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 30
	}
	if filter.PageSize > 100 {
		filter.PageSize = 100
	}
	scope := strings.ToLower(strings.TrimSpace(filter.Scope))
	if scope == "" {
		scope = "public"
	}

	values := url.Values{}
	values.Set("page_size", strconv.Itoa(filter.PageSize))
	values.Set("page_number", strconv.Itoa(filter.Page))
	if query := strings.TrimSpace(filter.Query); query != "" {
		values.Set("title", query)
	}
	for _, language := range uniqueStrings(filter.Languages) {
		values.Add("language", language)
	}
	for _, tag := range uniqueStrings(filter.Tags) {
		values.Add("tag", tag)
	}

	path := "/model/web"
	liked := scope == "liked" || scope == "likes"
	var profileID string
	switch scope {
	case "public", "explore":
		values.Set("sort_by", "score")
		if err := c.applySourceFilters(ctx, values, filter.Sources); err != nil {
			return VoicePage{}, err
		}
	case "mine", "own":
		path = "/model"
		values.Set("self", "true")
		values.Set("sort_by", "created_at")
		for _, source := range uniqueStrings(filter.Sources) {
			if source == "official" {
				return VoicePage{}, fmt.Errorf("fishaudio: official source filter is only available for public voices")
			}
		}
		values.Del("source")
	case "liked", "likes", "bookmarked", "bookmarks", "marked":
		var userID string
		var err error
		if liked && strings.TrimSpace(filter.ProfileID) != "" {
			userID, err = parseProfileID(filter.ProfileID)
		} else {
			userID, err = c.currentUserID(ctx)
		}
		if err != nil {
			return VoicePage{}, err
		}
		// A pasted key can have the same shape as a profile ID. Never put
		// the configured key into the public URL or return it to the UI.
		c.mu.RLock()
		isKey := strings.EqualFold(userID, c.apiKey)
		c.mu.RUnlock()
		if isKey {
			return VoicePage{}, ErrProfileRequired
		}
		path = "/user/" + url.PathEscape(userID)
		if liked {
			profileID = userID
			path += "/likes"
		} else {
			path += "/marks"
		}
		// These account endpoints only paginate; filtering is applied locally.
		values.Del("title")
		values.Del("language")
		values.Del("tag")
	default:
		return VoicePage{}, fmt.Errorf("fishaudio: unsupported voice scope %q", filter.Scope)
	}

	payload, err := c.fetchRawVoicePage(ctx, path, values, liked)
	if err != nil {
		return VoicePage{}, err
	}

	result := VoicePage{Items: make([]Voice, 0, len(payload.Items)), Total: payload.Total, ProfileID: profileID}
	for _, item := range payload.Items {
		voice, ok := voiceFromRaw(item)
		if !ok {
			continue
		}
		if scope != "public" && scope != "explore" && scope != "mine" && scope != "own" && !voiceMatches(voice, filter) {
			continue
		}
		if (scope == "mine" || scope == "own") && len(filter.Sources) > 0 && !voiceMatchesSources(voice, filter.Sources) {
			continue
		}
		result.Items = append(result.Items, voice)
	}
	if payload.HasMore != nil {
		result.HasMore = *payload.HasMore
	} else {
		result.HasMore = (filter.Page-1)*filter.PageSize+len(payload.Items) < payload.Total
	}
	return result, nil
}

func (c *Client) fetchRawVoicePage(ctx context.Context, path string, values url.Values, publicLikes bool) (rawVoicePage, error) {
	req, err := c.newRequest(ctx, http.MethodGet, path+"?"+values.Encode(), nil)
	if err != nil {
		return rawVoicePage{}, err
	}
	if publicLikes {
		// This public web endpoint does not accept an API key as a web session.
		req.Header.Del("Authorization")
	}
	resp, err := c.do(req)
	if err != nil {
		return rawVoicePage{}, err
	}
	defer resp.Body.Close()
	if publicLikes {
		switch resp.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return rawVoicePage{}, fmt.Errorf("Лайки этого профиля недоступны публично (HTTP %d). Проверьте профиль и настройки доступа в Fish Audio", resp.StatusCode)
		case http.StatusNotFound:
			return rawVoicePage{}, errors.New("Профиль или его список лайков не найден. Проверьте ID профиля Fish Audio")
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return rawVoicePage{}, c.responseError(req, resp)
	}
	body, err := readLimited(resp.Body, maxJSONBytes)
	if err != nil {
		return rawVoicePage{}, fmt.Errorf("fishaudio: read voice list: %w", c.redactError(err))
	}
	var payload rawVoicePage
	if err := json.Unmarshal(body, &payload); err != nil {
		return rawVoicePage{}, fmt.Errorf("fishaudio: decode voice list: %w", err)
	}
	return payload, nil
}

func voiceFromRaw(item rawVoice) (Voice, bool) {
	if item.ID == "" || (item.Type != "" && item.Type != "tts") {
		return Voice{}, false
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
	return Voice{
		ID:          item.ID,
		Title:       item.Title,
		Description: item.Description,
		CoverImage:  publicCoverURL(item.CoverImage),
		Languages:   item.Languages,
		Tags:        item.Tags,
		TaskCount:   item.TaskCount,
		State:       item.State,
		Samples:     samples,
		AuthorID:    item.Author.ID,
		AuthorName:  item.Author.Nickname,
		Source:      item.Source,
		Licensed:    item.Licensed,
	}, true
}

func (c *Client) applySourceFilters(ctx context.Context, values url.Values, sources []string) error {
	for _, source := range uniqueStrings(sources) {
		switch source {
		case "official":
			authorID, err := c.officialAuthorID(ctx)
			if err != nil {
				return err
			}
			values.Set("author_id", authorID)
		case "professional", "pvc":
			values.Add("source", "pvc")
		case "safe", "licensed":
			values.Add("source", "licensed")
			values.Add("source", "voice_design")
		}
	}
	return nil
}

func (c *Client) officialAuthorID(ctx context.Context) (string, error) {
	c.mu.RLock()
	cached := c.officialAuthor
	c.mu.RUnlock()
	if cached != "" {
		return cached, nil
	}
	req, err := c.newRequest(ctx, http.MethodGet, "/model/default-voices?language=en", nil)
	if err != nil {
		return "", err
	}
	resp, err := c.do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", c.responseError(req, resp)
	}
	body, err := readLimited(resp.Body, maxJSONBytes)
	if err != nil {
		return "", fmt.Errorf("fishaudio: read default voices: %w", c.redactError(err))
	}
	var items []rawVoice
	if err := json.Unmarshal(body, &items); err != nil {
		return "", fmt.Errorf("fishaudio: decode default voices: %w", err)
	}
	for _, item := range items {
		if item.Author.ID != "" {
			c.mu.Lock()
			c.officialAuthor = item.Author.ID
			c.mu.Unlock()
			return item.Author.ID, nil
		}
	}
	return "", fmt.Errorf("fishaudio: default voices return no author")
}

// parseProfileID accepts only a Fish Audio profile ID or a link to one.
// Never follow a supplied URL or put its query parameters in a request.
func parseProfileID(raw string) (string, error) {
	id := strings.TrimSpace(raw)
	if strings.Contains(id, "://") {
		u, err := url.Parse(id)
		if err != nil || u.Scheme != "https" || u.User != nil ||
			(!strings.EqualFold(u.Host, "fish.audio") && !strings.EqualFold(u.Host, "www.fish.audio")) {
			return "", ErrProfileRequired
		}
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) < 2 || parts[len(parts)-2] != "u" {
			return "", ErrProfileRequired
		}
		id = parts[len(parts)-1]
	}
	if len(id) != 32 {
		return "", ErrProfileRequired
	}
	if _, err := hex.DecodeString(id); err != nil {
		return "", ErrProfileRequired
	}
	return strings.ToLower(id), nil
}

func (c *Client) currentUserID(ctx context.Context) (string, error) {
	c.mu.RLock()
	cached := c.userID
	c.mu.RUnlock()
	if cached != "" {
		return cached, nil
	}
	// /user/self expects a browser session. Neither an API key ID nor a
	// team ID represents a public profile.
	req, err := c.newRequest(ctx, http.MethodGet, "/wallet/self/api-credit", nil)
	if err != nil {
		return "", err
	}
	if req.Header.Get("Authorization") == "" {
		return "", ErrProfileRequired
	}
	id, err := c.walletProfile(req)
	if errors.Is(err, ErrProfileRequired) {
		id, err = c.workspaceAuthor(ctx)
	}
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if req.Header.Get("Authorization") != "Bearer "+c.apiKey {
		return "", errors.New("API-ключ изменился. Обновите список голосов")
	}
	c.userID = id
	return id, nil
}

func (c *Client) walletProfile(req *http.Request) (string, error) {
	resp, err := c.do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", ErrProfileRequired
	}
	body, err := readLimited(resp.Body, maxJSONBytes)
	if err != nil {
		return "", fmt.Errorf("fishaudio: read current user: %w", c.redactError(err))
	}
	var wallet struct {
		UserID string `json:"user_id"`
	}
	if err := json.Unmarshal(body, &wallet); err != nil {
		return "", fmt.Errorf("Не удалось прочитать профиль из ответа Fish Audio. %w", ErrProfileRequired)
	}
	return parseProfileID(wallet.UserID)
}

// A restricted key may only list its own models. Do not arbitrarily pick
// the first voice of a shared workspace or infer a user from a partial page.
func (c *Client) workspaceAuthor(ctx context.Context) (string, error) {
	page, err := c.SearchVoices(ctx, VoiceFilter{Scope: "mine", PageSize: 100})
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", ErrProfileRequired
	}
	if len(page.Items) == 0 || page.HasMore || page.Total > len(page.Items) {
		return "", ErrProfileRequired
	}
	id := page.Items[0].AuthorID
	for _, v := range page.Items[1:] {
		if v.AuthorID != id {
			return "", ErrProfileRequired
		}
	}
	return parseProfileID(id)
}

func (c *Client) VoiceLanguages(ctx context.Context) ([]string, error) {
	req, err := c.newRequest(ctx, http.MethodGet, "/model/languages", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, c.responseError(req, resp)
	}
	body, err := readLimited(resp.Body, maxJSONBytes)
	if err != nil {
		return nil, fmt.Errorf("fishaudio: read voice languages: %w", c.redactError(err))
	}
	var languages []string
	if err := json.Unmarshal(body, &languages); err != nil {
		return nil, fmt.Errorf("fishaudio: decode voice languages: %w", err)
	}
	return uniqueStrings(languages), nil
}

func voiceMatches(voice Voice, filter VoiceFilter) bool {
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	if query != "" {
		haystack := strings.ToLower(strings.Join([]string{
			voice.Title,
			voice.Description,
			strings.Join(voice.Tags, " "),
		}, " "))
		if !strings.Contains(haystack, query) {
			return false
		}
	}
	for _, language := range filter.Languages {
		if !containsFold(voice.Languages, language) {
			return false
		}
	}
	for _, tag := range filter.Tags {
		if !containsFold(voice.Tags, tag) {
			return false
		}
	}
	return voiceMatchesSources(voice, filter.Sources)
}

func voiceMatchesSources(voice Voice, sources []string) bool {
	if len(sources) == 0 {
		return true
	}
	for _, source := range sources {
		switch source {
		case "official":
			if strings.EqualFold(voice.AuthorName, "Fish Official") {
				return true
			}
		case "professional", "pvc":
			if voice.Source == "pvc" {
				return true
			}
		case "safe", "licensed":
			if voice.Licensed || voice.Source == "licensed" || voice.Source == "voice_design" {
				return true
			}
		}
	}
	return false
}

func containsFold(values []string, wanted string) bool {
	for _, value := range values {
		if strings.EqualFold(value, wanted) {
			return true
		}
	}
	return false
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		key := strings.ToLower(value)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, value)
	}
	return result
}
