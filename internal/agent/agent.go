package agent

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"logapp/internal/config"
	"logapp/internal/syslog"
)

type Agent struct {
	configPath string
	logger     *log.Logger
	rand       *rand.Rand

	cfgValue atomic.Value

	modMu      sync.Mutex
	lastModUTC time.Time

	senderMu sync.Mutex
	sender   *syslog.Sender
}

func New(configPath string, logger *log.Logger, seed int64) *Agent {
	return &Agent{
		configPath: configPath,
		logger:     logger,
		rand:       rand.New(rand.NewSource(seed)),
	}
}

func (a *Agent) Run(ctx context.Context) error {
	cfg, modUTC, err := config.Load(a.configPath)
	if err != nil {
		return fmt.Errorf("load initial config: %w", err)
	}

	a.cfgValue.Store(cfg)
	a.setModTime(modUTC)
	a.swapSender(cfg)
	defer a.closeSender()

	a.logger.Printf("config loaded: target=%s protocol=%s format=%s interval=%ds jitter=%d%%", cfg.SyslogTarget, cfg.Protocol, cfg.Format, cfg.Heartbeat.IntervalSeconds, cfg.Heartbeat.JitterPercent)

	if cfg.Runtime.SendOnStartEnabled() {
		if err := a.sendHeartbeat(cfg); err != nil {
			a.logger.Printf("startup send failed: %v", err)
		} else {
			a.logger.Printf("startup heartbeat sent")
		}
	}

	hbTimer := time.NewTimer(a.nextInterval(cfg))
	defer hbTimer.Stop()

	reloadTicker := time.NewTicker(time.Duration(cfg.ReloadSecs) * time.Second)
	defer reloadTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			a.logger.Printf("stopping: %v", ctx.Err())
			return nil
		case <-hbTimer.C:
			activeCfg := a.currentConfig()
			if err := a.sendHeartbeat(activeCfg); err != nil {
				a.logger.Printf("heartbeat error: %v", err)
			} else {
				a.logger.Printf("heartbeat sent: target=%s protocol=%s", activeCfg.SyslogTarget, activeCfg.Protocol)
			}
			hbTimer.Reset(a.nextInterval(activeCfg))
		case <-reloadTicker.C:
			changed, newCfg, newModUTC, err := a.tryReload()
			if err != nil {
				a.logger.Printf("config reload error: %v", err)
				continue
			}

			if !changed {
				continue
			}

			oldCfg := a.currentConfig()
			a.cfgValue.Store(newCfg)
			a.setModTime(newModUTC)

			if oldCfg.Protocol != newCfg.Protocol || oldCfg.SyslogTarget != newCfg.SyslogTarget || oldCfg.Runtime.ConnectTimeoutSeconds != newCfg.Runtime.ConnectTimeoutSeconds {
				a.swapSender(newCfg)
			}

			if oldCfg.ReloadSecs != newCfg.ReloadSecs {
				reloadTicker.Reset(time.Duration(newCfg.ReloadSecs) * time.Second)
			}

			a.logger.Printf("config reloaded: target=%s protocol=%s format=%s interval=%ds", newCfg.SyslogTarget, newCfg.Protocol, newCfg.Format, newCfg.Heartbeat.IntervalSeconds)
		}
	}
}

func (a *Agent) tryReload() (bool, *config.Config, time.Time, error) {
	st, err := os.Stat(a.configPath)
	if err != nil {
		return false, nil, time.Time{}, fmt.Errorf("stat config: %w", err)
	}
	modUTC := st.ModTime().UTC()

	if !modUTC.After(a.modTime()) {
		return false, nil, time.Time{}, nil
	}

	cfg, loadedModUTC, err := config.Load(a.configPath)
	if err != nil {
		return false, nil, time.Time{}, fmt.Errorf("load updated config: %w", err)
	}

	return true, cfg, loadedModUTC, nil
}

func (a *Agent) sendHeartbeat(cfg *config.Config) error {
	payload := a.buildPayload(cfg, time.Now())
	return a.send(payload)
}

func (a *Agent) send(payload string) error {
	a.senderMu.Lock()
	s := a.sender
	a.senderMu.Unlock()

	if s == nil {
		return errors.New("sender not initialized")
	}

	return s.Send(payload)
}

