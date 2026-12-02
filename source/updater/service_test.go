package updater

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

type storedRecord struct {
	id      string
	content string
	ttl     int
}

type memoryStore struct {
	zones       map[string]string
	records     map[string]map[string]storedRecord
	failRecords map[string]error
	failCreate  map[string]error
	failUpdate  map[string]error

	created []string
	updated []string

	sawZoneDeadline   bool
	sawRecordDeadline bool
}

func newMemoryStore() *memoryStore {
	return &memoryStore{
		zones:       make(map[string]string),
		records:     make(map[string]map[string]storedRecord),
		failRecords: make(map[string]error),
		failCreate:  make(map[string]error),
		failUpdate:  make(map[string]error),
	}
}

func (m *memoryStore) GetZoneID(ctx context.Context, zone string) (string, error) {
	if _, ok := ctx.Deadline(); ok {
		m.sawZoneDeadline = true
	}
	id, ok := m.zones[zone]
	if !ok {
		return "", fmt.Errorf("zone not found: %s", zone)
	}
	return id, nil
}

func (m *memoryStore) GetRecord(ctx context.Context, zoneID, name string) (string, string, bool, error) {
	if _, ok := ctx.Deadline(); ok {
		m.sawRecordDeadline = true
	}
	if err, ok := m.failRecords[name]; ok {
		return "", "", false, err
	}
	rec, ok := m.records[zoneID][name]
	if !ok {
		return "", "", false, nil
	}
	return rec.id, rec.content, true, nil
}

func (m *memoryStore) CreateRecord(ctx context.Context, zoneID, name, ip string, ttl int) error {
	if err, ok := m.failCreate[name]; ok {
		return err
	}
	if m.records[zoneID] == nil {
		m.records[zoneID] = make(map[string]storedRecord)
	}
	m.records[zoneID][name] = storedRecord{id: "rec-" + name, content: ip, ttl: ttl}
	m.created = append(m.created, name)
	return nil
}

func (m *memoryStore) UpdateRecord(ctx context.Context, zoneID, recordID, name, ip string) error {
	if err, ok := m.failUpdate[name]; ok {
		return err
	}
	rec := m.records[zoneID][name]
	rec.content = ip
	m.records[zoneID][name] = rec
	m.updated = append(m.updated, name)
	return nil
}

func TestSyncerSync(t *testing.T) {
	t.Run("creates missing, skips matching, and updates drifted records", func(t *testing.T) {
		store := newMemoryStore()
		store.zones["example.com"] = "zone-1"
		store.records["zone-1"] = map[string]storedRecord{
			"same.example.com":    {id: "r1", content: "203.0.113.10", ttl: 300},
			"drifted.example.com": {id: "r2", content: "198.51.100.1", ttl: 300},
		}

		syncer := NewSyncer(store, 2*time.Second, 600)
		zones := []Zone{
			{Name: "example.com", Subdomains: []string{"missing", "same", "drifted"}},
		}

		if err := syncer.Sync(context.Background(), zones, "203.0.113.10"); err != nil {
			t.Fatalf("Sync() unexpected error: %v", err)
		}

		if !store.sawZoneDeadline || !store.sawRecordDeadline {
			t.Fatalf("expected per-operation deadlines on store calls (zone=%v, record=%v)", store.sawZoneDeadline, store.sawRecordDeadline)
		}

		if got := store.records["zone-1"]["missing.example.com"]; got.content != "203.0.113.10" || got.ttl != 600 {
			t.Fatalf("missing record = %+v, want content=203.0.113.10 ttl=600", got)
		}
		if got := store.records["zone-1"]["drifted.example.com"]; got.content != "203.0.113.10" {
			t.Fatalf("drifted record = %+v, want content=203.0.113.10", got)
		}
		if len(store.created) != 1 || store.created[0] != "missing.example.com" {
			t.Fatalf("created = %v, want [missing.example.com]", store.created)
		}
		if len(store.updated) != 1 || store.updated[0] != "drifted.example.com" {
			t.Fatalf("updated = %v, want [drifted.example.com]", store.updated)
		}
	})

	t.Run("best-effort continues across failures and returns aggregated error", func(t *testing.T) {
		store := newMemoryStore()
		store.zones["ok.com"] = "zone-ok"
		store.failRecords["broken.ok.com"] = errors.New("upstream 500")

		syncer := NewSyncer(store, 2*time.Second, 300)
		zones := []Zone{
			{Name: "missing.com", Subdomains: []string{"www"}},
			{Name: "ok.com", Subdomains: []string{"broken", "healthy"}},
		}

		err := syncer.Sync(context.Background(), zones, "203.0.113.20")
		if err == nil {
			t.Fatal("Sync() expected aggregated error, got nil")
		}

		if got := store.records["zone-ok"]["healthy.ok.com"]; got.content != "203.0.113.20" {
			t.Fatalf("healthy record not synced despite best-effort: %+v", got)
		}
	})

	t.Run("propagates create and update errors while continuing remaining records", func(t *testing.T) {
		store := newMemoryStore()
		store.zones["example.com"] = "zone-1"
		store.records["zone-1"] = map[string]storedRecord{
			"drifted.example.com": {id: "r1", content: "198.51.100.1", ttl: 300},
		}
		createErr := errors.New("create denied")
		updateErr := errors.New("update denied")
		store.failCreate["new.example.com"] = createErr
		store.failUpdate["drifted.example.com"] = updateErr

		syncer := NewSyncer(store, 2*time.Second, 300)
		zones := []Zone{
			{Name: "example.com", Subdomains: []string{"new", "drifted", "ok"}},
		}

		err := syncer.Sync(context.Background(), zones, "203.0.113.30")
		if !errors.Is(err, createErr) {
			t.Fatalf("Sync() error = %v, want to wrap %v", err, createErr)
		}
		if !errors.Is(err, updateErr) {
			t.Fatalf("Sync() error = %v, want to wrap %v", err, updateErr)
		}
		if got := store.records["zone-1"]["ok.example.com"]; got.content != "203.0.113.30" {
			t.Fatalf("ok record not created despite sibling failures: %+v", got)
		}
	})
}
