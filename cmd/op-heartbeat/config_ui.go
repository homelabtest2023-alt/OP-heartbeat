package main

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"time"

	"logapp/internal/config"
	"logapp/internal/signalx"
)

const defaultGUIAddr = "127.0.0.1:17891"

type uiPageData struct {
	ConfigPath      string
	SyslogTarget    string
	Protocol        string
	Format          string
	IntervalSeconds int
	MessageContent  string
	Saved           bool
	ErrorMessage    string
}

var configPageTpl = template.Must(template.New("config-page").Parse(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>OP Heartbeat Settings</title>
  <style>
    body { font-family: "Segoe UI", sans-serif; margin: 24px; background: #f5f7fb; color: #1f2937; }
    .card { max-width: 760px; margin: 0 auto; background: #fff; border: 1px solid #d7deea; border-radius: 12px; padding: 20px; box-shadow: 0 6px 24px rgba(17, 24, 39, 0.06); }
    h1 { margin-top: 0; font-size: 24px; }
    .meta { margin-bottom: 16px; color: #4b5563; font-size: 14px; }
    label { display: block; margin: 14px 0 8px; font-weight: 600; }
    input, textarea, select { width: 100%; box-sizing: border-box; border: 1px solid #c9d2e3; border-radius: 8px; padding: 10px 12px; font-size: 15px; background: #fff; }
    textarea { min-height: 140px; resize: vertical; }
    .tips { margin-top: 8px; color: #6b7280; font-size: 13px; }
    .ok { margin: 10px 0; background: #e7f8ee; border: 1px solid #8ad1a5; color: #0f5d2d; padding: 10px 12px; border-radius: 8px; }
    .err { margin: 10px 0; background: #fdecec; border: 1px solid #f2a6a6; color: #7a1c1c; padding: 10px 12px; border-radius: 8px; white-space: pre-wrap; }
    button { margin-top: 16px; background: #0f5cc0; color: #fff; border: 0; border-radius: 8px; padding: 10px 16px; font-size: 15px; cursor: pointer; }
    button:hover { background: #0d4fa4; }
  </style>
</head>
<body>
  <div class="card">
    <h1>OP Heartbeat Settings</h1>
    <div class="meta">Config file: {{.ConfigPath}}</div>
    {{if .Saved}}<div class="ok">Saved. Running agent will auto-reload by reload_seconds.</div>{{end}}
    {{if .ErrorMessage}}<div class="err">{{.ErrorMessage}}</div>{{end}}
    <form method="post" action="/save">
      <label for="syslog_target">Syslog Target (host:port)</label>
      <input id="syslog_target" name="syslog_target" type="text" required value="{{.SyslogTarget}}" />

      <label for="protocol">Protocol</label>
      <select id="protocol" name="protocol">
        <option value="udp" {{if eq .Protocol "udp"}}selected{{end}}>udp</option>
        <option value="tcp" {{if eq .Protocol "tcp"}}selected{{end}}>tcp</option>
      </select>

      <label for="format">Message Format</label>
      <select id="format" name="format">
        <option value="rfc5424" {{if eq .Format "rfc5424"}}selected{{end}}>rfc5424</option>
        <option value="rfc3164" {{if eq .Format "rfc3164"}}selected{{end}}>rfc3164</option>
      </select>

      <label for="interval_seconds">Send Interval (seconds)</label>
      <input id="interval_seconds" name="interval_seconds" type="number" min="1" required value="{{.IntervalSeconds}}" />

      <label for="message_content">Heartbeat Message</label>
      <textarea id="message_content" name="message_content" required>{{.MessageContent}}</textarea>
      <div class="tips">Supported variables: {hostname}, {ip}, {timestamp}, {unix}</div>

      <button type="submit">Save Settings</button>
    </form>
  </div>
</body>
</html>`))

func runConfigUI(listenAddr, configPath string, logger *log.Logger) error {
	listenAddr = strings.TrimSpace(listenAddr)
	if listenAddr == "" {
		listenAddr = defaultGUIAddr
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		data, err := loadUIData(configPath)
		if err != nil {
			data = uiPageData{ConfigPath: configPath, ErrorMessage: err.Error()}
		}
		data.Saved = r.URL.Query().Get("saved") == "1"
		renderUIPage(w, data, http.StatusOK)
	})

	mux.HandleFunc("/save", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if err := r.ParseForm(); err != nil {
			renderUIPage(w, uiPageData{ConfigPath: configPath, ErrorMessage: fmt.Sprintf("failed to parse form: %v", err)}, http.StatusBadRequest)
			return
		}

		formData, err := parseUIForm(configPath, r)
		if err != nil {
			formData.ErrorMessage = err.Error()
			renderUIPage(w, formData, http.StatusBadRequest)
			return
		}

		cfg, _, err := config.Load(configPath)
		if err != nil {
			formData.ErrorMessage = fmt.Sprintf("failed to load config: %v", err)
			renderUIPage(w, formData, http.StatusInternalServerError)
			return
		}

		cfg.SyslogTarget = formData.SyslogTarget
		cfg.Protocol = formData.Protocol
		cfg.Format = formData.Format
		cfg.Heartbeat.IntervalSeconds = formData.IntervalSeconds
		cfg.Heartbeat.MessageContent = formData.MessageContent
		if err := config.Save(configPath, cfg); err != nil {
			formData.ErrorMessage = fmt.Sprintf("failed to save config: %v", err)
			renderUIPage(w, formData, http.StatusBadRequest)
			return
		}

		http.Redirect(w, r, "/?saved=1", http.StatusSeeOther)
	})

	srv := &http.Server{
		Addr:              listenAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	uiURL := "http://" + listenAddr + "/"
	openBrowser(uiURL, logger)

	errCh := make(chan error, 1)
	go func() {
		err := srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	ctx, stop := signal.NotifyContext(context.Background(), signalx.TermSignals()...)
	defer stop()

	select {
	case err, ok := <-errCh:
		if !ok {
			return nil
		}
		return err
	case <-ctx.Done():
		logger.Printf("shutting down configuration UI")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

func parseUIForm(configPath string, r *http.Request) (uiPageData, error) {
	data := uiPageData{
		ConfigPath:     configPath,
		SyslogTarget:   strings.TrimSpace(r.FormValue("syslog_target")),
		Protocol:       strings.ToLower(strings.TrimSpace(r.FormValue("protocol"))),
		Format:         strings.ToLower(strings.TrimSpace(r.FormValue("format"))),
		MessageContent: strings.TrimSpace(r.FormValue("message_content")),
	}

	intervalRaw := strings.TrimSpace(r.FormValue("interval_seconds"))
	interval, err := strconv.Atoi(intervalRaw)
	if err != nil || interval < 1 {
		return data, errors.New("send interval must be an integer greater than 0")
	}
	data.IntervalSeconds = interval

	if data.SyslogTarget == "" {
		return data, errors.New("syslog target cannot be empty")
	}
	if data.Protocol != "udp" && data.Protocol != "tcp" {
		return data, errors.New("protocol must be udp or tcp")
	}
	if data.Format != "rfc3164" && data.Format != "rfc5424" {
		return data, errors.New("format must be rfc3164 or rfc5424")
	}
	if data.MessageContent == "" {
		return data, errors.New("heartbeat message cannot be empty")
	}

	return data, nil
}

func loadUIData(configPath string) (uiPageData, error) {
	cfg, _, err := config.Load(configPath)
	if err != nil {
		return uiPageData{}, err
	}

	return uiPageData{
		ConfigPath:      configPath,
		SyslogTarget:    cfg.SyslogTarget,
		Protocol:        cfg.Protocol,
		Format:          cfg.Format,
		IntervalSeconds: cfg.Heartbeat.IntervalSeconds,
		MessageContent:  cfg.Heartbeat.MessageContent,
	}, nil
}

func renderUIPage(w http.ResponseWriter, data uiPageData, status int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := configPageTpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func openBrowser(url string, logger *log.Logger) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}

	if err := cmd.Start(); err != nil {
		logger.Printf("open browser failed, please visit %s manually: %v", url, err)
	}
}
