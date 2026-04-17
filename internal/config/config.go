package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Env         string
	Server      ServerConfig
	Database    DatabaseConfig
	Redis       RedisConfig
	GCP         GCPConfig
	Auth        AuthConfig
	TLS         TLSConfig
	Agent       AgentConfig
}

type ServerConfig struct {
	Port            int
	Host            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
	TrustedProxies  []string
}

type DatabaseConfig struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

type RedisConfig struct {
	URL      string
	Password string
	DB       int
}

type GCPConfig struct {
	ProjectID        string
	Region           string
	PubSubTopic      string
	BigQueryDataset  string
	BigQueryTable    string
	SecretManagerEnv string
	KMSKeyRing       string
	KMSCryptoKey     string
}

type AuthConfig struct {
	JWTSecret            string
	AccessTokenTTL       time.Duration
	RefreshTokenTTL      time.Duration
	SessionTTL           time.Duration
	CSRFTokenTTL         time.Duration
	BcryptCost           int
	Argon2Memory         uint32
	Argon2Iterations     uint32
	Argon2Parallelism    uint8
	Argon2SaltLen        uint32
	Argon2KeyLen         uint32
	MaxLoginAttempts     int
	LockoutDuration      time.Duration
	CookieDomain         string
	CookieSecure         bool
	CookieSameSite       string
}

type TLSConfig struct {
	CertFile    string
	KeyFile     string
	CAFile      string
	MinVersion  string
}

type AgentConfig struct {
	ListenAddr      string
	MTLSCACert      string
	MTLSServerCert  string
	MTLSServerKey   string
	HeartbeatTTL    time.Duration
}

func Load() (*Config, error) {
	cfg := &Config{
		Env: getEnv("ENV", "development"),
		Server: ServerConfig{
			Port:            getEnvInt("PORT", 8443),
			Host:            getEnv("HOST", "0.0.0.0"),
			ReadTimeout:     getEnvDuration("READ_TIMEOUT", 15*time.Second),
			WriteTimeout:    getEnvDuration("WRITE_TIMEOUT", 15*time.Second),
			IdleTimeout:     getEnvDuration("IDLE_TIMEOUT", 60*time.Second),
			ShutdownTimeout: getEnvDuration("SHUTDOWN_TIMEOUT", 30*time.Second),
		},
		Database: DatabaseConfig{
			URL:             requireEnv("DATABASE_URL"),
			MaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime: getEnvDuration("DB_CONN_MAX_LIFETIME", 5*time.Minute),
			ConnMaxIdleTime: getEnvDuration("DB_CONN_MAX_IDLE_TIME", 1*time.Minute),
		},
		Redis: RedisConfig{
			URL: requireEnv("REDIS_URL"),
			DB:  getEnvInt("REDIS_DB", 0),
		},
		GCP: GCPConfig{
			ProjectID:       getEnv("GCP_PROJECT_ID", ""),
			Region:          getEnv("GCP_REGION", "us-east1"),
			PubSubTopic:     getEnv("PUBSUB_TOPIC", "gosiem-events"),
			BigQueryDataset: getEnv("BIGQUERY_DATASET", "gosiem_logs"),
			BigQueryTable:   getEnv("BIGQUERY_TABLE", "events"),
			KMSKeyRing:      getEnv("KMS_KEY_RING", "gosiem"),
			KMSCryptoKey:    getEnv("KMS_CRYPTO_KEY", "data-encryption"),
		},
		Auth: AuthConfig{
			JWTSecret:           requireEnv("JWT_SECRET"),
			AccessTokenTTL:      getEnvDuration("ACCESS_TOKEN_TTL", 15*time.Minute),
			RefreshTokenTTL:     getEnvDuration("REFRESH_TOKEN_TTL", 7*24*time.Hour),
			SessionTTL:          getEnvDuration("SESSION_TTL", 24*time.Hour),
			CSRFTokenTTL:        getEnvDuration("CSRF_TOKEN_TTL", 1*time.Hour),
			Argon2Memory:        getEnvUint32("ARGON2_MEMORY", 65536),
			Argon2Iterations:    getEnvUint32("ARGON2_ITERATIONS", 3),
			Argon2Parallelism:   uint8(getEnvInt("ARGON2_PARALLELISM", 4)),
			Argon2SaltLen:       getEnvUint32("ARGON2_SALT_LEN", 32),
			Argon2KeyLen:        getEnvUint32("ARGON2_KEY_LEN", 64),
			MaxLoginAttempts:    getEnvInt("MAX_LOGIN_ATTEMPTS", 5),
			LockoutDuration:     getEnvDuration("LOCKOUT_DURATION", 15*time.Minute),
			CookieDomain:        getEnv("COOKIE_DOMAIN", ""),
			CookieSecure:        getEnv("ENV", "development") == "production",
			CookieSameSite:      getEnv("COOKIE_SAME_SITE", "Strict"),
		},
		TLS: TLSConfig{
			CertFile:   getEnv("TLS_CERT_FILE", ""),
			KeyFile:    getEnv("TLS_KEY_FILE", ""),
			CAFile:     getEnv("TLS_CA_FILE", ""),
			MinVersion: getEnv("TLS_MIN_VERSION", "1.3"),
		},
		Agent: AgentConfig{
			ListenAddr:   getEnv("AGENT_LISTEN_ADDR", "0.0.0.0:9443"),
			MTLSCACert:   getEnv("MTLS_CA_CERT", ""),
			MTLSServerCert: getEnv("MTLS_SERVER_CERT", ""),
			MTLSServerKey:  getEnv("MTLS_SERVER_KEY", ""),
			HeartbeatTTL: getEnvDuration("AGENT_HEARTBEAT_TTL", 90*time.Second),
		},
	}

	if len(cfg.Auth.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}

	return cfg, nil
}

func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("required environment variable %q is not set", key))
	}
	return v
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvUint32(key string, fallback uint32) uint32 {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.ParseUint(v, 10, 32); err == nil {
			return uint32(i)
		}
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
