package main

import (
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/sollie/cloudflare-dyndns/updater"
)

const (
	defaultTimeout = 5 * time.Second
	defaultTTL     = 300
)

var (
	zoneRegex      = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`)
	subdomainRegex = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)
)

type Config struct {
	Token    string
	Zones    []updater.Zone
	LogLevel slog.Level
	Timeout  time.Duration
	TTL      int
}

func LoadConfig(getenv func(string) string) (Config, error) {
	var cfg Config

	cfg.Token = getenv("CFDD_TOKEN")
	if cfg.Token == "" {
		return Config{}, fmt.Errorf("CFDD_TOKEN is required")
	}

	switch strings.ToLower(getenv("CFDD_LOG_LEVEL")) {
	case "debug":
		cfg.LogLevel = slog.LevelDebug
	case "error":
		cfg.LogLevel = slog.LevelError
	case "info":
		cfg.LogLevel = slog.LevelInfo
	default:
		cfg.LogLevel = slog.LevelWarn
	}

	timeoutStr := getenv("CFDD_TIMEOUT_SECONDS")
	if timeoutStr == "" {
		cfg.Timeout = defaultTimeout
	} else {
		timeoutSeconds, err := strconv.Atoi(timeoutStr)
		if err != nil || timeoutSeconds <= 0 {
			return Config{}, fmt.Errorf("invalid CFDD_TIMEOUT_SECONDS value %q: must be a positive integer", timeoutStr)
		}
		cfg.Timeout = time.Duration(timeoutSeconds) * time.Second
	}

	ttlStr := getenv("CFDD_TTL")
	if ttlStr == "" {
		cfg.TTL = defaultTTL
	} else {
		ttl, err := strconv.Atoi(ttlStr)
		if err != nil || ttl <= 0 {
			return Config{}, fmt.Errorf("invalid CFDD_TTL value %q: must be a positive integer", ttlStr)
		}
		cfg.TTL = ttl
	}

	for i := 1; ; i++ {
		zoneKey := fmt.Sprintf("CFDD_ZONE_%d", i)
		subdomainsKey := fmt.Sprintf("CFDD_SUBDOMAINS_%d", i)

		zone := getenv(zoneKey)
		subdomains := getenv(subdomainsKey)

		if zone == "" && subdomains == "" {
			break
		}
		if zone == "" || subdomains == "" {
			return Config{}, fmt.Errorf("incomplete zone configuration: both %s and %s must be set", zoneKey, subdomainsKey)
		}

		cfg.Zones = append(cfg.Zones, updater.Zone{
			Name:       zone,
			Subdomains: strings.Split(strings.ReplaceAll(subdomains, " ", ""), ","),
		})
	}

	if err := validateConfig(cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func validateConfig(cfg Config) error {
	if len(cfg.Zones) == 0 {
		return fmt.Errorf("no zones configured - please set CFDD_ZONE_1 and CFDD_SUBDOMAINS_1")
	}

	for i, zone := range cfg.Zones {
		if zone.Name == "" {
			return fmt.Errorf("zone %d has empty name", i+1)
		}

		if !zoneRegex.MatchString(zone.Name) {
			return fmt.Errorf("zone %d has invalid name format: %s", i+1, zone.Name)
		}

		if len(zone.Subdomains) == 0 {
			return fmt.Errorf("zone %d (%s) has no subdomains configured", i+1, zone.Name)
		}

		for j, subdomain := range zone.Subdomains {
			if subdomain == "" {
				return fmt.Errorf("zone %d (%s) has empty subdomain at position %d", i+1, zone.Name, j+1)
			}

			if !subdomainRegex.MatchString(subdomain) {
				return fmt.Errorf("zone %d (%s) has invalid subdomain format: %s", i+1, zone.Name, subdomain)
			}
		}
	}

	return nil
}
