package fishaudio

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var speakerTagPattern = regexp.MustCompile(`<\|speaker:(\d+)\|>`)

// ValidateSpeakers checks a tagged dialogue before saving settings or spending credits.
func ValidateSpeakers(text string, voiceIDs []string) error {
	if len(voiceIDs) < 2 {
		return fmt.Errorf("для нескольких спикеров выберите минимум два голоса")
	}
	if len(voiceIDs) > 6 {
		return fmt.Errorf("для диалога доступно до шести голосов")
	}
	seen := make(map[string]bool, len(voiceIDs))
	for index, id := range voiceIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			return fmt.Errorf("выберите голос для спикера %d", index+1)
		}
		if seen[id] {
			return fmt.Errorf("один голос нельзя назначить нескольким спикерам")
		}
		seen[id] = true
	}
	matches := speakerTagPattern.FindAllStringSubmatch(text, -1)
	if len(matches) == 0 {
		return fmt.Errorf("разметьте реплики тегами <|speaker:N|>")
	}
	for _, match := range matches {
		index, err := strconv.Atoi(match[1])
		if err != nil || index >= len(voiceIDs) {
			return fmt.Errorf("в тексте используется спикер %s, но такой голос не настроен", match[1])
		}
	}
	return nil
}
