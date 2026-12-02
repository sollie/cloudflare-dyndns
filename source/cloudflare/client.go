package cloudflare

import (
	"context"
	"fmt"

	"github.com/cloudflare/cloudflare-go"
)

type Client struct {
	api *cloudflare.API
}

func NewClient(token string) (*Client, error) {
	api, err := cloudflare.NewWithAPIToken(token)
	if err != nil {
		return nil, err
	}

	return &Client{api: api}, nil
}

func (c *Client) GetZoneID(ctx context.Context, zone string) (string, error) {
	zones, err := c.api.ListZones(ctx, zone)
	if err != nil {
		return "", err
	}

	for _, z := range zones {
		if z.Name == zone {
			return z.ID, nil
		}
	}

	return "", fmt.Errorf("zone not found: %s", zone)
}

func (c *Client) GetRecord(ctx context.Context, zoneID, name string) (string, string, bool, error) {
	zone := cloudflare.ZoneIdentifier(zoneID)
	records, _, err := c.api.ListDNSRecords(ctx, zone, cloudflare.ListDNSRecordsParams{
		Name: name,
		Type: "A",
	})
	if err != nil {
		return "", "", false, err
	}

	if len(records) == 0 {
		return "", "", false, nil
	}

	return records[0].ID, records[0].Content, true, nil
}

func (c *Client) CreateRecord(ctx context.Context, zoneID, name, ip string, ttl int) error {
	createParams := cloudflare.CreateDNSRecordParams{
		Type:    "A",
		Name:    name,
		Content: ip,
		TTL:     ttl,
	}

	zone := cloudflare.ZoneIdentifier(zoneID)
	if _, err := c.api.CreateDNSRecord(ctx, zone, createParams); err != nil {
		return fmt.Errorf("failed to create DNS record: %w", err)
	}

	return nil
}

func (c *Client) UpdateRecord(ctx context.Context, zoneID, recordID, name, ip string) error {
	updateParams := cloudflare.UpdateDNSRecordParams{
		ID:      recordID,
		Name:    name,
		Content: ip,
	}

	zone := cloudflare.ZoneIdentifier(zoneID)
	if _, err := c.api.UpdateDNSRecord(ctx, zone, updateParams); err != nil {
		return fmt.Errorf("failed to update DNS record: %w", err)
	}

	return nil
}
