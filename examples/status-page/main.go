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

type ServiceCheck struct {
	Name        string    `json:"name"`
	TargetURL   string    `json:"target_url"`
	IsUp        bool      `json:"is_up"`
	LatencyMs   int64     `json:"latency_ms"`
	LastChecked time.Time `json:"last_checked"`
	History     []bool    `json:"history"` // true = up, false = down (last 20 samples)
	ErrorMsg    string    `json:"error_msg,omitempty"`
}

type StatusDashboard struct {
	mu       sync.RWMutex
	services map[string]*ServiceCheck
}

var dashboard = &StatusDashboard{
	services: make(map[string]*ServiceCheck),
}

func (d *StatusDashboard) Register(name, targetURL string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.services[name] = &ServiceCheck{
		Name:      name,
		TargetURL: targetURL,
		IsUp:      true,
		History:   make([]bool, 0),
	}
}

func (d *StatusDashboard) ProbeAll() {
	client := &http.Client{Timeout: 1500 * time.Millisecond}

	d.mu.RLock()
	names := make([]string, 0, len(d.services))
	for n := range d.services {
		names = append(names, n)
	}
	d.mu.RUnlock()

	for _, name := range names {
		d.mu.RLock()
		srv := d.services[name]
		url := srv.TargetURL
		d.mu.RUnlock()

		start := time.Now()
		resp, err := client.Get(url)
		latency := time.Since(start).Milliseconds()

		isUp := false
		errMsg := ""
		if err != nil {
			errMsg = "Connection failed / Unreachable"
		} else {
			_ = resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 400 {
				isUp = true
			} else {
				errMsg = fmt.Sprintf("HTTP %d error", resp.StatusCode)
			}
		}

		d.mu.Lock()
		srv.IsUp = isUp
		srv.LatencyMs = latency
		srv.LastChecked = time.Now().UTC()
		srv.ErrorMsg = errMsg
		srv.History = append(srv.History, isUp)
		if len(srv.History) > 30 {
			srv.History = srv.History[len(srv.History)-30:]
		}
		d.mu.Unlock()
	}
}

func (d *StatusDashboard) Snapshot() (overall string, services []*ServiceCheck) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	total := len(d.services)
	upCount := 0
	for _, s := range d.services {
		services = append(services, s)
		if s.IsUp {
			upCount++
		}
	}

	if total == 0 || upCount == total {
		overall = "OPERATIONAL"
	} else if upCount == 0 {
		overall = "MAJOR_OUTAGE"
	} else {
		overall = "PARTIAL_OUTAGE"
	}

	return overall, services
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8002"
	}

	guestbookURL := os.Getenv("GUESTBOOK_URL")
	if guestbookURL == "" {
		guestbookURL = "http://hxdemo-guestbook:8001/health"
	}

	workerURL := os.Getenv("WORKER_URL")
	if workerURL == "" {
		workerURL = "http://hxdemo-event-worker:8003/health"
	}

	dashboard.Register("Guestbook Service (:8001)", guestbookURL)
	dashboard.Register("Event Worker (:8003)", workerURL)

	// Background prober loop every 2.5 seconds
	go func() {
		for {
			dashboard.ProbeAll()
			time.Sleep(2500 * time.Millisecond)
		}
	}()

	http.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status": "UP",
			"app":    "hxdemo-status-page",
		})
	})

	http.HandleFunc("GET /api/status", func(w http.ResponseWriter, r *http.Request) {
		overall, services := dashboard.Snapshot()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"overall_status": overall,
			"timestamp":      time.Now().UTC(),
			"services":       services,
		})
	})

	http.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		renderStatusHTML(w)
	})

	log.Printf("demo-status-page listening on :%s (probing guestbook: %s, worker: %s)\n", port, guestbookURL, workerURL)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}