func (a *Agent) buildPayload(cfg *config.Config, ts time.Time) string {
	hostname := strings.TrimSpace(cfg.Runtime.HostnameOverride)
	if hostname == "" {
		hn, err := os.Hostname()
		if err != nil || hn == "" {
			hostname = "unknown-host"
		} else {
			hostname = hn
		}
	}

	ip := ""
	if cfg.Runtime.IncludeLocalIPEnabled() {
		ip = primaryIPv4()
	}
	if ip == "" {
		ip = "unknown"
	}

	msg := renderTemplate(cfg.Heartbeat.MessageContent, hostname, ip, ts)
	msg = sanitizeValue(msg)

	pri := cfg.Heartbeat.Facility*8 + cfg.Heartbeat.Severity
	app := strings.TrimSpace(cfg.Heartbeat.AppName)
	if app == "" {
		app = "op-heartbeat"
	}
	app = sanitizeToken(app)

	if cfg.Format == "rfc3164" {
		return fmt.Sprintf("<%d>%s %s %s: %s", pri, ts.Format("Jan _2 15:04:05"), hostname, app, msg)
	}

	return fmt.Sprintf("<%d>1 %s %s %s - - - %s", pri, ts.Format(time.RFC3339), hostname, app, msg)
}

func (a *Agent) nextInterval(cfg *config.Config) time.Duration {
	base := time.Duration(cfg.Heartbeat.IntervalSeconds) * time.Second
	jitter := cfg.Heartbeat.JitterPercent
	if jitter <= 0 {
		return base
	}

	maxShift := float64(base) * float64(jitter) / 100.0
	shift := (a.rand.Float64()*2.0 - 1.0) * maxShift
	next := time.Duration(float64(base) + shift)
	if next < time.Second {
		return time.Second
	}
	return next
}

func (a *Agent) currentConfig() *config.Config {
	v := a.cfgValue.Load()
	if v == nil {
		return nil
	}
	return v.(*config.Config)
}

func (a *Agent) swapSender(cfg *config.Config) {
	a.senderMu.Lock()
	defer a.senderMu.Unlock()

	if a.sender != nil {
		_ = a.sender.Close()
	}

	a.sender = syslog.NewSender(cfg.Protocol, cfg.SyslogTarget, time.Duration(cfg.Runtime.ConnectTimeoutSeconds)*time.Second)
}

func (a *Agent) closeSender() {
	a.senderMu.Lock()
	defer a.senderMu.Unlock()
	if a.sender != nil {
		_ = a.sender.Close()
		a.sender = nil
	}
}

func (a *Agent) modTime() time.Time {
	a.modMu.Lock()
	defer a.modMu.Unlock()
	return a.lastModUTC
}

func (a *Agent) setModTime(t time.Time) {
	a.modMu.Lock()
	defer a.modMu.Unlock()
	a.lastModUTC = t
}

func renderTemplate(tmpl, hostname, ip string, ts time.Time) string {
	r := strings.NewReplacer(
		"{hostname}", hostname,
		"{ip}", ip,
		"{timestamp}", ts.Format(time.RFC3339),
		"{unix}", strconv.FormatInt(ts.Unix(), 10),
	)
	return r.Replace(tmpl)
}

func sanitizeValue(v string) string {
	clean := strings.ReplaceAll(v, "\r", " ")
	clean = strings.ReplaceAll(clean, "\n", " ")
	clean = strings.TrimSpace(clean)
	if clean == "" {
		return "-"
	}
	return clean
}

func sanitizeToken(v string) string {
	clean := sanitizeValue(v)
	clean = strings.ReplaceAll(clean, " ", "_")
	return clean
}

func primaryIPv4() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ip, ok := extractIP(addr)
			if !ok {
				continue
			}
			if ip.IsLoopback() {
				continue
			}
			ipv4 := ip.To4()
			if ipv4 == nil {
				continue
			}
			return ipv4.String()
		}
	}
	return ""
}

func extractIP(addr net.Addr) (net.IP, bool) {
	switch v := addr.(type) {
	case *net.IPNet:
		return v.IP, true
	case *net.IPAddr:
		return v.IP, true
	default:
		return nil, false
	}
}
