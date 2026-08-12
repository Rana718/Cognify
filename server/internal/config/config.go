package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Env  string
	Port string

	MongoURL string
	DBName   string
	RedisURL string

	JWTSecret     string
	JWTExpiry     time.Duration
	CookieName    string
	CookieDomain  string
	CookieSecure  bool
	InternalToken string

	AppURL         string
	APIURL         string
	AllowedOrigins []string

	GithubID         string
	GithubSecret     string
	GoogleID         string
	GoogleSecret     string
	OAuthStateSecret string

	SMTPHost   string
	SMTPPort   int
	SMTPUser   string
	SMTPPass   string
	MailFrom   string
	OwnerEmail string

	CloudinaryCloudName string
	CloudinaryAPIKey    string
	CloudinaryAPISecret string
	CloudinaryPreset    string

	GeminiAPIKey string
	GeminiModel  string

	FlashcardUseMock bool

	PythonBin      string
	PDFExtractor   string
	PDFPagesPerRun int
}

func Load() (*Config, error) {
	loadDotEnv()

	c := &Config{
		Env:  env("APP_ENV", "development"),
		Port: env("PORT", "8080"),

		MongoURL: env("MONGO_URL", ""),
		DBName:   env("DB_NAME", "studySproutUser"),
		RedisURL: env("REDIS_URL", "redis://localhost:6379"),

		JWTSecret:     env("JWT_SECRET", ""),
		JWTExpiry:     duration("JWT_EXPIRY", 30*24*time.Hour),
		CookieName:    env("COOKIE_NAME", "ss_session"),
		CookieDomain:  env("COOKIE_DOMAIN", ""),
		CookieSecure:  boolean("COOKIE_SECURE", false),
		InternalToken: env("INTERNAL_SECRET", ""),

		AppURL: env("APP_URL", "http://localhost:3000"),
		APIURL: env("API_URL", "http://localhost:8080"),
		AllowedOrigins: list("ALLOWED_ORIGINS", []string{
			"http://localhost:3000",
			"http://127.0.0.1:3000",
		}),

		GithubID:         env("GITHUB_ID", ""),
		GithubSecret:     env("GITHUB_SECRET", ""),
		GoogleID:         env("GOOGLE_ID", ""),
		GoogleSecret:     env("GOOGLE_SECRET", ""),
		OAuthStateSecret: env("OAUTH_STATE_SECRET", env("JWT_SECRET", "")),

		SMTPHost:   env("SMTP_HOST", "smtp-relay.brevo.com"),
		SMTPPort:   integer("SMTP_PORT", 587),
		SMTPUser:   env("BREVO_SMTP_USER", ""),
		SMTPPass:   env("BREVO_SMTP_PASS", ""),
		MailFrom:   env("MAIL_FROM", "StudySprout <no-reply@studysprout.app>"),
		OwnerEmail: env("OWNER_EMAIL", ""),

		CloudinaryCloudName: env("CLOUDINARY_CLOUD_NAME", ""),
		CloudinaryAPIKey:    env("CLOUDINARY_API_KEY", ""),
		CloudinaryAPISecret: env("CLOUDINARY_API_SECRET", ""),
		CloudinaryPreset:    env("CLOUDINARY_UPLOAD_PRESET", "studysprout"),

		GeminiAPIKey: env("GEMINI_API_KEY", ""),
		GeminiModel:  env("GEMINI_MODEL", "gemini-2.5-flash"),

		FlashcardUseMock: boolean("FLASHCARD_USE_MOCK", false),

		PythonBin:      env("PYTHON_BIN", "python3"),
		PDFExtractor:   env("PDF_EXTRACTOR", "scripts/pdf_extractor.py"),
		PDFPagesPerRun: integer("PDF_PAGES_PER_RUN", 20),
	}

	if err := c.validate(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Config) IsProduction() bool {
	return c.Env == "production"
}

func (c *Config) validate() error {
	var missing []string
	required := map[string]string{
		"MONGO_URL":  c.MongoURL,
		"JWT_SECRET": c.JWTSecret,
	}
	for k, v := range required {
		if strings.TrimSpace(v) == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("config: missing required environment variables: %s", strings.Join(missing, ", "))
	}
	return nil
}

func loadDotEnv() {
	for _, path := range []string{".env", "../.env", "../../.env"} {
		if err := godotenv.Load(path); err == nil {
			return
		}
	}
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return v
	}
	return fallback
}

func integer(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
	}
	return fallback
}

func boolean(key string, fallback bool) bool {
	if v, ok := os.LookupEnv(key); ok {
		if b, err := strconv.ParseBool(strings.TrimSpace(v)); err == nil {
			return b
		}
	}
	return fallback
}

func duration(key string, fallback time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok {
		if d, err := time.ParseDuration(strings.TrimSpace(v)); err == nil {
			return d
		}
	}
	return fallback
}

func list(key string, fallback []string) []string {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return fallback
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}
