package fishaudio

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
)

const (
	maxCloneSamples = 20
	maxCloneBytes   = 80 << 20
)

func (c *Client) CloneVoice(ctx context.Context, request CloneRequest) (Voice, error) {
	title := strings.TrimSpace(request.Title)
	if title == "" {
		return Voice{}, fmt.Errorf("fishaudio: clone title must not be empty")
	}
	if len(request.Samples) == 0 || len(request.Samples) > maxCloneSamples {
		return Voice{}, fmt.Errorf("fishaudio: provide between 1 and %d audio samples", maxCloneSamples)
	}
	total := 0
	for _, sample := range request.Samples {
		if len(sample.Data) == 0 {
			return Voice{}, fmt.Errorf("fishaudio: audio sample %q is empty", sample.Name)
		}
		total += len(sample.Data)
	}
	if total > maxCloneBytes {
		return Voice{}, fmt.Errorf("fishaudio: audio samples exceed the 80 MiB upload limit")
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	fields := [][2]string{
		{"type", "tts"},
		{"title", title},
		{"train_mode", "fast"},
		{"visibility", "private"},
		{"enhance_audio_quality", fmt.Sprintf("%t", request.EnhanceAudioQuality)},
		{"generate_sample", fmt.Sprintf("%t", request.GenerateSample)},
	}
	if description := strings.TrimSpace(request.Description); description != "" {
		fields = append(fields, [2]string{"description", description})
	}
	for _, field := range fields {
		if err := writer.WriteField(field[0], field[1]); err != nil {
			return Voice{}, fmt.Errorf("fishaudio: write clone field %s: %w", field[0], err)
		}
	}
	for _, sample := range request.Samples {
		header := make(textproto.MIMEHeader)
		name := strings.ReplaceAll(strings.ReplaceAll(sample.Name, `\`, `\\`), `"`, `\"`)
		header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="voices"; filename="%s"`, name))
		contentType := sample.ContentType
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		header.Set("Content-Type", contentType)
		part, err := writer.CreatePart(header)
		if err != nil {
			return Voice{}, fmt.Errorf("fishaudio: create clone file part: %w", err)
		}
		if _, err := part.Write(sample.Data); err != nil {
			return Voice{}, fmt.Errorf("fishaudio: write clone sample: %w", err)
		}
	}
	if err := writer.Close(); err != nil {
		return Voice{}, fmt.Errorf("fishaudio: finish clone form: %w", err)
	}

	req, err := c.newRequest(ctx, http.MethodPost, "/model", &body)
	if err != nil {
		return Voice{}, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp, err := c.do(req)
	if err != nil {
		return Voice{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Voice{}, c.responseError(req, resp)
	}
	response, err := readLimited(resp.Body, maxJSONBytes)
	if err != nil {
		return Voice{}, fmt.Errorf("fishaudio: read cloned voice: %w", c.redactError(err))
	}
	var item rawVoice
	if err := json.Unmarshal(response, &item); err != nil {
		return Voice{}, fmt.Errorf("fishaudio: decode cloned voice: %w", err)
	}
	voice, ok := voiceFromRaw(item)
	if !ok {
		return Voice{}, fmt.Errorf("fishaudio: API created an unusable voice")
	}
	return voice, nil
}
