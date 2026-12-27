package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cadmium228/fish-audio-wrapper/internal/fishaudio"
)

type script struct {
	Model  string            `json:"model"`
	Format string            `json:"format"`
	Cast   map[string]string `json:"cast"`
	Lines  []struct {
		ID           string   `json:"id"`
		Role         string   `json:"role"`
		Text         string   `json:"text"`
		Speed        *float64 `json:"speed"`
		Instructions string   `json:"instructions"`
		Start        *float64 `json:"start"`
	} `json:"lines"`
}

// IDs double as asset names on Windows. A script cannot select arbitrary paths.
var assetID = regexp.MustCompile(`^[\pL\pN_-]{1,96}$`)

func parseScript(data []byte) (script, error) {
	var s script
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&s); err != nil {
		return s, usage("invalid script: %v", err)
	}
	if d.Decode(new(any)) != io.EOF {
		return s, usage("expected one script object")
	}
	if len(s.Lines) == 0 {
		return s, usage("script needs a non-empty lines array")
	}
	s.Model = strings.TrimSpace(s.Model)
	switch s.Format {
	case "":
		s.Format = "wav"
	case "wav", "mp3", "opus", "pcm":
	default:
		return s, usage("invalid script format")
	}
	for role, id := range s.Cast {
		if strings.TrimSpace(role) == "" || strings.TrimSpace(id) == "" {
			return s, usage("cast requires non-empty role names and voice IDs")
		}
		s.Cast[role] = strings.TrimSpace(id)
	}
	seen := map[string]bool{"manifest": true}
	for i, line := range s.Lines {
		id := strings.ToLower(line.ID)
		if !assetID.MatchString(id) || !filepath.IsLocal(id+".json") || seen[id] {
			return s, usage("line %d: invalid, reserved or duplicate asset id", i+1)
		}
		seen[id] = true
		if strings.TrimSpace(line.Text) == "" || strings.Contains(line.Text, "<|speaker:") {
			return s, usage("%s: provide single-speaker text", id)
		}
		if (len(s.Cast) > 0 || line.Role != "") && s.Cast[line.Role] == "" {
			return s, usage("%s: choose a role defined in cast", id)
		}
		if line.Speed != nil && (*line.Speed < 0.5 || *line.Speed > 2) {
			return s, usage("%s: speed must be between 0.5 and 2", id)
		}
		if line.Start != nil && *line.Start < 0 {
			return s, usage("%s: start must be non-negative", id)
		}
	}
	return s, nil
}

func batch(ctx context.Context, args []string) (any, error) {
	fs := flags("batch")
	input := fs.String("input", "", "UTF-8 JSON script or - for stdin: {\"lines\":[{\"id\":\"intro\",\"text\":\"Hello\"}]}")
	dir := fs.String("out-dir", "", "new directory for audio, timing JSON and manifest.json")
	dry := fs.Bool("dry-run", false, "validate and count jobs offline without creating files or spending credits")
	srt := fs.Bool("srt", false, "write SRT per line")
	vtt := fs.Bool("vtt", false, "write WebVTT per line")
	timeout := fs.Duration("timeout", 10*time.Minute, "deadline for the entire batch")
	if err := parse(fs, args); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	if strings.TrimSpace(*dir) == "" || *dir == "-" {
		return nil, usage("provide --out-dir for the new batch")
	}
	data, err := readInput(ctx, *input)
	if err != nil {
		return nil, err
	}
	s, err := parseScript(data)
	if err != nil {
		return nil, err
	}
	*dir = filepath.Clean(*dir)
	if _, err := os.Lstat(*dir); err == nil {
		return nil, usage("--out-dir already exists; choose a new directory")
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	characters := 0
	for _, line := range s.Lines {
		characters += utf8.RuneCountInString(line.Text)
	}
	info := map[string]any{"outDir": *dir, "dryRun": *dry, "requests": len(s.Lines), "textCharacters": characters, "format": s.Format}
	if *dry {
		return info, nil
	}

	client, err := clientWithKey()
	if err != nil {
		return nil, err
	}
	if s.Model == "" {
		_, s.Model, err = publicClient().DiscoverModels(ctx)
		if err != nil {
			return nil, fmt.Errorf("set model in script to skip model discovery: %w", err)
		}
	}
	// Reserve the directory once. A competing process cannot accidentally
	// submit the same set of billable requests to populate this directory.
	if err = os.MkdirAll(filepath.Dir(*dir), 0o700); err != nil {
		return nil, err
	}
	if err = os.Mkdir(*dir, 0o700); err != nil {
		return nil, err
	}

	completed := make([]map[string]any, 0, len(s.Lines))
	var failure error
	for _, line := range s.Lines {
		base := filepath.Join(*dir, line.ID)
		extras := []sidecar{{"json", base + ".json"}}
		if *srt {
			extras = append(extras, sidecar{"srt", base + ".srt"})
		}
		if *vtt {
			extras = append(extras, sidecar{"vtt", base + ".vtt"})
		}
		req := fishaudio.GenerateRequest{Text: line.Text, Instructions: line.Instructions, Model: s.Model, Format: s.Format, VoiceID: s.Cast[line.Role], Speed: 1, WordTiming: true}
		if line.Speed != nil {
			req.Speed = *line.Speed
		}
		item, err := synthesize(ctx, client, req, base+"."+s.Format, extras)
		if item != nil {
			item["id"] = line.ID
			item["role"] = line.Role
			if line.Start != nil {
				item["start"] = *line.Start
			}
		}
		if err != nil {
			info["failedId"] = line.ID
			if item != nil {
				info["incomplete"] = item
			}
			failure = fmt.Errorf("%s: %w", line.ID, err)
			break
		}
		completed = append(completed, item)
	}
	info["completed"] = len(completed)
	info["lines"] = completed
	manifest := filepath.Join(*dir, "manifest.json")
	encoded, err := json.MarshalIndent(info, "", "  ")
	if err == nil {
		err = writeNew(manifest, append(encoded, '\n'))
	}
	if err != nil {
		return info, errors.Join(failure, err)
	}
	info["manifest"] = manifest
	return info, failure
}
