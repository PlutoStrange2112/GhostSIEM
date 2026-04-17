package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	ServerURL       string
	AgentToken      string
	TLSCAFile       string
	TLSCertFile     string
	TLSKeyFile      string
	HeartbeatInterval time.Duration
	BatchSize       int
	FlushInterval   time.Duration
	LogLevel        string
	Collectors      CollectorConfig
}

type CollectorConfig struct {
	SyslogEnabled       bool
	SyslogSocket        string
	ProcessEnabled      bool
	NetworkEnabled      bool
	AuditdEnabled       bool
	AuditdSocket        string
	WindowsEventEnabled bool
	FileIntegrity       FileIntegrityConfig
}

type FileIntegrityConfig struct {
	Enabled bool
	Paths   []string
}

func Load() (*Config, error) {
	cfg := &Config{
		ServerURL:         requireEnv("GOSIEM_SERVER_URL"),
		AgentToken:        requireEnv("GOSIEM_AGENT_TOKEN"),
		TLSCAFile:         getEnv("GOSIEM_TLS_CA", ""),
		TLSCertFile:       getEnv("GOSIEM_TLS_CERT", ""),
		TLSKeyFile:        getEnv("GOSIEM_TLS_KEY", ""),
		HeartbeatInterval: getEnvDuration("GOSIEM_HEARTBEAT_INTERVAL", 30*time.Second),
		BatchSize:         200,
		FlushInterval:     getEnvDuration("GOSIEM_FLUSH_INTERVAL", 5*time.Second),
		LogLevel:          getEnv("GOSIEM_LOG_LEVEL", "info"),
		Collectors: CollectorConfig{
			SyslogEnabled:       getEnvBool("GOSIEM_COLLECTOR_SYSLOG", true),
			SyslogSocket:        getEnv("GOSIEM_SYSLOG_SOCKET", "/dev/log"),
			ProcessEnabled:      getEnvBool("GOSIEM_COLLECTOR_PROCESS", true),
			NetworkEnabled:      getEnvBool("GOSIEM_COLLECTOR_NETWORK", true),
			AuditdEnabled:       getEnvBool("GOSIEM_COLLECTOR_AUDITD", true),
			AuditdSocket:        getEnv("GOSIEM_AUDITD_SOCKET", "/var/run/audispd_events"),
			WindowsEventEnabled: getEnvBool("GOSIEM_COLLECTOR_WINEVENT", true),
			FileIntegrity: FileIntegrityConfig{
				Enabled: getEnvBool("GOSIEM_COLLECTOR_FIM", true),
				Paths:   splitEnv("GOSIEM_FIM_PATHS", []string{"/etc", "/usr/bin", "/usr/sbin"}),
			},
		},
	}
	return cfg, nil
}

func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("required env var %q not set", key))
	}
	return v
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v == "1" || v == "true" || v == "yes"
}

func splitEnv(key string, fallback []string) []string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	var parts []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	return parts
}
