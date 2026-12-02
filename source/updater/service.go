package updater

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

type Zone struct {
	Name       string
	Subdomains []string
}

type RecordStore interface {
	GetZoneID(ctx context.Context, zone string) (string, error)
	GetRecord(ctx context.Context, zoneID, name string) (id, content string, found bool, err error)
	CreateRecord(ctx context.Context, zoneID, name, ip string, ttl int) error
	UpdateRecord(ctx context.Context, zoneID, recordID, name, ip string) error
}

type Syncer struct {
	store   RecordStore
	timeout time.Duration
	ttl     int
}

func NewSyncer(store RecordStore, timeout time.Duration, ttl int) *Syncer {
	return &Syncer{
		store:   store,
		timeout: timeout,
		ttl:     ttl,
	}
}

func (s *Syncer) Sync(ctx context.Context, zones []Zone, wanIP string) error {
	var errs []error

	for _, zone := range zones {
		zoneID, err := s.getZoneID(ctx, zone.Name)
		if err != nil {
			slog.Error(fmt.Sprintf("Failed to get zone ID for %s: %v", zone.Name, err))
			errs = append(errs, fmt.Errorf("zone %s: %w", zone.Name, err))
			continue
		}

		for _, subdomain := range zone.Subdomains {
			recordName := subdomain + "." + zone.Name
			if err := s.syncRecord(ctx, zoneID, recordName, wanIP); err != nil {
				slog.Error(fmt.Sprintf("Failed to sync record %s: %v", recordName, err))
				errs = append(errs, fmt.Errorf("record %s: %w", recordName, err))
			} else {
				slog.Debug(fmt.Sprintf("Successfully synced record %s", recordName))
			}
		}
	}

	return errors.Join(errs...)
}

func (s *Syncer) getZoneID(ctx context.Context, zoneName string) (string, error) {
	opCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	return s.store.GetZoneID(opCtx, zoneName)
}

func (s *Syncer) syncRecord(ctx context.Context, zoneID, recordName, wanIP string) error {
	opCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	recordID, content, found, err := s.store.GetRecord(opCtx, zoneID, recordName)
	if err != nil {
		return err
	}

	if !found {
		return s.store.CreateRecord(opCtx, zoneID, recordName, wanIP, s.ttl)
	}

	if content == wanIP {
		return nil
	}

	return s.store.UpdateRecord(opCtx, zoneID, recordID, recordName, wanIP)
}
