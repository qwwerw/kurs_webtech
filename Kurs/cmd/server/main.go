package main

import (
	"bufio"
	"encoding/json"
	"html"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Message struct {
	ID        int64     `json:"id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

type Server struct {
	dataFile string
}

func main() {
	_ = os.MkdirAll("data", 0o755)
	_ = os.MkdirAll("logs", 0o755)

	logFilePath := filepath.Join("logs", "app.log")
	logFile, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		log.Fatalf("open log file: %v", err)
	}
	defer logFile.Close()
	log.SetOutput(io.MultiWriter(os.Stdout, logFile))
	log.SetFlags(0)

	dataFile := filepath.Join("data", "messages.jsonl")

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)

		if r.URL.Path == "/health" {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"ok"}` + "\n"))
			return
		}

		if r.URL.Path == "/messages" {
			if r.Method == http.MethodGet {
				items, _ := readMessages(dataFile, 1000)
				writeJSON(w, http.StatusOK, items)
				return
			}

			if r.Method != http.MethodPost {
				w.Header().Set("Allow", "GET, POST")
				http.Error(w, "use GET or POST", http.StatusMethodNotAllowed)
				return
			}

			text := strings.TrimSpace(readText(r))
			if text == "" {
				http.Error(w, "text is required", http.StatusBadRequest)
				return
			}
			if len(text) > 10_000 {
				http.Error(w, "text too long", http.StatusBadRequest)
				return
			}

			msg := Message{
				ID:        time.Now().UnixNano(),
				Text:      text,
				CreatedAt: time.Now().UTC(),
			}

			if err := appendJSONLine(dataFile, msg); err != nil {
				http.Error(w, "failed to save message", http.StatusInternalServerError)
				return
			}

			if strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}

			writeJSON(w, http.StatusCreated, msg)
			return
		}

		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		if r.Method != http.MethodGet {
			http.Error(w, "GET only", http.StatusMethodNotAllowed)
			return
		}

		items, _ := readMessages(dataFile, 1000)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(renderHome(items)))
	})

	addr := envOrDefault("ADDR", ":8080")
	log.Printf("server starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func readText(r *http.Request) string {
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "application/json") {
		var body struct {
			Text string `json:"text"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		return body.Text
	}

	_ = r.ParseForm()
	return r.FormValue("text")
}

func envOrDefault(key, def string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	return v
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func appendJSONLine(path string, v any) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		return err
	}
	return nil
}

func readMessages(path string, limit int) ([]Message, error) {
	if limit <= 0 {
		limit = 1000
	}

	f, err := os.Open(path)
	if err != nil {
		return []Message{}, nil
	}
	defer f.Close()

	out := make([]Message, 0, 32)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
	for sc.Scan() {
		var item Message
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		_ = json.Unmarshal([]byte(line), &item)
		out = append(out, item)
		if len(out) >= limit {
			break
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func renderHome(items []Message) string {
	var b strings.Builder
	b.WriteString("<!doctype html><html><head><meta charset=utf-8><title>Kurs</title></head><body>")
	b.WriteString("<h3>Messages</h3>")
	b.WriteString(`<form method="post" action="/messages"><textarea name="text" rows="4" cols="60"></textarea><br><button type="submit">Send</button></form>`)
	b.WriteString(`<p><a href="/">Refresh</a> | <a href="/messages">API</a></p><hr>`)
	if len(items) == 0 {
		b.WriteString("<p>No messages yet</p>")
	} else {
		b.WriteString("<ul>")
		for _, m := range items {
			b.WriteString("<li><b>")
			b.WriteString(strconv.FormatInt(m.ID, 10))
			b.WriteString("</b> ")
			b.WriteString(html.EscapeString(m.CreatedAt.Format(time.RFC3339)))
			b.WriteString("<pre style='white-space:pre-wrap'>")
			b.WriteString(html.EscapeString(m.Text))
			b.WriteString("</pre></li>")
		}
		b.WriteString("</ul>")
	}
	b.WriteString("</body></html>")
	return b.String()
}
