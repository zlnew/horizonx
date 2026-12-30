package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

var eventCount int64

func runBackgroundLogging() {
	actions := []string{
		"event.dispatched",
		"telemetry.sync",
		"session.validated",
		"cache.invalidation",
		"audit.flush",
		"webhook.delivered",
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		count := atomic.AddInt64(&eventCount, 1)
		action := actions[rand.Intn(len(actions))]
		latency := rand.Intn(45) + 3

		log.Printf("[INFO] [worker-pool] action=%s event_id=%d latency=%dms status=SUCCESS\n", action, count, latency)
		if count%5 == 0 {
			log.Printf("[DEBUG] [telemetry] memory_heap_alloc_kb=%d goroutines=%d\n", rand.Intn(4000)+2000, rand.Intn(15)+5)
		}
	}
}

func triggerErrorBurst() {
	atomic.AddInt64(&eventCount, 1)
	log.Printf("[WARN] [circuit-breaker] High latency detected on downstream cache cluster. Status=HALF_OPEN\n")
	time.Sleep(100 * time.Millisecond)
	log.Printf("[ERROR] [database-pool] Connection timeout (1500ms) contacting replica node-02. Retrying with backoff...\n")
	time.Sleep(100 * time.Millisecond)
	log.Printf("[ERROR] [job-executor] Task 89234 failed: dead letter queue dispatched. err=database connection reset by peer\n")
	time.Sleep(100 * time.Millisecond)
	log.Printf("[FATAL] [payment-webhook] Signature verification mismatch for incoming webhook: invalid HMAC secret\n")
	time.Sleep(100 * time.Millisecond)
	log.Printf("[INFO] [circuit-breaker] Self-healing initiated: recycled 4 idle worker pools.\n")
}

