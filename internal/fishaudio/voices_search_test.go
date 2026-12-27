package fishaudio

import (
	"context"
	"encoding/json"
	"errors"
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
	const id = "0c4f2a9e7d1b4e8f9a6c3b5d2e7f1a08"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/wallet/self/api-credit":
			if r.Header.Get("Authorization") != "Bearer key" {
				t.Errorf("missing auth")
			}
			writeVoiceJSON(t, w, `{"_id":"wallet","team_id":"team","user_id":"`+id+`"}`)
		case "/user/" + id + "/likes":
			if r.Header.Get("Authorization") != "" {
				t.Error("API key sent to public likes endpoint")
			}
			if r.URL.RawQuery != "page_number=1&page_size=30" {
				t.Errorf("unexpected likes query %s", r.URL.RawQuery)
			}
			writeVoiceJSON(t, w, `{"total":2,"items":[
				{"_id":"liked-1","type":"tts","state":"trained","title":"Calm","languages":["ru"],"tags":["female","narration"]},
				{"_id":"liked-2","type":"tts","state":"trained","title":"Loud","languages":["en"],"tags":["male"]}
			]}`)
		case "/user/" + id + "/marks":
			if r.Header.Get("Authorization") != "Bearer key" {
				t.Errorf("missing auth")
			}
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
	if liked.ProfileID != id || len(liked.Items) != 1 || liked.Items[0].ID != "liked-1" {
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

func TestLikesRestrictedKeyAndManualProfile(t *testing.T) {
	const id = "0c4f2a9e7d1b4e8f9a6c3b5d2e7f1a08"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/wallet/self/api-credit":
			if r.Header.Get("Authorization") != "Bearer scoped" {
				t.Error("unexpected wallet request")
			}
			w.WriteHeader(http.StatusUnauthorized)
			writeVoiceJSON(t, w, `{"message":"Invalid token"}`)
		case "/model":
			if r.URL.Query().Get("self") != "true" || r.Header.Get("Authorization") != "Bearer scoped" {
				t.Error("expected authenticated workspace models")
			}
			writeVoiceJSON(t, w, `{"total":0,"items":[]}`)
		case "/user/" + id + "/likes":
			if r.Header.Get("Authorization") != "" || r.URL.RawQuery != "page_number=2&page_size=10" {
				t.Error("unexpected credentials or query on public request")
			}
			writeVoiceJSON(t, w, `{"total":11,"items":[{"_id":"liked-11"}]}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	filter := VoiceFilter{Scope: "liked", Page: 2, PageSize: 10}
	for _, key := range []string{"scoped", ""} {
		client.SetAPIKey(key)
		if _, err := client.SearchVoices(context.Background(), filter); !errors.Is(err, ErrProfileRequired) {
			t.Fatalf("expected actionable profile error, got %v", err)
		}
		explicit := filter
		explicit.ProfileID = "https://fish.audio/u/" + id + "/?ref=private#likes"
		page, err := client.SearchVoices(context.Background(), explicit)
		if err != nil || page.ProfileID != id || len(page.Items) != 1 || page.Items[0].ID != "liked-11" {
			t.Fatalf("manual profile: page=%#v error=%v", page, err)
		}
	}
	for _, invalid := range []string{"../self", "https://other.example/u/" + id, "https://fish.audio/m/" + id} {
		filter.ProfileID = invalid
		if _, err := client.SearchVoices(context.Background(), filter); !errors.Is(err, ErrProfileRequired) {
			t.Fatalf("invalid profile %q: %v", invalid, err)
		}
	}
	client.SetAPIKey(id)
	filter.ProfileID = id
	if _, err := client.SearchVoices(context.Background(), filter); !errors.Is(err, ErrProfileRequired) {
		t.Fatalf("accepted active key as profile ID: %v", err)
	}
}

func TestLikesIdentityFollowsAPIKey(t *testing.T) {
	const first = "11111111111111111111111111111111"
	const second = "22222222222222222222222222222222"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/wallet/self/api-credit":
			switch r.Header.Get("Authorization") {
			case "Bearer key1":
				writeVoiceJSON(t, w, `{"user_id":"`+first+`"}`)
			case "Bearer key2":
				writeVoiceJSON(t, w, `{"user_id":"`+second+`"}`)
			default:
				writeVoiceJSON(t, w, `{"_id":"`+first+`"}`)
			}
		case "/model":
			writeVoiceJSON(t, w, `{"total":0,"items":[]}`)
		case "/user/" + first + "/likes":
			writeVoiceJSON(t, w, `{"total":0,"items":[]}`)
		case "/user/" + second + "/likes":
			w.WriteHeader(http.StatusForbidden)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	filter := VoiceFilter{Scope: "liked"}
	client.SetAPIKey("key1")
	if page, err := client.SearchVoices(context.Background(), filter); err != nil || page.ProfileID != first {
		t.Fatalf("first profile: page=%#v error=%v", page, err)
	}
	client.SetAPIKey("key2")
	if _, err := client.SearchVoices(context.Background(), filter); err == nil || errors.Is(err, ErrProfileRequired) {
		t.Fatalf("expected private likes error, got %v", err)
	}
	client.SetAPIKey("key3")
	if _, err := client.SearchVoices(context.Background(), filter); !errors.Is(err, ErrProfileRequired) {
		t.Fatalf("accepted wallet ID in place of user ID: %v", err)
	}
}

func TestLikesWorkspaceAuthor(t *testing.T) {
	const author = "0c4f2a9e7d1b4e8f9a6c3b5d2e7f1a08"
	const one = `{"_id":"a","author":{"_id":"` + author + `"}}`
	const two = `{"_id":"b","author":{"_id":"` + author + `"}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/wallet/self/api-credit":
			writeVoiceJSON(t, w, `{"user_id":"self"}`)
		case "/model":
			if r.URL.Query().Get("self") != "true" {
				t.Error("must use own models only")
			}
			switch r.Header.Get("Authorization") {
			case "Bearer single":
				writeVoiceJSON(t, w, `{"total":2,"items":[`+one+`,`+two+`]}`)
			case "Bearer partial":
				writeVoiceJSON(t, w, `{"total":3,"has_more":true,"items":[`+one+`]}`)
			case "Bearer shared":
				writeVoiceJSON(t, w, `{"total":2,"items":[`+one+`,{"_id":"b","author":{"_id":"11111111111111111111111111111111"}}]}`)
			default:
				t.Error("expected authenticated lookup")
			}
		case "/user/" + author + "/likes":
			if r.Header.Get("Authorization") != "" {
				t.Error("public likes must omit credentials")
			}
			writeVoiceJSON(t, w, `{"total":1,"items":[{"_id":"liked"}]}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()
	c := NewClient(server.URL, nil)
	c.SetAPIKey("single")
	filter := VoiceFilter{Scope: "liked"}
	if p, err := c.SearchVoices(context.Background(), filter); err != nil || len(p.Items) != 1 || p.ProfileID != author {
		t.Fatalf("workspace likes: %+v, %v", p, err)
	}
	for _, key := range []string{"partial", "shared"} {
		c.SetAPIKey(key)
		if _, err := c.SearchVoices(context.Background(), filter); !errors.Is(err, ErrProfileRequired) {
			t.Errorf("expected manual profile for %s: %v", key, err)
		}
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
