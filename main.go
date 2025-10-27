package main

import (
	"html/template"
	"log"
	"net/http"
	"sync"
	"time"
)

type Counter struct {
	Count       int
	LastUpdated time.Time
}

type safeCounter struct {
	mu          sync.RWMutex
	count       int
	lastUpdated time.Time
}

func (c *safeCounter) Inc() {
	c.mu.Lock()
	c.count++
	c.lastUpdated = time.Now()
	c.mu.Unlock()
}
func (c *safeCounter) Value() Counter {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return Counter{Count: c.count, LastUpdated: c.lastUpdated}
}

var tmpl = template.Must(template.New("").Parse(`
{{define "page"}}
<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>HTMX POST → GET (event)</title>
  <script src="https://unpkg.com/htmx.org@1.9.12"></script>
</head>
<body style="max-width:640px;margin:2rem auto;font-family:sans-serif;">
  <h1>POST → Trigger → GET</h1>
  <button hx-post="/api/do-something" hx-swap="none">Increment</button>
  {{template "data" .}}
</body>
</html>
{{end}}

{{define "data"}}
<div id="data-div"
     hx-get="/api/get-latest"
     hx-trigger="update-count from:body"
     hx-swap="outerHTML"
     style="margin-top:1rem;padding:1rem;border:1px solid #ccc;">
  <p><strong>Count:</strong> {{.Count}}</p>
  <p><strong>Last updated:</strong> {{.LastUpdated.Format "Mon, 02 Jan 2006 15:04:05 MST"}}</p>
</div>
{{end}}
`))

func requireMethod(method string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h(w, r)
	}
}

func renderHTML(w http.ResponseWriter, name string, data any, noStore bool) {
	if noStore {
		w.Header().Set("Cache-Control", "no-store")
	}
	if err := tmpl.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		log.Println("render error:", name, err)
	}
}

func triggerHX(w http.ResponseWriter, event string) {
	w.Header().Set("HX-Trigger", event)
	w.WriteHeader(http.StatusNoContent) // 204, no body
}

func main() {
	c := &safeCounter{lastUpdated: time.Now()}
	mux := http.NewServeMux()

	mux.HandleFunc("/", requireMethod(http.MethodGet, func(w http.ResponseWriter, r *http.Request) {
		renderHTML(w, "page", c.Value(), false)
	}))

	mux.HandleFunc("/api/do-something", requireMethod(http.MethodPost, func(w http.ResponseWriter, r *http.Request) {
		c.Inc()
		triggerHX(w, "update-count")
	}))

	mux.HandleFunc("/api/get-latest", requireMethod(http.MethodGet, func(w http.ResponseWriter, r *http.Request) {
		renderHTML(w, "data", c.Value(), true) // no-store for fragment
	}))

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