func triggerCPULoad(duration time.Duration) {
	done := time.Now().Add(duration)
	// Spin a single worker thread up to 50-70% CPU duty cycle
	log.Printf("[WARN] [load-generator] Simulating CPU load burst for %v...\n", duration)
	go func() {
		for time.Now().Before(done) {
			for i := 0; i < 1000000; i++ {
				_ = i * i
			}
			time.Sleep(5 * time.Millisecond)
		}
		log.Printf("[INFO] [load-generator] CPU load burst completed. System returned to baseline.\n")
	}()
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8003"
	}

	go runBackgroundLogging()

	http.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":           "UP",
			"app":              "hxdemo-event-worker",
			"events_processed": atomic.LoadInt64(&eventCount),
			"timestamp":        time.Now().UTC(),
		})
	})

	http.HandleFunc("POST /api/trigger-error", func(w http.ResponseWriter, r *http.Request) {
		go triggerErrorBurst()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"message": "Error burst triggered! Check HorizonX Live Log Tail to view the errors in real time.",
		})
	})

	http.HandleFunc("POST /api/trigger-load", func(w http.ResponseWriter, r *http.Request) {
		triggerCPULoad(10 * time.Second)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"message": "CPU load burst started (10s)! Check HorizonX Servers tab to view the live CPU spike.",
		})
	})

	http.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		renderWorkerHTML(w)
	})

	log.Printf("demo-event-worker listening on :%s (emitting structured telemetry logs)\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}

func renderWorkerHTML(w http.ResponseWriter) {
	html := `<!DOCTYPE html>
<html lang="en" class="dark">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>HorizonX Demo · Background Event Worker</title>
  <script src="https://cdn.tailwindcss.com"></script>
  <script>
    tailwind.config = { darkMode: 'class' }
  </script>
</head>
<body class="bg-slate-950 text-slate-100 min-h-screen flex flex-col font-sans antialiased">
  <header class="border-b border-slate-800 bg-slate-900/60 backdrop-blur sticky top-0 z-20 px-6 py-4 flex items-center justify-between">
    <div class="flex items-center gap-3">
      <div class="h-8 w-8 rounded-lg bg-indigo-500 flex items-center justify-center font-black text-slate-950 text-sm">HX</div>
      <div>
        <h1 class="font-bold text-base leading-none">Background Event Worker</h1>
        <p class="text-xs text-slate-400 mt-0.5 font-mono">Continuous Telemetry & Logging Engine</p>
      </div>
    </div>
    <div class="flex items-center gap-2 text-xs text-slate-400 font-mono">
      <span class="w-2 h-2 rounded-full bg-indigo-500 animate-pulse"></span>
      <span id="eventsProcessed">Processing events...</span>
    </div>
  </header>

  <main class="flex-1 max-w-2xl w-full mx-auto p-4 sm:p-6 flex flex-col gap-6 justify-center">
    <div class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col gap-6">
      <div>
        <h2 class="text-xl font-bold text-slate-100">Live Telemetry & Diagnostics</h2>
        <p class="text-xs text-slate-400 mt-1">
          This background service generates continuous structured JSON/text logs. Use the triggers below to observe how HorizonX handles log tailing and telemetry spikes.
        </p>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <!-- Trigger 1: Error Burst -->
        <div class="p-4 rounded-xl bg-slate-950/60 border border-rose-500/20 flex flex-col justify-between gap-4">
          <div>
            <h3 class="font-bold text-sm text-rose-400 flex items-center gap-1.5">
              <span>⚠️</span> Trigger Error Burst
            </h3>
            <p class="text-xs text-slate-400 mt-1">
              Emits a sudden burst of <code class="text-rose-300 font-mono">[ERROR]</code> and <code class="text-rose-300 font-mono">[FATAL]</code> logs to stdout.
            </p>
          </div>
          <button id="btnError" class="w-full bg-rose-500/10 hover:bg-rose-500/20 text-rose-400 border border-rose-500/30 font-semibold text-xs py-2 px-3 rounded-lg transition-colors">
            Emit Error Burst
          </button>
        </div>

        <!-- Trigger 2: CPU Load -->
        <div class="p-4 rounded-xl bg-slate-950/60 border border-amber-500/20 flex flex-col justify-between gap-4">
          <div>
            <h3 class="font-bold text-sm text-amber-400 flex items-center gap-1.5">
              <span>⚡</span> Simulate CPU Spike
            </h3>
            <p class="text-xs text-slate-400 mt-1">
              Generates a 10s CPU load task to watch the real-time server graph spike in HorizonX.
            </p>
          </div>
          <button id="btnLoad" class="w-full bg-amber-500/10 hover:bg-amber-500/20 text-amber-400 border border-amber-500/30 font-semibold text-xs py-2 px-3 rounded-lg transition-colors">
            Spike CPU (10s)
          </button>
        </div>
      </div>

      <div id="toast" class="hidden p-3 rounded-lg bg-indigo-950/60 border border-indigo-500/30 text-indigo-200 text-xs text-center font-medium"></div>

      <div class="p-4 rounded-xl bg-slate-950 border border-slate-800/80">
        <h4 class="text-xs font-mono font-bold text-slate-400 uppercase tracking-wider mb-2">How to test in HorizonX</h4>
        <ol class="text-xs text-slate-400 space-y-1.5 list-decimal list-inside">
          <li>Open <b>HorizonX Dashboard</b> ➔ <b>Applications</b> ➔ <b>demo-event-worker</b>.</li>
          <li>Click <b>Logs</b> tab and start <b>Live Tail</b>.</li>
          <li>Click <b>Emit Error Burst</b> here and watch the error entries stream into HorizonX immediately!</li>
        </ol>
      </div>
    </div>
  </main>

  <footer class="border-t border-slate-800 py-3 text-center text-xs text-slate-500">
    HorizonX Showcase Application 3 · Live Log Streaming & Resource Monitoring
  </footer>

  <script>
    const eventsEl = document.getElementById('eventsProcessed');
    const toast = document.getElementById('toast');
    const btnError = document.getElementById('btnError');
    const btnLoad = document.getElementById('btnLoad');

    function showToast(msg) {
      toast.innerText = msg;
      toast.classList.remove('hidden');
      setTimeout(() => toast.classList.add('hidden'), 5000);
    }

    async function pollHealth() {
      try {
        const res = await fetch('/health');
        const data = await res.json();
        eventsEl.innerText = 'Processed: ' + data.events_processed + ' events';
      } catch (_) {}
    }

    btnError.addEventListener('click', async () => {
      btnError.disabled = true;
      try {
        const res = await fetch('/api/trigger-error', { method: 'POST' });
        const data = await res.json();
        showToast(data.message);
      } finally {
        setTimeout(() => btnError.disabled = false, 2000);
      }
    });

    btnLoad.addEventListener('click', async () => {
      btnLoad.disabled = true;
      try {
        const res = await fetch('/api/trigger-load', { method: 'POST' });
        const data = await res.json();
        showToast(data.message);
      } finally {
        setTimeout(() => btnLoad.disabled = false, 10000);
      }
    });

    setInterval(pollHealth, 2000);
    pollHealth();
  </script>
</body>
</html>`
	w.Write([]byte(html))
}
