package fishaudio

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearchVoicesPublicFilters(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/model/web" {
			t.Errorf("path = %q", r.URL.Path)
		}
		query := r.URL.Query()
		if query.Get("title") != "calm narrator" || query.Get("sort_by") != "score" {
			t.Errorf("query = %v", query)
		}
		if got := query["language"]; len(got) != 1 || got[0] != "ru" {
			t.Errorf("languages = %v", got)
		}
		if got := query["tag"]; len(got) != 2 || got[0] != "female" {
			t.Errorf("tags = %v", got)
		}
		sources := query["source"]
		wantSources := map[string]bool{"pvc": true, "licensed": true, "voice_design": true}
		if len(sources) != len(wantSources) {
			t.Errorf("sources = %v", sources)
		}
		for _, source := range sources {
			if !wantSources[source] {
				t.Errorf("unexpected source %q", source)
			}
		}
		writeVoiceJSON(t, w, `{
			"total": 1, "has_more": false,
			"items": [{
				"_id": "voice-1", "type": "tts", "state": "trained", "title": "Calm narrator",
				"author": {"_id": "author-1", "nickname": "Studio"},
				"source": "pvc", "licensed": true, "languages": ["ru"], "tags": ["female"]
			}]
		}`)
	}))
	defer server.Close()

	page, err := NewClient(server.URL, nil).SearchVoices(context.Background(), VoiceFilter{
		Scope: "public", Query: "calm narrator", Page: 1, PageSize: 30,
		Languages: []string{"ru"}, Tags: []string{"female", "narration"},
		Sources: []string{"professional", "safe"},
	})
	if err != nil {
		t.Fatalf("SearchVoices: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].Source != "pvc" || !page.Items[0].Licensed {
		t.Fatalf("items = %#v", page.Items)
	}
}

func TestSearchVoicesOfficialSource(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/model/default-voices":
			writeVoiceJSON(t, w, `[{"_id":"default-1","author":{"_id":"fish-official","nickname":"Fish Official"}}]`)
		case "/model/web":
			if got := r.URL.Query().Get("author_id"); got != "fish-official" {
				t.Errorf("author_id = %q", got)
			}
			writeVoiceJSON(t, w, `{"total":0,"items":[]}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	_, err := NewClient(server.URL, nil).SearchVoices(context.Background(), VoiceFilter{
		Scope: "public", Page: 1, Sources: []string{"official"},
	})
	if err != nil {
		t.Fatalf("SearchVoices: %v", err)
	}
}

func TestSearchVoicesMineUsesSelf(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/model" {
			t.Errorf("path = %q", r.URL.Path)
		}
		query := r.URL.Query()
		if query.Get("self") != "true" || query.Get("sort_by") != "created_at" {
			t.Errorf("query = %v", query)
		}
		writeVoiceJSON(t, w, `{"total":1,"items":[{"_id":"mine-1","type":"tts","state":"training","title":"Mine"}]}`)
	}))
	defer server.Close()

	page, err := NewClient(server.URL, nil).SearchVoices(context.Background(), VoiceFilter{
		Scope: "mine", Page: 1,
	})
	if err != nil {
		t.Fatalf("SearchVoices: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].State != "training" {
		t.Fatalf("items = %#v", page.Items)
	}
}

func TestSearchVoicesLikedAndBookmarked(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/user/self":
			writeVoiceJSON(t, w, `{"_id":"user-1"}`)
		case "/user/user-1/likes":
			if r.Header.Get("Authorization") != "Bearer key" {
				t.Errorf("missing auth")
			}
			writeVoiceJSON(t, w, `{"total":2,"items":[
				{"_id":"liked-1","type":"tts","state":"trained","title":"Calm","languages":["ru"],"tags":["female","narration"]},
				{"_id":"liked-2","type":"tts","state":"trained","title":"Loud","languages":["en"],"tags":["male"]}
			]}`)
		case "/user/user-1/marks":
			writeVoiceJSON(t, w, `{"total":1,"items":[{"_id":"marked-1","type":"tts","state":"trained","title":"Marked"}]}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	client.SetAPIKey("key")
	liked, err := client.SearchVoices(context.Background(), VoiceFilter{
		Scope: "liked", Query: "calm", Languages: []string{"ru"}, Tags: []string{"narration"}, Page: 1,
	})
	if err != nil {
		t.Fatalf("liked SearchVoices: %v", err)
	}
	if len(liked.Items) != 1 || liked.Items[0].ID != "liked-1" {
		t.Fatalf("liked items = %#v", liked.Items)
	}
	bookmarked, err := client.SearchVoices(context.Background(), VoiceFilter{Scope: "bookmarked", Page: 1})
	if err != nil {
		t.Fatalf("bookmarked SearchVoices: %v", err)
	}
	if len(bookmarked.Items) != 1 || bookmarked.Items[0].ID != "marked-1" {
		t.Fatalf("bookmarked items = %#v", bookmarked.Items)
	}
}

func writeVoiceJSON(t *testing.T, w http.ResponseWriter, body string) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if _, err := io.WriteString(w, body); err != nil {
		t.Error(err)
	}
	var decoded any
	if err := json.Unmarshal([]byte(body), &decoded); err != nil {
		t.Errorf("test JSON is invalid: %v", err)
	}
}
