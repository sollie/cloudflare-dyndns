package dns

import (
	"context"
	"fmt"
	"net"

	"github.com/miekg/dns"
)

type Resolver struct {
	addr   string
	target string
}

func NewResolver(addr, target string) *Resolver {
	return &Resolver{
		addr:   addr,
		target: target,
	}
}

func (r *Resolver) GetWANIP(ctx context.Context) (string, error) {
	m := new(dns.Msg)
	m.Id = dns.Id()
	m.RecursionDesired = true
	m.Question = []dns.Question{
		{Name: r.target + ".", Qtype: dns.TypeTXT, Qclass: dns.ClassCHAOS},
	}

	c := dns.Client{Net: "udp4"}

	resp, _, err := c.ExchangeContext(ctx, m, r.addr)
	if err != nil {
		return "", fmt.Errorf("DNS exchange failed: %w", err)
	}

	if resp == nil {
		return "", fmt.Errorf("received nil DNS response")
	}

	if len(resp.Answer) == 0 {
		return "", fmt.Errorf("no DNS answer received")
	}

	txtRecord, ok := resp.Answer[0].(*dns.TXT)
	if !ok {
		return "", fmt.Errorf("DNS answer is not a TXT record")
	}

	if len(txtRecord.Txt) == 0 {
		return "", fmt.Errorf("TXT record is empty")
	}

	ip := txtRecord.Txt[0]

	parsed := net.ParseIP(ip)
	if parsed == nil || parsed.To4() == nil {
		return "", fmt.Errorf("invalid IPv4 address format: %s", ip)
	}

	return ip, nil
}
