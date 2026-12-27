// Package timeline exports the server's alignment, in seconds, for games and video editors.
package timeline

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/cadmium228/fish-audio-wrapper/internal/fishaudio"
)

// Document is shared by GUI export, CLI generation and offline subtitle conversion.
type Document struct {
	Duration *float64               `json:"duration"`
	Segments []fishaudio.WordTiming `json:"segments"`
}

func Encode(result fishaudio.Result, format string) ([]byte, error) {
	hasText := false
	var lastStart float64
	for i, w := range result.Timings {
		if !(w.Start >= lastStart && w.End >= w.Start && w.End < 9e15) {
			return nil, fmt.Errorf("некорректный интервал или порядок у сегмента %d", i+1)
		}
		hasText = hasText || strings.TrimSpace(w.Text) != ""
		lastStart = w.Start
	}
	if !hasText {
		return nil, fmt.Errorf("нет временных меток для экспорта")
	}
	if format == "json" {
		data, err := json.MarshalIndent(Document{result.Duration, result.Timings}, "", "  ")
		if err != nil {
			return nil, err
		}
		return append(data, '\n'), nil
	}
	if format != "srt" && format != "vtt" {
		return nil, fmt.Errorf("неизвестный формат таймингов %q", format)
	}
	return subtitles(result.Timings, format == "vtt")
}

// Keep the original segment boundaries. Break on pauses, sentence ends, long
// lines and long cues. An indivisible segment is never assigned guessed times.
func subtitles(words []fishaudio.WordTiming, vtt bool) ([]byte, error) {
	var out strings.Builder
	sep := ","
	if vtt {
		sep = "."
		out.WriteString("WEBVTT\n\n")
	}
	var line string
	var start, end int64
	count := 0
	flush := func() {
		count++
		if !vtt {
			fmt.Fprintln(&out, count)
		}
		fmt.Fprintf(&out, "%s --> %s\n%s\n\n", clockTime(start, sep), clockTime(max(start+1, end), sep), escape.Replace(line))
		line = ""
	}
	for _, w := range words {
		text := strings.Join(strings.Fields(w.Text), " ")
		if text == "" {
			continue
		}
		from, to := int64(math.Round(w.Start*1000)), int64(math.Round(w.End*1000))
		if line != "" && from >= end && from > start &&
			(from-end >= 600 || to-start > 5000 || utf8.RuneCountInString(line)+utf8.RuneCountInString(text)+1 > 42 ||
				strings.ContainsRune(".!?…。！？", lastRune(line))) {
			flush()
		}
		if line == "" {
			start, end = from, to
		} else {
			prior := lastRune(line)
			first, _ := utf8.DecodeRuneInString(text)
			if !strings.ContainsRune(".,:;!?%…。，！？、»)]}’", first) && !strings.ContainsRune("«([{‘", prior) && !(cjk(prior) && cjk(first)) {
				line += " "
			}
		}
		line += text
		end = max(to, end)
	}
	flush()
	return []byte(out.String()), nil
}

var escape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

func lastRune(text string) rune {
	r, _ := utf8.DecodeLastRuneInString(text)
	return r
}

func cjk(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana)
}

func clockTime(ms int64, separator string) string {
	return fmt.Sprintf("%02d:%02d:%02d%s%03d", ms/3600000, ms/60000%60, ms/1000%60, separator, ms%1000)
}
