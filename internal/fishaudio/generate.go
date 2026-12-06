package fishaudio

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
)

const maxAudioBytes = 64 << 20

// Generate synthesizes speech, using the timestamp stream when requested.
func (c *Client) Generate(ctx context.Context, request GenerateRequest) (Result, error) {
	if strings.TrimSpace(request.Text) == "" {
		return Result{}, fmt.Errorf("fishaudio: text must not be empty")
	}
	model := strings.TrimSpace(request.Model)
	if model == "" {
		return Result{}, fmt.Errorf("fishaudio: model must not be empty")
	}
	if math.IsNaN(request.Speed) || math.IsInf(request.Speed, 0) || request.Speed < 0.5 || request.Speed > 2.0 {
		return Result{}, fmt.Errorf("fishaudio: speed must be between 0.5 and 2.0")
	}
	format := strings.TrimSpace(request.Format)
	mime, extension, ok := formatInfo(format)
	if !ok {
		return Result{}, fmt.Errorf("fishaudio: unsupported format %q (want wav, pcm, mp3, or opus)", request.Format)
	}

	text := request.Text
	if instructions := strings.TrimSpace(request.Instructions); instructions != "" {
		text = "[" + instructions + "]\n" + text
	}
	voiceIDs := make([]string, 0, len(request.VoiceIDs))
	for _, voiceID := range request.VoiceIDs {
		if voiceID = strings.TrimSpace(voiceID); voiceID != "" {
			voiceIDs = append(voiceIDs, voiceID)
		}
	}
	var referenceID any
	if len(voiceIDs) > 0 {
		referenceID = voiceIDs
	} else if voiceID := strings.TrimSpace(request.VoiceID); voiceID != "" {
		referenceID = voiceID
	}
	payload := struct {
		Text        string `json:"text"`
		ReferenceID any    `json:"reference_id,omitempty"`
		Format      string `json:"format"`
		Prosody     struct {
			Speed float64 `json:"speed"`
		} `json:"prosody"`
	}{
		Text:        text,
		ReferenceID: referenceID,
		Format:      format,
	}
	payload.Prosody.Speed = request.Speed
	body, err := json.Marshal(payload)
	if err != nil {
		return Result{}, fmt.Errorf("fishaudio: encode TTS request: %w", err)
	}

	path := "/v1/tts"
	if request.WordTiming {
		path = "/v1/tts/stream/with-timestamp"
	}
	req, err := c.newRequest(ctx, http.MethodPost, path, bytes.NewReader(body))
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("model", model)
	if request.WordTiming {
		req.Header.Set("Accept", "text/event-stream")
	}
	resp, err := c.do(req)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Result{}, c.responseError(req, resp)
	}
	contentType := strings.ToLower(resp.Header.Get("Content-Type"))
	if request.WordTiming {
		if contentType != "" && !strings.HasPrefix(contentType, "text/event-stream") {
			return Result{}, fmt.Errorf("fishaudio: timestamp stream returned unexpected content type %q", contentType)
		}
	} else if strings.HasPrefix(contentType, "application/json") || strings.HasPrefix(contentType, "text/") {
		return Result{}, fmt.Errorf("fishaudio: audio request returned %q instead of audio", contentType)
	}

	result := Result{MIME: mime, Extension: extension}
	if request.WordTiming {
		audio, timings, duration, err := readTimestampStream(resp.Body)
		if err != nil {
			return Result{}, fmt.Errorf("fishaudio: read timestamp stream: %w", c.redactError(err))
		}
		result.Audio = audio
		result.Timings = timings
		result.Duration = duration
	} else {
		audio, err := readLimited(resp.Body, maxAudioBytes)
		if err != nil {
			return Result{}, fmt.Errorf("fishaudio: read generated audio (64 MiB limit): %w", c.redactError(err))
		}
		result.Audio = audio
	}
	result.AudioBase64 = base64.StdEncoding.EncodeToString(result.Audio)
	return result, nil
}

func formatInfo(format string) (mime, extension string, ok bool) {
	switch format {
	case "wav":
		return "audio/wav", "wav", true
	case "pcm":
		return "application/octet-stream", "pcm", true
	case "mp3":
		return "audio/mpeg", "mp3", true
	case "opus":
		return "audio/ogg", "opus", true
	default:
		return "", "", false
	}
}
