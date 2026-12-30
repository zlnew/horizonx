package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

type Message struct {
	ID        int       `json:"id"`
	Author    string    `json:"author"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

type Store struct {
	mu       sync.Mutex
	messages []Message
	nextID   int
	clients  map[chan Message]bool
}

var store = &Store{
	messages: make([]Message, 0),
	clients:  make(map[chan Message]bool),
	nextID:   1,
}

func (s *Store) Add(author, content string) Message {
	s.mu.Lock()
	defer s.mu.Unlock()

	msg := Message{
		ID:        s.nextID,
		Author:    author,
		Content:   content,
		Timestamp: time.Now().UTC(),
	}
	s.nextID++
	s.messages = append(s.messages, msg)
	if len(s.messages) > 50 {
		s.messages = s.messages[len(s.messages)-50:]
	}

	for ch := range s.clients {
		select {
		case ch <- msg:
		default:
		}
	}

	return msg
}

func (s *Store) All() []Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	copied := make([]Message, len(s.messages))
	copy(copied, s.messages)
	return copied
}

func (s *Store) Subscribe() chan Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch := make(chan Message, 10)
	s.clients[ch] = true
	return ch
}

func (s *Store) Unsubscribe(ch chan Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.clients, ch)
	close(ch)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8001"
	}

	theme := os.Getenv("APP_THEME")
	if theme == "" {
		theme = "emerald"
	}

	version := os.Getenv("APP_VERSION")
	if version == "" {
		version = "v1.0.0"
	}

	welcome := os.Getenv("WELCOME_TEXT")
	if welcome == "" {
		welcome = "Welcome to HorizonX Live Guestbook! Leave a message below."
	}

	// Pre-seed a few friendly messages
	store.Add("HorizonX Bot", "Application booted successfully. Zero-downtime deployment active.")
	store.Add("Maul", "Feel free to test real-time updates and env-var redeployment.")

	http.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":         "UP",
			"app":            "hxdemo-guestbook",
			"version":        version,
			"theme":          theme,
			"messages_count": len(store.All()),
			"timestamp":      time.Now().UTC(),
		})
	})

	http.HandleFunc("GET /api/messages", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(store.All())
	})

	http.HandleFunc("POST /api/messages", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Author  string `json:"author"`
			Content string `json:"content"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if req.Author == "" {
			req.Author = "Anonymous Visitor"
		}
		if req.Content == "" {
			http.Error(w, "content is required", http.StatusBadRequest)
			return
		}

		msg := store.Add(req.Author, req.Content)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(msg)
	})

	// Server-Sent Events (SSE) for zero-dependency real-time streaming
	http.HandleFunc("GET /api/stream", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}

		ch := store.Subscribe()
		defer store.Unsubscribe(ch)

		// Send initial keepalive
		fmt.Fprintf(w, "event: ping\ndata: connected\n\n")
		flusher.Flush()

		notify := r.Context().Done()
		for {
			select {
			case <-notify:
				return
			case msg := <-ch:
				data, _ := json.Marshal(msg)
				fmt.Fprintf(w, "event: message\ndata: %s\n\n", data)
				flusher.Flush()
			}
		}
	})

	// Embedded UI
	http.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		renderIndexHTML(w, theme, version, welcome)
	})

	log.Printf("demo-guestbook (%s, theme: %s) listening on :%s\n", version, theme, port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}