func renderStatusHTML(w http.ResponseWriter) {
	html := `<!DOCTYPE html>
<html lang="en" class="dark">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>HorizonX Demo · System Status</title>
  <script src="https://cdn.tailwindcss.com"></script>
  <script>
    tailwind.config = { darkMode: 'class' }
  </script>
</head>
<body class="bg-slate-950 text-slate-100 min-h-screen flex flex-col font-sans antialiased">
  <header class="border-b border-slate-800 bg-slate-900/60 backdrop-blur sticky top-0 z-20 px-6 py-4 flex items-center justify-between">
    <div class="flex items-center gap-3">
      <div class="h-8 w-8 rounded-lg bg-emerald-500 flex items-center justify-center font-black text-slate-950 text-sm">HX</div>
      <div>
        <h1 class="font-bold text-base leading-none">System Status</h1>
        <p class="text-xs text-slate-400 mt-0.5 font-mono">Live Ecosystem Health Monitor</p>
      </div>
    </div>
    <div class="flex items-center gap-2 text-xs text-slate-400 font-mono">
      <span class="w-2 h-2 rounded-full bg-emerald-500 animate-pulse"></span>
      <span>Probing live every 2.5s</span>
    </div>
  </header>

  <main class="flex-1 max-w-3xl w-full mx-auto p-4 sm:p-6 flex flex-col gap-6">
    <!-- Overall Status Banner -->
    <div id="overallBanner" class="p-5 rounded-xl border flex items-center gap-4 transition-colors duration-500 bg-emerald-950/40 border-emerald-500/30 text-emerald-300">
      <div id="overallIcon" class="w-10 h-10 rounded-full flex items-center justify-center bg-emerald-500/20 text-emerald-400 font-bold text-lg">✓</div>
      <div>
        <h2 id="overallTitle" class="text-lg font-bold">All Systems Operational</h2>
        <p id="overallSubtitle" class="text-xs opacity-80 mt-0.5">All monitored microservices are healthy and answering probes.</p>
      </div>
    </div>

    <div class="p-3.5 rounded-lg bg-slate-900/50 border border-slate-800 text-xs text-slate-400 flex items-center justify-between">
      <span>💡 <b>Interactive Demo Hint:</b> In HorizonX Dashboard, click <b>Stop</b> on Guestbook, and watch this page instantly detect the outage!</span>
    </div>

    <!-- Services Grid -->
    <div id="servicesContainer" class="flex flex-col gap-4">
      <div class="text-center text-xs text-slate-500 py-8">Checking system health...</div>
    </div>
  </main>

  <footer class="border-t border-slate-800 py-3 text-center text-xs text-slate-500">
    HorizonX Showcase Application 2 · Real-Time Health & Incident Detection
  </footer>

  <script>
    const container = document.getElementById('servicesContainer');
    const banner = document.getElementById('overallBanner');
    const bannerTitle = document.getElementById('overallTitle');
    const bannerSubtitle = document.getElementById('overallSubtitle');
    const bannerIcon = document.getElementById('overallIcon');

    async function pollStatus() {
      try {
        const res = await fetch('/api/status');
        const data = await res.json();
        render(data);
      } catch (err) {
        console.error('Failed to poll status', err);
      }
    }

    function render(data) {
      if (data.overall_status === 'OPERATIONAL') {
        banner.className = 'p-5 rounded-xl border flex items-center gap-4 transition-colors duration-500 bg-emerald-950/40 border-emerald-500/30 text-emerald-300';
        bannerIcon.className = 'w-10 h-10 rounded-full flex items-center justify-center bg-emerald-500/20 text-emerald-400 font-bold text-lg';
        bannerIcon.innerText = '✓';
        bannerTitle.innerText = 'All Systems Operational';
        bannerSubtitle.innerText = 'All monitored microservices are healthy and answering probes.';
      } else if (data.overall_status === 'PARTIAL_OUTAGE') {
        banner.className = 'p-5 rounded-xl border flex items-center gap-4 transition-colors duration-500 bg-amber-950/40 border-amber-500/30 text-amber-300';
        bannerIcon.className = 'w-10 h-10 rounded-full flex items-center justify-center bg-amber-500/20 text-amber-400 font-bold text-lg';
        bannerIcon.innerText = '!';
        bannerTitle.innerText = 'Partial System Outage Detected';
        bannerSubtitle.innerText = 'One or more services are failing health probes.';
      } else {
        banner.className = 'p-5 rounded-xl border flex items-center gap-4 transition-colors duration-500 bg-rose-950/40 border-rose-500/30 text-rose-300';
        bannerIcon.className = 'w-10 h-10 rounded-full flex items-center justify-center bg-rose-500/20 text-rose-400 font-bold text-lg';
        bannerIcon.innerText = '✕';
        bannerTitle.innerText = 'Major Outage Detected';
        bannerSubtitle.innerText = 'All monitored services are currently unreachable!';
      }

      container.innerHTML = '';
      data.services.forEach(s => {
        const card = document.createElement('div');
        card.className = 'p-4 rounded-xl bg-slate-900/60 border border-slate-800 flex flex-col gap-3 transition-all';
        
        const badgeClass = s.is_up 
          ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20' 
          : 'bg-rose-500/10 text-rose-400 border-rose-500/20 animate-pulse';
        const badgeText = s.is_up ? 'Operational' : (s.error_msg || 'Down');

        let bars = '';
        if (s.history && s.history.length) {
          bars = s.history.map(up => 
            ` + "`" + `<span class="w-1.5 h-6 rounded-xs ${up ? 'bg-emerald-500' : 'bg-rose-500'} inline-block" title="${up ? 'Up' : 'Failed'}"></span>` + "`" + `
          ).join('');
        }

        card.innerHTML = ` + "`" + `
          <div class="flex items-center justify-between">
            <div>
              <h3 class="font-bold text-sm text-slate-100">${s.name}</h3>
              <p class="text-xs text-slate-500 font-mono mt-0.5">${s.target_url}</p>
            </div>
            <div class="flex items-center gap-3">
              <span class="text-xs font-mono ${s.is_up ? 'text-slate-400' : 'text-rose-400'}">${s.is_up ? s.latency_ms + 'ms' : '0ms'}</span>
              <span class="px-2.5 py-0.5 rounded-full text-xs font-semibold border ${badgeClass}">
                ${badgeText}
              </span>
            </div>
          </div>
          <div class="flex items-center justify-between pt-1 border-t border-slate-800/60">
            <span class="text-[11px] text-slate-500 font-mono">Recent Probes</span>
            <div class="flex items-center gap-1">${bars}</div>
          </div>
        ` + "`" + `;
        container.appendChild(card);
      });
    }

    setInterval(pollStatus, 2500);
    pollStatus();
  </script>
</body>
</html>`
	w.Write([]byte(html))
}
