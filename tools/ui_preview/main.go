package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const mockBackend = `
(() => {
  let connected = true;
  let saved = false;
  let generationCancel = null;
  const preferences = { model: "mock-model-a", voiceId: "voice-1", voiceTitle: "Super Smash Bros. 4/Ultimate Announcer", voiceCoverImage: "https://public-platform.r2.fish.audio/coverimage/90e65eaaf50e4470b8e6d43ee6afd7d5", format: "wav", speed: 1, wordTiming: true, instructions: "", multiSpeaker: false, speakers: [] };
  const models = [{ id: "mock-model-a" }, { id: "mock-model-b" }, { id: "mock-model-long-name-for-layout" }];
  const voices = [
    {
      id: "voice-1",
      title: "Super Smash Bros. 4/Ultimate Announcer",
      description: "Sample public voice used to test the real Fish Audio preview player.",
      coverImage: "https://public-platform.r2.fish.audio/coverimage/90e65eaaf50e4470b8e6d43ee6afd7d5",
      languages: ["en"],
      taskCount: 1200,
      samples: [{ title: "Default Sample", text: "Choose your fighter!", audioUrl: "https://platform.r2.fish.audio/task/265105e4556b4c0f906b0f426de988da.mp3" }]
    },
    { id: "voice-2", title: "Михаил", description: "Спокойный русский голос для тестового диалога.", coverImage: "", languages: ["ru"], taskCount: 800, samples: [] },
    { id: "voice-3", title: "A very long voice name designed to stress the layout", description: "", coverImage: "", languages: ["en"], taskCount: 400, samples: [] },
    { id: "voice-4", title: "Дополнительный голос", description: "", coverImage: "", languages: ["ru"], taskCount: 100, samples: [] }
  ];
  const wait = (ms) => new Promise(resolve => setTimeout(resolve, ms));
  const state = () => ({ preferences, models, defaultModel: "mock-model-a", hasApiKey: connected, keySaved: saved, startupError: "" });
  function wavBase64() {
    const sampleRate = 8000;
    const samples = sampleRate;
    const buffer = new ArrayBuffer(44 + samples * 2);
    const view = new DataView(buffer);
    const write = (offset, text) => [...text].forEach((char, i) => view.setUint8(offset + i, char.charCodeAt(0)));
    write(0, "RIFF"); view.setUint32(4, 36 + samples * 2, true); write(8, "WAVE"); write(12, "fmt ");
    view.setUint32(16, 16, true); view.setUint16(20, 1, true); view.setUint16(22, 1, true);
    view.setUint32(24, sampleRate, true); view.setUint32(28, sampleRate * 2, true);
    view.setUint16(32, 2, true); view.setUint16(34, 16, true); write(36, "data"); view.setUint32(40, samples * 2, true);
    for (let i = 0; i < samples; i++) view.setInt16(44 + i * 2, Math.sin(i / 10) * 5000, true);
    const bytes = new Uint8Array(buffer);
    let binary = "";
    for (const byte of bytes) binary += String.fromCharCode(byte);
    return btoa(binary);
  }
  window.go = { main: { App: {
    GetState: async () => state(),
    SavePreferences: async (next) => { Object.assign(preferences, next); },
    RefreshModels: async () => { await wait(250); return models; },
    Connect: async (key, remember) => {
      await wait(300);
      if (key === "bad") throw new Error("Fish Audio (401): invalid test key");
      connected = true; saved = remember; return state();
    },
    ForgetAPIKey: async () => { connected = false; saved = false; },
    SearchVoices: async (query, page) => {
      await wait(250);
      const filtered = voices.filter(v => v.title.toLowerCase().includes(query.toLowerCase()));
      const start = (page - 1) * 2;
      return { items: filtered.slice(start, start + 2), total: filtered.length, hasMore: start + 2 < filtered.length };
    },
    Generate: (request) => new Promise((resolve, reject) => {
      const delay = request.text.includes("медленно") ? 5000 : 500;
      const timer = setTimeout(() => {
        generationCancel = null;
        if (request.text.includes("ошибка")) { reject(new Error("Fish Audio (503): mock outage")); return; }
        const audio = wavBase64();
        resolve({
          audioBase64: audio,
          mime: "audio/wav",
          extension: request.format,
          duration: request.wordTiming ? 1 : null,
          timings: request.wordTiming ? [
            { text: "Привет", start: 0, end: 0.4 },
            { text: "мир", start: 0.45, end: 0.8 },
            { text: "Fish", start: 0.82, end: 1 }
          ] : []
        });
      }, delay);
      generationCancel = () => { clearTimeout(timer); reject(new Error("context canceled")); };
    }),
    CancelGeneration: async () => { if (generationCancel) generationCancel(); },
    SaveAudio: async () => "D:\\mock\\fish-audio.wav",
    SaveTimings: async () => "D:\\mock\\timings.json"
  } } };
})();
`

func main() {
	addr := flag.String("addr", "127.0.0.1:8765", "loopback listen address")
	frontend := flag.String("frontend", "frontend", "frontend directory")
	flag.Parse()

	root, err := filepath.Abs(*frontend)
	if err != nil {
		log.Fatal(err)
	}
	files := http.FileServer(http.Dir(root))
	mux := http.NewServeMux()
	mux.HandleFunc("/__mock.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		_, _ = w.Write([]byte(mockBackend))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			files.ServeHTTP(w, r)
			return
		}
		content, err := os.ReadFile(filepath.Join(root, "index.html"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		page := strings.Replace(string(content), `<script src="/app.js" defer></script>`, `<script src="/__mock.js"></script><script src="/app.js" defer></script>`, 1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(page))
	})
	fmt.Printf("UI preview: http://%s\n", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
