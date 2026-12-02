package cloudflare

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	cf "github.com/cloudflare/cloudflare-go"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	api, err := cf.NewWithAPIToken("test-token", cf.BaseURL(srv.URL))
	if err != nil {
		t.Fatalf("NewWithAPIToken: %v", err)
	}

	return &Client{api: api}
}

func TestClientGetZoneID(t *testing.T) {
	t.Run("returns exact matching zone ID", func(t *testing.T) {
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet || r.URL.Path != "/zones" {
				t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
				t.Errorf("Authorization = %q, want Bearer test-token", got)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"result":[{"id":"z-other","name":"sub.example.com"},{"id":"z-123","name":"example.com"}]}`))
		})

		got, err := client.GetZoneID(context.Background(), "example.com")
		if err != nil {
			t.Fatalf("GetZoneID() unexpected error: %v", err)
		}
		if got != "z-123" {
			t.Fatalf("GetZoneID() = %q, want %q", got, "z-123")
		}
	})

	t.Run("errors when zone is missing", func(t *testing.T) {
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"result":[]}`))
		})

		if _, err := client.GetZoneID(context.Background(), "missing.example.com"); err == nil {
			t.Fatal("GetZoneID() expected error for missing zone, got nil")
		}
	})
}

func TestClientGetRecord(t *testing.T) {
	t.Run("returns existing A record", func(t *testing.T) {
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet || r.URL.Path != "/zones/z-123/dns_records" {
				t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			q := r.URL.Query()
			if q.Get("name") != "www.example.com" || q.Get("type") != "A" {
				t.Errorf("query = %v, want name=www.example.com&type=A", q)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"result":[{"id":"rec-1","type":"A","name":"www.example.com","content":"203.0.113.10"}]}`))
		})

		id, content, found, err := client.GetRecord(context.Background(), "z-123", "www.example.com")
		if err != nil {
			t.Fatalf("GetRecord() unexpected error: %v", err)
		}
		if !found || id != "rec-1" || content != "203.0.113.10" {
			t.Fatalf("GetRecord() = (%q, %q, %v), want (%q, %q, true)", id, content, found, "rec-1", "203.0.113.10")
		}
	})

	t.Run("returns not found when no A records exist", func(t *testing.T) {
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"result":[]}`))
		})

		id, content, found, err := client.GetRecord(context.Background(), "z-123", "missing.example.com")
		if err != nil {
			t.Fatalf("GetRecord() unexpected error: %v", err)
		}
		if found || id != "" || content != "" {
			t.Fatalf("GetRecord() = (%q, %q, %v), want empty/false", id, content, found)
		}
	})
}

func TestClientCreateRecord(t *testing.T) {
	t.Run("posts A record with TTL", func(t *testing.T) {
		var body map[string]any
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != "/zones/z-123/dns_records" {
				t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode body: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"result":{"id":"rec-new","type":"A","name":"api.example.com","content":"203.0.113.20","ttl":600}}`))
		})

		if err := client.CreateRecord(context.Background(), "z-123", "api.example.com", "203.0.113.20", 600); err != nil {
			t.Fatalf("CreateRecord() unexpected error: %v", err)
		}
		if body["type"] != "A" || body["name"] != "api.example.com" || body["content"] != "203.0.113.20" || body["ttl"] != float64(600) {
			t.Fatalf("CreateRecord() request body = %v", body)
		}
	})

	t.Run("returns error on API failure", func(t *testing.T) {
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"success":false,"errors":[{"code":10000,"message":"Authentication error"}]}`))
		})

		if err := client.CreateRecord(context.Background(), "z-123", "api.example.com", "203.0.113.20", 300); err == nil {
			t.Fatal("CreateRecord() expected error on 403, got nil")
		}
	})
}

func TestClientUpdateRecord(t *testing.T) {
	t.Run("patches existing record content", func(t *testing.T) {
		var body map[string]any
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPatch || r.URL.Path != "/zones/z-123/dns_records/rec-1" {
				t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode body: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"result":{"id":"rec-1","type":"A","name":"www.example.com","content":"203.0.113.99"}}`))
		})

		if err := client.UpdateRecord(context.Background(), "z-123", "rec-1", "www.example.com", "203.0.113.99"); err != nil {
			t.Fatalf("UpdateRecord() unexpected error: %v", err)
		}
		if body["name"] != "www.example.com" || body["content"] != "203.0.113.99" {
			t.Fatalf("UpdateRecord() request body = %v", body)
		}
	})

	t.Run("returns error on API failure", func(t *testing.T) {
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"success":false,"errors":[{"code":1004,"message":"DNS validation error"}]}`))
		})

		if err := client.UpdateRecord(context.Background(), "z-123", "rec-1", "www.example.com", "203.0.113.99"); err == nil {
			t.Fatal("UpdateRecord() expected error on 400, got nil")
		}
	})
}
