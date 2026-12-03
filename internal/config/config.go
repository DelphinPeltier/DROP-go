package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config regroupe toute la configuration de l'application chargée depuis l'environnement.
type Config struct {
	Port           string
	DatabaseURL    string
	JWTSecret      string
	PaymentWorkers int
	ReservationTTL time.Duration
	UnsafeNoLock   bool
}

// Load charge la configuration depuis les variables d'environnement.
// Si un fichier .env local existe, ses clés non encore définies dans l'environnement sont chargées.
func Load() (Config, error) {
	_ = loadDotEnv(".env")

	cfg := Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
		JWTSecret:   strings.TrimSpace(os.Getenv("JWT_SECRET")),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL est obligatoire")
	}
	if cfg.JWTSecret == "" {
		return Config{}, errors.New("JWT_SECRET est obligatoire")
	}

	workersStr := getEnv("PAYMENT_WORKERS", "5")
	workers, err := strconv.Atoi(workersStr)
	if err != nil || workers < 1 {
		return Config{}, fmt.Errorf("PAYMENT_WORKERS invalide (%q) : doit être un entier >= 1", workersStr)
	}
	cfg.PaymentWorkers = workers

	ttlStr := getEnv("RESERVATION_TTL", "15s")
	ttl, err := time.ParseDuration(ttlStr)
	if err != nil || ttl <= 0 {
		return Config{}, fmt.Errorf("RESERVATION_TTL invalide (%q) : ex. 15s, 1m", ttlStr)
	}
	cfg.ReservationTTL = ttl

	unsafeStr := getEnv("UNSAFE_NO_LOCK", "false")
	unsafeNoLock, err := strconv.ParseBool(unsafeStr)
	if err != nil {
		return Config{}, fmt.Errorf("UNSAFE_NO_LOCK invalide (%q) : true ou false attendu", unsafeStr)
	}
	cfg.UnsafeNoLock = unsafeNoLock

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

// loadDotEnv lit un fichier .env simple (KEY=VALUE) sans dépendance externe.
// Les variables déjà présentes dans l'environnement système restent prioritaires.
func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
	return scanner.Err()
}
