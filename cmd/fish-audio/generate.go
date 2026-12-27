package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"time"

	"github.com/cadmium228/fish-audio-wrapper/internal/fishaudio"
	"github.com/cadmium228/fish-audio-wrapper/internal/timeline"
)

type sidecar struct {
	format string
	path   string
}

func generate(ctx context.Context, args []string) (any, error) {
	fs := flags("generate")
	var req fishaudio.GenerateRequest
	var ids []string
	fs.StringVar(&req.Text, "text", "", "text to speak, mutually exclusive with --input")
	input := fs.String("input", "", "UTF-8 text file, or - for stdin")
	repeated(fs, "voice", "voice ID in speaker order, up to six; omit for default", &ids)
	fs.StringVar(&req.Model, "model", "", "model ID, defaults to the current API default")
	fs.StringVar(&req.Format, "format", "", "mp3, wav, pcm or opus, inferred from --out when possible")
	fs.Float64Var(&req.Speed, "speed", 1, "playback speed, 0.5 to 2.0")
	fs.StringVar(&req.Instructions, "instructions", "", "delivery instructions, without enclosing brackets")
	out := fs.String("out", "", "required new audio file, defaults to .mp3 when no extension or format is given")
	timings := fs.String("timings", "", "new timing JSON file, defaults to the audio basename + .json")
	noTimings := fs.Bool("no-timings", false, "generate only audio")
	srt := fs.Bool("srt", false, "also write .srt subtitles alongside the audio")
	vtt := fs.Bool("vtt", false, "also write .vtt subtitles alongside the audio")
	timeout := fs.Duration("timeout", 5*time.Minute, "deadline including reading input and looking up the model")
	if err := parse(fs, args); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	if *out == "" || *out == "-" || strings.HasSuffix(*out, "/") || strings.HasSuffix(*out, "\\") {
		return nil, usage("--out must name an audio file")
	}
	if math.IsNaN(req.Speed) || req.Speed < 0.5 || req.Speed > 2 {
		return nil, usage("--speed must be between 0.5 and 2.0")
	}
	extension := filepath.Ext(*out)
	base := strings.TrimSuffix(*out, extension)
	req.Format = strings.ToLower(strings.TrimSpace(req.Format))
	if req.Format == "" {
		req.Format = strings.TrimPrefix(strings.ToLower(extension), ".")
		if req.Format == "" {
			req.Format = "mp3"
		}
	}
	switch req.Format {
	case "mp3", "wav", "pcm", "opus":
	default:
		return nil, usage("use an mp3, wav, pcm or opus file")
	}
	if extension == "" {
		*out += "." + req.Format
	} else if !strings.EqualFold(extension, "."+req.Format) {
		return nil, usage("--format does not match --out extension")
	}
	req.WordTiming = !*noTimings
	var extras []sidecar
	if req.WordTiming {
		if *timings == "" {
			*timings = base + ".json"
		}
		if !strings.EqualFold(filepath.Ext(*timings), ".json") {
			return nil, usage("--timings requires a .json file")
		}
		extras = append(extras, sidecar{"json", *timings})
		if *srt {
			extras = append(extras, sidecar{"srt", base + ".srt"})
		}
		if *vtt {
			extras = append(extras, sidecar{"vtt", base + ".vtt"})
		}
	} else if *srt || *vtt || *timings != "" {
		return nil, usage("--no-timings cannot be combined with --timings, --srt or --vtt")
	}
	if (req.Text == "") == (*input == "") {
		return nil, usage("specify exactly one of --text or --input (use --input - for stdin)")
	}
	if *input != "" {
		data, err := readInput(ctx, *input)
		if err != nil {
			return nil, err
		}
		req.Text = string(data)
	}
	if strings.TrimSpace(req.Text) == "" {
		return nil, usage("speech text is empty")
	}
	if len(ids) > 1 {
		if err := fishaudio.ValidateSpeakers(req.Text, ids); err != nil {
			return nil, usage("%v", err)
		}
		req.VoiceIDs = ids
	} else {
		if strings.Contains(req.Text, "<|speaker:") {
			return nil, usage("speaker tags require at least two --voice flags")
		}
		if len(ids) == 1 {
			req.VoiceID = ids[0]
		}
	}
	client, err := clientWithKey()
	if err != nil {
		return nil, err
	}
	// A custom timing path may create directories. Check fixed audio and
	// subtitle paths after it to catch collisions before spending credits.
	for _, file := range extras {
		if err = ensureNew(file.path); err != nil {
			return nil, err
		}
	}
	if err = ensureNew(*out); err != nil {
		return nil, err
	}
	req.Model = strings.TrimSpace(req.Model)
	if req.Model == "" {
		_, req.Model, err = publicClient().DiscoverModels(ctx)
		if err != nil {
			return nil, fmt.Errorf("specify --model to skip model discovery: %w", err)
		}
	}
	report, err := synthesize(ctx, client, req, *out, extras)
	if report == nil {
		return nil, err
	}
	return report, err
}

func synthesize(ctx context.Context, client *fishaudio.Client, req fishaudio.GenerateRequest, out string, extras []sidecar) (map[string]any, error) {
	result, err := client.Generate(ctx, req)
	if err != nil {
		return nil, err
	}
	if len(result.Audio) == 0 {
		return nil, errors.New("Fish Audio returned empty audio")
	}
	if err = writeNew(out, result.Audio); err != nil {
		return nil, err
	}

	// Once synthesis has succeeded, preserve paid audio even if an alignment
	// is missing or a sidecar cannot be saved. Report only completed files.
	report := map[string]any{
		"audio": out, "bytes": len(result.Audio), "format": req.Format,
		"model": req.Model, "duration": result.Duration, "segmentCount": len(result.Timings),
	}
	if len(req.VoiceIDs) > 0 {
		report["voiceIds"] = req.VoiceIDs
	} else if req.VoiceID != "" {
		report["voiceIds"] = []string{req.VoiceID}
	}
	if req.WordTiming && len(result.Timings) == 0 {
		return report, errors.New("audio saved but Fish Audio returned no timing segments")
	}
	for _, file := range extras {
		data, err := timeline.Encode(result, file.format)
		if err != nil {
			return report, err
		}
		if err = writeNew(file.path, data); err != nil {
			return report, err
		}
		name := file.format
		if name == "json" {
			name = "timings"
		}
		report[name] = file.path
	}
	return report, nil
}

func subtitles(ctx context.Context, args []string) (any, error) {
	fs := flags("subtitles")
	input := fs.String("input", "", "GUI or CLI timing JSON, or - for stdin")
	out := fs.String("out", "", "new .srt or .vtt file")
	if err := parse(fs, args); err != nil {
		return nil, err
	}
	format := strings.TrimPrefix(strings.ToLower(filepath.Ext(*out)), ".")
	if format != "srt" && format != "vtt" {
		return nil, usage("--out must name a .srt or .vtt file")
	}
	data, err := readInput(ctx, *input)
	if err != nil {
		return nil, err
	}
	var timing timeline.Document
	if err = json.Unmarshal(data, &timing); err != nil {
		return nil, usage("invalid timing JSON: %v", err)
	}
	if len(timing.Segments) == 0 {
		return nil, usage("timing JSON has no segments")
	}
	data, err = timeline.Encode(fishaudio.Result{Duration: timing.Duration, Timings: timing.Segments}, format)
	if err != nil {
		return nil, usage("invalid timings: %v", err)
	}
	if err = writeNew(*out, data); err != nil {
		return nil, err
	}
	return map[string]any{format: *out, "segmentCount": len(timing.Segments)}, nil
}
