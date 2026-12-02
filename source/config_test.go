package main

import (
	"log/slog"
	"reflect"
	"testing"
	"time"

	"github.com/sollie/cloudflare-dyndns/updater"
)

func mapGetenv(env map[string]string) func(string) string {
	return func(key string) string {
		return env[key]
	}
}

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr bool
	}{
		{
			name: "minimal valid config uses defaults",
			env: map[string]string{
				"CFDD_TOKEN":        "tok-123",
				"CFDD_ZONE_1":       "example.com",
				"CFDD_SUBDOMAINS_1": "www",
			},
			want: Config{
				Token:    "tok-123",
				Zones:    []updater.Zone{{Name: "example.com", Subdomains: []string{"www"}}},
				LogLevel: slog.LevelWarn,
				Timeout:  5 * time.Second,
				TTL:      300,
			},
		},
		{
			name: "multi-zone config with custom options and whitespace",
			env: map[string]string{
				"CFDD_TOKEN":           "tok-456",
				"CFDD_LOG_LEVEL":       "DeBuG",
				"CFDD_TIMEOUT_SECONDS": "12",
				"CFDD_TTL":             "600",
				"CFDD_ZONE_1":          "example.com",
				"CFDD_SUBDOMAINS_1":    "www, api",
				"CFDD_ZONE_2":          "example.org",
				"CFDD_SUBDOMAINS_2":    "home",
			},
			want: Config{
				Token: "tok-456",
				Zones: []updater.Zone{
					{Name: "example.com", Subdomains: []string{"www", "api"}},
					{Name: "example.org", Subdomains: []string{"home"}},
				},
				LogLevel: slog.LevelDebug,
				Timeout:  12 * time.Second,
				TTL:      600,
			},
		},
		{
			name: "missing token",
			env: map[string]string{
				"CFDD_ZONE_1":       "example.com",
				"CFDD_SUBDOMAINS_1": "www",
			},
			wantErr: true,
		},
		{
			name: "no zones configured",
			env: map[string]string{
				"CFDD_TOKEN": "tok-123",
			},
			wantErr: true,
		},
		{
			name: "half-configured zone without subdomains",
			env: map[string]string{
				"CFDD_TOKEN":        "tok-123",
				"CFDD_ZONE_1":       "example.com",
				"CFDD_SUBDOMAINS_1": "www",
				"CFDD_ZONE_2":       "example.org",
			},
			wantErr: true,
		},
		{
			name: "half-configured subdomains without zone",
			env: map[string]string{
				"CFDD_TOKEN":        "tok-123",
				"CFDD_SUBDOMAINS_1": "www",
			},
			wantErr: true,
		},
		{
			name: "invalid zone format",
			env: map[string]string{
				"CFDD_TOKEN":        "tok-123",
				"CFDD_ZONE_1":       "-bad-.com",
				"CFDD_SUBDOMAINS_1": "www",
			},
			wantErr: true,
		},
		{
			name: "invalid subdomain format",
			env: map[string]string{
				"CFDD_TOKEN":        "tok-123",
				"CFDD_ZONE_1":       "example.com",
				"CFDD_SUBDOMAINS_1": "bad_sub",
			},
			wantErr: true,
		},
		{
			name: "empty subdomain from trailing comma",
			env: map[string]string{
				"CFDD_TOKEN":        "tok-123",
				"CFDD_ZONE_1":       "example.com",
				"CFDD_SUBDOMAINS_1": "www,",
			},
			wantErr: true,
		},
		{
			name: "non-numeric timeout",
			env: map[string]string{
				"CFDD_TOKEN":           "tok-123",
				"CFDD_TIMEOUT_SECONDS": "abc",
				"CFDD_ZONE_1":          "example.com",
				"CFDD_SUBDOMAINS_1":    "www",
			},
			wantErr: true,
		},
		{
			name: "zero timeout",
			env: map[string]string{
				"CFDD_TOKEN":           "tok-123",
				"CFDD_TIMEOUT_SECONDS": "0",
				"CFDD_ZONE_1":          "example.com",
				"CFDD_SUBDOMAINS_1":    "www",
			},
			wantErr: true,
		},
		{
			name: "negative TTL",
			env: map[string]string{
				"CFDD_TOKEN":        "tok-123",
				"CFDD_TTL":          "-10",
				"CFDD_ZONE_1":       "example.com",
				"CFDD_SUBDOMAINS_1": "www",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := LoadConfig(mapGetenv(tt.env))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("LoadConfig() expected error, got nil (config: %+v)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("LoadConfig() unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("LoadConfig() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
