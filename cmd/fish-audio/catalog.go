package main

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/cadmium228/fish-audio-wrapper/internal/fishaudio"
)

func catalog(ctx context.Context, command string, args []string) (any, error) {
	fs := flags(command)
	timeout := fs.Duration("timeout", 30*time.Second, "deadline for the entire command")
	var filter fishaudio.VoiceFilter
	var ready bool
	if command == "voices" {
		fs.StringVar(&filter.Scope, "scope", "public", "public, mine or liked")
		fs.StringVar(&filter.ProfileID, "profile", "", "public Fish Audio profile URL or ID for --scope liked")
		fs.StringVar(&filter.Query, "query", "", "voice search term")
		fs.IntVar(&filter.Page, "page", 1, "page number, starting at 1")
		fs.IntVar(&filter.PageSize, "limit", 10, "page size before local filtering, 1–100")
		fs.BoolVar(&ready, "ready", true, "omit voices still training")
		repeated(fs, "language", "language code from fish-audio languages", &filter.Languages)
		repeated(fs, "tag", "voice tag", &filter.Tags)
		repeated(fs, "source", "official, professional or safe", &filter.Sources)
	}
	if err := parse(fs, args); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	client := publicClient()
	switch command {
	case "models":
		models, defaultID, err := client.DiscoverModels(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": models, "defaultModel": defaultID}, nil
	case "languages":
		languages, err := client.VoiceLanguages(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": languages}, nil
	}
	if filter.Page < 1 || filter.PageSize < 1 || filter.PageSize > 100 {
		return nil, usage("--page starts at 1; --limit must be between 1 and 100")
	}
	filter.ProfileID = strings.TrimSpace(filter.ProfileID)
	if filter.ProfileID != "" && filter.Scope != "liked" {
		return nil, usage("--profile requires --scope liked")
	}
	for _, source := range filter.Sources {
		if source != "official" && source != "professional" && source != "safe" {
			return nil, usage("--source must be official, professional or safe")
		}
		if source == "official" && filter.Scope == "mine" {
			return nil, usage("--source official cannot be used with --scope mine")
		}
	}
	switch filter.Scope {
	case "public":
	case "mine", "liked":
		if filter.ProfileID == "" {
			var err error
			client, err = clientWithKey()
			if err != nil {
				if filter.Scope == "liked" {
					return nil, usage("provide --profile with a public profile URL or ID, or configure a key for automatic lookup")
				}
				return nil, err
			}
		}
	default:
		return nil, usage("--scope must be public, mine or liked")
	}
	page, err := client.SearchVoices(ctx, filter)
	if errors.Is(err, fishaudio.ErrProfileRequired) {
		return nil, usage("set --profile to a public Fish Audio profile URL or ID")
	}
	if err != nil {
		return nil, err
	}
	if ready {
		page.Items = slices.DeleteFunc(page.Items, func(v fishaudio.Voice) bool { return v.State != "" && v.State != "trained" })
	}
	return struct {
		fishaudio.VoicePage
		Page     int `json:"page"`
		PageSize int `json:"pageSize"`
	}{page, filter.Page, filter.PageSize}, nil
}
