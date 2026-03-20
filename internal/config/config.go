package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	defaultProtocol       = "udp"
	defaultFormat         = "rfc5424"
	defaultReloadSeconds  = 5
	defaultIntervalSecond = 60
	defaultAppName        = "op-heartbeat"
)

type Config struct {
	SyslogTarget string          `yaml:"syslog_target"`
	Protocol     string          `yaml:"protocol"`
	Format       string          `yaml:"format"`
	ReloadSecs   int             `yaml:"reload_seconds"`
	Heartbeat    HeartbeatConfig `yaml:"heartbeat"`
	Runtime      RuntimeConfig   `yaml:"runtime"`
}

type HeartbeatConfig struct {
	IntervalSeconds int    `yaml:"interval_seconds"`
	JitterPercent   int    `yaml:"jitter_percent"`
	MessageContent  string `yaml:"message_content"`
	Facility        int    `yaml:"facility"`
	Severity        int    `yaml:"severity"`
	AppName         string `yaml:"app_name"`
}

type RuntimeConfig struct {
	SendOnStart           *bool  `yaml:"send_on_start"`
	IncludeLocalIP        *bool  `yaml:"include_local_ip"`
	HostnameOverride      string `yaml:"hostname_override"`
	ConnectTimeoutSeconds int    `yaml:"connect_timeout_seconds"`
}

func (r RuntimeConfig) SendOnStartEnabled() bool {
	if r.SendOnStart == nil {
		return true
	}
	return *r.SendOnStart
}

func (r RuntimeConfig) IncludeLocalIPEnabled() bool {
	if r.IncludeLocalIP == nil {
		return true
	}
	return *r.IncludeLocalIP
}

func Load(path string) (*Config, time.Time, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("read config: %w", err)
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(b, cfg); err != nil {
		return nil, time.Time{}, fmt.Errorf("parse config: %w", err)
	}

	cfg.applyDefaults()
	if err := cfg.Validate(); err != nil {
		return nil, time.Time{}, err
	}

	st, err := os.Stat(path)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("stat config: %w", err)
	}

	return cfg, st.ModTime().UTC(), nil
}

func Save(path string, cfg *Config) error {
	if cfg == nil {
		return errors.New("config is nil")
	}

	cfg.applyDefaults()
	if err := cfg.Validate(); err != nil {
		return err
	}

	b, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	if err := os.WriteFile(path, b, 0o644); err != nil {
		return fmt.Errorf("write config: %w", err)
	}

	return nil
}

func (c *Config) Validate() error {
	var errs []error

	if c.SyslogTarget == "" {
		errs = append(errs, errors.New("syslog_target is required"))
	} else {
		host, port, err := net.SplitHostPort(c.SyslogTarget)
		if err != nil {
			errs = append(errs, fmt.Errorf("syslog_target must be host:port: %w", err))
		} else {
			if strings.TrimSpace(host) == "" {
				errs = append(errs, errors.New("syslog_target host is empty"))
			}
			portNum, convErr := strconv.Atoi(port)
			if convErr != nil || portNum <= 0 || portNum > 65535 {
				errs = append(errs, errors.New("syslog_target port must be 1-65535"))
			}
		}
	}

	if c.Protocol != "udp" && c.Protocol != "tcp" {
		errs = append(errs, errors.New("protocol must be udp or tcp"))
	}

	if c.Format != "rfc3164" && c.Format != "rfc5424" {
		errs = append(errs, errors.New("format must be rfc3164 or rfc5424"))
	}

	if c.ReloadSecs < 1 {
		errs = append(errs, errors.New("reload_seconds must be >= 1"))
	}

	if c.Heartbeat.IntervalSeconds < 1 {
		errs = append(errs, errors.New("heartbeat.interval_seconds must be >= 1"))
	}

	if c.Heartbeat.JitterPercent < 0 || c.Heartbeat.JitterPercent > 50 {
		errs = append(errs, errors.New("heartbeat.jitter_percent must be between 0 and 50"))
	}

	if c.Heartbeat.MessageContent == "" {
		errs = append(errs, errors.New("heartbeat.message_content is required"))
	}

	if c.Heartbeat.Facility < 0 || c.Heartbeat.Facility > 23 {
		errs = append(errs, errors.New("heartbeat.facility must be between 0 and 23"))
	}

	if c.Heartbeat.Severity < 0 || c.Heartbeat.Severity > 7 {
		errs = append(errs, errors.New("heartbeat.severity must be between 0 and 7"))
	}

	if c.Runtime.ConnectTimeoutSeconds < 1 {
		errs = append(errs, errors.New("runtime.connect_timeout_seconds must be >= 1"))
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	return nil
}

func (c *Config) applyDefaults() {
	c.Protocol = normalizeOrDefault(c.Protocol, defaultProtocol)
	c.Format = normalizeOrDefault(c.Format, defaultFormat)

	if c.ReloadSecs == 0 {
		c.ReloadSecs = defaultReloadSeconds
	}

	if c.Heartbeat.IntervalSeconds == 0 {
		c.Heartbeat.IntervalSeconds = defaultIntervalSecond
	}

	if c.Heartbeat.MessageContent == "" {
		c.Heartbeat.MessageContent = "[HEARTBEAT] Device={hostname}, IP={ip}, Timestamp={timestamp}, Status=Active"
	}

	if c.Heartbeat.AppName == "" {
		c.Heartbeat.AppName = defaultAppName
	}

	if c.Runtime.ConnectTimeoutSeconds == 0 {
		c.Runtime.ConnectTimeoutSeconds = 3
	}
}

func normalizeOrDefault(v, d string) string {
	clean := strings.ToLower(strings.TrimSpace(v))
	if clean == "" {
		return d
	}
	return clean
}
