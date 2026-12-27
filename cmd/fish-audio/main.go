// Command fish-audio exposes Fish Audio to scripts without starting Wails.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/cadmium228/fish-audio-wrapper/internal/fishaudio"
	"github.com/cadmium228/fish-audio-wrapper/internal/settings"
	"github.com/zalando/go-keyring"
)

const version = "0.4.0"

const help = `fish-audio ` + version + ` — Fish Audio for scripts and agents

  fish-audio models                           List TTS models and the default
  fish-audio languages                        List available voice languages
  fish-audio voices --language ru --limit 5   Search voices, IDs and samples
  fish-audio generate --input - --out line.wav [--voice ID] [--srt] [--vtt]
  fish-audio batch --input script.json --out-dir folder [--timeout 10m] [--dry-run]
  fish-audio subtitles --input line.json --out line.srt
  fish-audio version

Use fish-audio COMMAND --help for options. All commands except help return JSON.
Errors go to stderr. Set FISH_AUDIO_API_KEY or use the key saved by the GUI.
Generation may incur charges. Timings are enabled by default. Files are never overwritten.`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	value, err := run(ctx, os.Args[1:])
	stop()
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err == nil {
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		if err = enc.Encode(value); err == nil {
			return
		}
		value = nil
	}
	code := 1
	var badArgs usageError
	switch {
	case errors.Is(err, context.Canceled):
		code = 130
	case errors.Is(err, context.DeadlineExceeded):
		code = 124
	case errors.As(err, &badArgs):
		code = 2
	case errors.Is(err, errKey):
		code = 3
	}
	failure := map[string]any{"code": code, "error": err.Error()}
	if value != nil {
		failure["partial"] = value
	}
	_ = json.NewEncoder(os.Stderr).Encode(failure)
	os.Exit(code)
}

func run(ctx context.Context, args []string) (any, error) {
	if len(args) == 0 || (len(args) == 1 && (args[0] == "help" || args[0] == "--help" || args[0] == "-h")) {
		fmt.Println(help)
		return nil, flag.ErrHelp
	}
	if len(args) == 2 && args[0] == "help" {
		args = []string{args[1], "--help"}
	}
	command, args := args[0], args[1:]
	switch command {
	case "--version", "version":
		if err := parse(flags("version"), args); err != nil {
			return nil, err
		}
		return map[string]string{"version": version}, nil
	case "models", "languages", "voices":
		return catalog(ctx, command, args)
	case "generate":
		return generate(ctx, args)
	case "subtitles":
		return subtitles(ctx, args)
	case "batch":
		return batch(ctx, args)
	default:
		return nil, usage("unknown command; see fish-audio --help")
	}
}

type usageError struct{ error }

func usage(format string, args ...any) error {
	return usageError{fmt.Errorf(format, args...)}
}

func flags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet("fish-audio "+name, flag.ContinueOnError)
	// Suppress the flag package's plain-text diagnostics on malformed input.
	fs.SetOutput(io.Discard)
	return fs
}

func parse(fs *flag.FlagSet, args []string) error {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fs.SetOutput(os.Stdout)
			fs.Usage()
			return err
		}
		return usage("%s: %v", fs.Name(), err)
	}
	if fs.NArg() != 0 {
		return usage("%s: unexpected positional arguments; see --help", fs.Name())
	}
	if timeout := fs.Lookup("timeout"); timeout != nil && timeout.Value.(flag.Getter).Get().(time.Duration) <= 0 {
		return usage("--timeout must be positive")
	}
	return nil
}

func repeated(fs *flag.FlagSet, name, description string, dest *[]string) {
	fs.Func(name, description+" (repeatable)", func(value string) error {
		value = strings.TrimSpace(value)
		if value == "" {
			return errors.New("empty value")
		}
		*dest = append(*dest, value)
		return nil
	})
}

// All commands set deadlines on their contexts, including multi-request jobs.
func publicClient() *fishaudio.Client {
	return fishaudio.NewClient("", &http.Client{})
}

var errKey = errors.New("set FISH_AUDIO_API_KEY or save the API key in the GUI")

func clientWithKey() (*fishaudio.Client, error) {
	key := strings.TrimSpace(os.Getenv("FISH_AUDIO_API_KEY"))
	if key == "" {
		saved, err := keyring.Get(settings.CredentialService, settings.CredentialAccount)
		if err != nil || strings.TrimSpace(saved) == "" {
			return nil, errKey
		}
		key = saved
	}
	client := publicClient()
	client.SetAPIKey(key)
	return client, nil
}
