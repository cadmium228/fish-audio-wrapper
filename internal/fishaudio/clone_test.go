package fishaudio

import (
	"context"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCloneVoiceMultipart(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/model" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "multipart/form-data" {
			t.Fatalf("content type = %q: %v", r.Header.Get("Content-Type"), err)
		}
		reader := multipart.NewReader(r.Body, params["boundary"])
		form, err := reader.ReadForm(8 << 20)
		if err != nil {
			t.Fatalf("ReadForm: %v", err)
		}
		defer form.RemoveAll()

		if form.Value["title"][0] != "My Voice" || form.Value["description"][0] != "Studio sample" {
			t.Errorf("fields = %#v", form.Value)
		}
		if form.Value["type"][0] != "tts" || form.Value["train_mode"][0] != "fast" || form.Value["visibility"][0] != "private" {
			t.Errorf("clone fields = %#v", form.Value)
		}
		if form.Value["generate_sample"][0] != "true" {
			t.Errorf("generate_sample = %#v", form.Value["generate_sample"])
		}
		files := form.File["voices"]
		if len(files) != 1 || files[0].Filename != "sample.wav" {
			t.Fatalf("files = %#v", files)
		}
		file, err := files[0].Open()
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(file)
		file.Close()
		if string(data) != "wav-data" {
			t.Fatalf("file data = %q", data)
		}
		w.WriteHeader(http.StatusCreated)
		writeVoiceJSON(t, w, `{
			"_id":"cloned-1","type":"tts","state":"training","title":"My Voice",
			"author":{"_id":"user-1","nickname":"Me"},"languages":["ru"],"tags":[]
		}`)
	}))
	defer server.Close()

	voice, err := NewClient(server.URL, nil).CloneVoice(context.Background(), CloneRequest{
		Title:               "My Voice",
		Description:         "Studio sample",
		Samples:             []CloneSample{{Name: "sample.wav", ContentType: "audio/wav", Data: []byte("wav-data")}},
		EnhanceAudioQuality: true,
		GenerateSample:      true,
	})
	if err != nil {
		t.Fatalf("CloneVoice: %v", err)
	}
	if voice.ID != "cloned-1" || voice.State != "training" {
		t.Fatalf("voice = %#v", voice)
	}
}

func TestCloneVoiceValidation(t *testing.T) {
	client := NewClient("https://example.invalid", nil)
	if _, err := client.CloneVoice(context.Background(), CloneRequest{}); err == nil {
		t.Fatal("empty clone request succeeded")
	}
	if _, err := client.CloneVoice(context.Background(), CloneRequest{
		Title:   "Voice",
		Samples: []CloneSample{{Name: "empty.wav"}},
	}); err == nil {
		t.Fatal("empty sample succeeded")
	}
}
