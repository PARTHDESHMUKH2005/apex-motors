package main

import (
	"os"
	"strings"
	"time"
)

// ─── Application Configuration ────────────────────────────────────────────────
// All tuneable constants live here. Easy to swap to env vars later.

var jwtSecret = []byte(envOrDefault("JWT_SECRET", "apex-motors-local-development-secret"))

var (
	// Token lifetimes
	accessTokenTTL  = 15 * time.Minute
	refreshTokenTTL = 7 * 24 * time.Hour

	// Rate limiting: max requests per IP per minute on auth endpoints
	rateLimitWindow = time.Minute
	rateLimitMax    = 10

	// Server settings
	serverAddr     = envOrDefault("SERVER_ADDR", ":5001")
	serverReadTTO  = 15 * time.Second
	serverWriteTTO = 15 * time.Second
	serverIdleTTO  = 60 * time.Second

	// Demo credentials are configurable for local development and demos.
	demoUsername = envOrDefault("DEMO_USERNAME", "seller")
	demoPassword = envOrDefault("DEMO_PASSWORD", "carmarket123")
)

// allowedOrigins controls which origins the CORS middleware accepts.
// In production, replace with your actual front-end domain.
var allowedOrigins = configuredOrigins()

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func configuredOrigins() []string {
	value := envOrDefault("ALLOWED_ORIGINS", "http://localhost:5001")
	parts := strings.Split(value, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		if origin := strings.TrimSpace(part); origin != "" {
			origins = append(origins, origin)
		}
	}
	return origins
}
