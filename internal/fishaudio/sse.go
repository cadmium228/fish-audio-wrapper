package fishaudio

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
)

type timestampEvent struct {
	AudioBase64         string              `json:"audio_base64"`
	ChunkSeq            int                 `json:"chunk_seq"`
	ChunkAudioOffsetSec float64             `json:"chunk_audio_offset_sec"`
	Alignment           *timestampAlignment `json:"alignment"`
}

type timestampAlignment struct {
	Segments      []WordTiming `json:"segments"`
	AudioDuration float64      `json:"audio_duration"`
}

type timingSnapshot struct {
	offset    float64
	alignment timestampAlignment
}

func readTimestampStream(r io.Reader) ([]byte, []WordTiming, *float64, error) {
	audio := make([]byte, 0)
	snapshots := make(map[int]timingSnapshot)
	highestSeq := 0
	haveSeq := false

	err := readSSE(r, func(eventName, data string) error {
		if eventName == "error" {
			detail := errorDetail([]byte(data))
			if detail == "" {
				detail = "unknown stream error"
			}
			return fmt.Errorf("stream error: %s", detail)
		}
		if eventName != "" && eventName != "message" {
			return nil
		}
		var event timestampEvent
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			return fmt.Errorf("decode timestamp event: %w", err)
		}
		decoded, err := base64.StdEncoding.DecodeString(event.AudioBase64)
		if err != nil {
			return fmt.Errorf("decode audio for chunk %d: %w", event.ChunkSeq, err)
		}
		if len(decoded) > maxAudioBytes-len(audio) {
			return fmt.Errorf("generated audio exceeds 64 MiB limit")
		}
		audio = append(audio, decoded...)
		if !haveSeq || event.ChunkSeq > highestSeq {
			highestSeq = event.ChunkSeq
			haveSeq = true
		}
		if event.Alignment != nil {
			snapshots[event.ChunkSeq] = timingSnapshot{
				offset:    event.ChunkAudioOffsetSec,
				alignment: *event.Alignment,
			}
		}
		return nil
	})
	if err != nil {
		return nil, nil, nil, err
	}

	sequences := make([]int, 0, len(snapshots))
	for sequence := range snapshots {
		sequences = append(sequences, sequence)
	}
	sort.Ints(sequences)
	var timings []WordTiming
	for _, sequence := range sequences {
		snapshot := snapshots[sequence]
		for _, segment := range snapshot.alignment.Segments {
			timings = append(timings, WordTiming{
				Text:  segment.Text,
				Start: segment.Start + snapshot.offset,
				End:   segment.End + snapshot.offset,
			})
		}
	}
	var duration *float64
	if haveSeq {
		if snapshot, ok := snapshots[highestSeq]; ok {
			value := snapshot.offset + snapshot.alignment.AudioDuration
			duration = &value
		}
	}
	return audio, timings, duration, nil
}

func readSSE(r io.Reader, handle func(eventName, data string) error) error {
	reader := bufio.NewReader(r)
	eventName := ""
	dataLines := make([]string, 0, 1)

	dispatch := func() error {
		if eventName == "" && len(dataLines) == 0 {
			return nil
		}
		err := handle(eventName, strings.Join(dataLines, "\n"))
		eventName = ""
		dataLines = dataLines[:0]
		return err
	}

	for {
		line, readErr := reader.ReadString('\n')
		if len(line) > 0 {
			line = strings.TrimSuffix(line, "\n")
			line = strings.TrimSuffix(line, "\r")
			switch {
			case line == "":
				if err := dispatch(); err != nil {
					return err
				}
			case strings.HasPrefix(line, ":"):
			default:
				name, value, found := strings.Cut(line, ":")
				if !found {
					value = ""
				}
				value = strings.TrimPrefix(value, " ")
				switch name {
				case "event":
					eventName = value
				case "data":
					dataLines = append(dataLines, value)
				}
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				return dispatch()
			}
			return readErr
		}
	}
}