func renderIndexHTML(w http.ResponseWriter, theme, version, welcome string) {
	primaryColor := "#10b981" // emerald
	primaryClass := "emerald"
	bgDark := "#064e3b"

	if theme == "cyberpunk" {
		primaryColor = "#ec4899" // pink/neon
		primaryClass = "pink"
		bgDark = "#831843"
	} else if theme == "nord" {
		primaryColor = "#38bdf8" // sky/arctic
		primaryClass = "sky"
		bgDark = "#0369a1"
	}

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="en" class="dark">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>HorizonX Demo · Live Guestbook</title>
  <script src="https://cdn.tailwindcss.com"></script>
  <script>
    tailwind.config = {
      darkMode: 'class',
      theme: {
        extend: {
          colors: {
            brand: '%s',
            brandDark: '%s'
          }
        }
      }
    }
  </script>
  <style>
    @keyframes pulse-slow { 0%%, 100%% { opacity: 1; } 50%% { opacity: 0.5; } }
    .pulse-live { animation: pulse-slow 2s infinite; }
  </style>
</head>
<body class="bg-slate-950 text-slate-100 min-h-screen flex flex-col font-sans antialiased">
  <header class="border-b border-slate-800 bg-slate-900/60 backdrop-blur sticky top-0 z-20 px-6 py-4 flex items-center justify-between">
    <div class="flex items-center gap-3">
      <div class="h-8 w-8 rounded-lg bg-brand flex items-center justify-center font-black text-slate-950 text-sm">HX</div>
      <div>
        <h1 class="font-bold text-base leading-none">Live Guestbook</h1>
        <p class="text-xs text-slate-400 mt-0.5 font-mono">Managed by HorizonX Agent</p>
      </div>
    </div>
    <div class="flex items-center gap-3">
      <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-semibold bg-brand/10 text-brand border border-brand/20">
        <span class="w-2 h-2 rounded-full bg-brand pulse-live"></span>
        <span>%s</span>
      </span>
      <span class="text-xs px-2 py-0.5 rounded bg-slate-800 text-slate-300 font-mono">theme: %s</span>
    </div>
  </header>

  <main class="flex-1 max-w-3xl w-full mx-auto p-4 sm:p-6 flex flex-col gap-6">
    <div class="p-4 rounded-xl bg-slate-900/80 border border-slate-800">
      <p class="text-sm text-slate-300">%s</p>
      <div class="mt-2 text-xs text-slate-500 flex items-center gap-2">
        <span>⚡ Real-time SSE streaming</span>
        <span>•</span>
        <span>Try updating <code class="bg-slate-800 px-1 py-0.5 rounded text-brand">APP_THEME</code> in HorizonX</span>
      </div>
    </div>

    <form id="msgForm" class="flex gap-2">
      <input id="authorInput" type="text" placeholder="Your Name" class="w-1/3 bg-slate-900 border border-slate-800 rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-brand">
      <input id="contentInput" type="text" placeholder="Type a message or emoji..." required class="flex-1 bg-slate-900 border border-slate-800 rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-brand">
      <button type="submit" class="bg-brand text-slate-950 font-bold px-4 py-2 rounded-lg text-sm hover:opacity-90 transition">Send</button>
    </form>

    <div class="flex-1 flex flex-col gap-3" id="messagesList">
      <div class="text-center text-xs text-slate-500 py-6">Connecting to real-time stream...</div>
    </div>
  </main>

  <footer class="border-t border-slate-800 py-3 text-center text-xs text-slate-500">
    HorizonX Showcase Application 1 · Zero-Downtime Deployment
  </footer>

  <script>
    const list = document.getElementById('messagesList');
    const form = document.getElementById('msgForm');
    const authorInput = document.getElementById('authorInput');
    const contentInput = document.getElementById('contentInput');

    function renderMessage(msg, prepend = false) {
      const el = document.createElement('div');
      el.className = 'p-3 rounded-lg bg-slate-900/50 border border-slate-800/80 flex flex-col gap-1 transition-all';
      el.innerHTML = ` + "`" + `
        <div class="flex items-center justify-between text-xs text-slate-400">
          <span class="font-semibold text-slate-200">${escapeHtml(msg.author)}</span>
          <span class="text-[10px] font-mono opacity-60">${new Date(msg.timestamp).toLocaleTimeString()}</span>
        </div>
        <p class="text-sm text-slate-300 break-words">${escapeHtml(msg.content)}</p>
      ` + "`" + `;
      if (prepend && list.firstChild) {
        list.insertBefore(el, list.firstChild);
      } else {
        list.appendChild(el);
      }
    }

    function escapeHtml(str) {
      return String(str).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
    }

    async function loadMessages() {
      try {
        const res = await fetch('/api/messages');
        const msgs = await res.json();
        list.innerHTML = '';
        if (msgs && msgs.length) {
          msgs.reverse().forEach(m => renderMessage(m));
        } else {
          list.innerHTML = '<div class="text-center text-xs text-slate-500 py-6">No messages yet. Be the first!</div>';
        }
      } catch (err) {
        list.innerHTML = '<div class="text-center text-xs text-red-400 py-6">Failed to load messages</div>';
      }
    }

    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      const author = authorInput.value.trim() || 'Anonymous';
      const content = contentInput.value.trim();
      if (!content) return;
      contentInput.value = '';
      try {
        await fetch('/api/messages', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ author, content })
        });
      } catch (err) {
        alert('Failed to send message: ' + err.message);
      }
    });

    function setupStream() {
      const es = new EventSource('/api/stream');
      es.addEventListener('message', (e) => {
        try {
          const msg = JSON.parse(e.data);
          renderMessage(msg, true);
        } catch (_) {}
      });
      es.onerror = () => {
        setTimeout(setupStream, 3000);
      };
    }

    loadMessages();
    setupStream();
  </script>
</body>
</html>`, primaryColor, bgDark, version, primaryClass, welcome)

	w.Write([]byte(html))
}
