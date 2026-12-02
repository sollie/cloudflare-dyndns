package dns

import (
	"context"
	"net"
	"testing"
	"time"

	mdns "github.com/miekg/dns"
)

func startTestDNSServer(t *testing.T, handler mdns.HandlerFunc) string {
	t.Helper()

	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen udp4: %v", err)
	}

	started := make(chan struct{})
	srv := &mdns.Server{
		PacketConn:        pc,
		Handler:           handler,
		NotifyStartedFunc: func() { close(started) },
	}

	go func() {
		_ = srv.ActivateAndServe()
	}()

	<-started
	t.Cleanup(func() {
		_ = srv.Shutdown()
	})

	return pc.LocalAddr().String()
}

func TestResolverGetWANIP(t *testing.T) {
	t.Run("returns valid IPv4 from CHAOS TXT answer", func(t *testing.T) {
		addr := startTestDNSServer(t, func(w mdns.ResponseWriter, r *mdns.Msg) {
			resp := new(mdns.Msg)
			resp.SetReply(r)
			resp.Answer = []mdns.RR{
				&mdns.TXT{
					Hdr: mdns.RR_Header{
						Name:   r.Question[0].Name,
						Rrtype: mdns.TypeTXT,
						Class:  mdns.ClassCHAOS,
						Ttl:    0,
					},
					Txt: []string{"203.0.113.42"},
				},
			}
			_ = w.WriteMsg(resp)
		})

		resolver := NewResolver(addr, "whoami.cloudflare")
		got, err := resolver.GetWANIP(context.Background())
		if err != nil {
			t.Fatalf("GetWANIP() unexpected error: %v", err)
		}
		if got != "203.0.113.42" {
			t.Fatalf("GetWANIP() = %q, want %q", got, "203.0.113.42")
		}
	})

	t.Run("errors on empty answer", func(t *testing.T) {
		addr := startTestDNSServer(t, func(w mdns.ResponseWriter, r *mdns.Msg) {
			resp := new(mdns.Msg)
			resp.SetReply(r)
			_ = w.WriteMsg(resp)
		})

		resolver := NewResolver(addr, "whoami.cloudflare")
		if _, err := resolver.GetWANIP(context.Background()); err == nil {
			t.Fatal("GetWANIP() expected error for empty answer, got nil")
		}
	})

	t.Run("errors on non-TXT answer", func(t *testing.T) {
		addr := startTestDNSServer(t, func(w mdns.ResponseWriter, r *mdns.Msg) {
			resp := new(mdns.Msg)
			resp.SetReply(r)
			resp.Answer = []mdns.RR{
				&mdns.A{
					Hdr: mdns.RR_Header{
						Name:   r.Question[0].Name,
						Rrtype: mdns.TypeA,
						Class:  mdns.ClassINET,
					},
					A: net.ParseIP("203.0.113.42"),
				},
			}
			_ = w.WriteMsg(resp)
		})

		resolver := NewResolver(addr, "whoami.cloudflare")
		if _, err := resolver.GetWANIP(context.Background()); err == nil {
			t.Fatal("GetWANIP() expected error for non-TXT answer, got nil")
		}
	})

	t.Run("errors on invalid IP in TXT", func(t *testing.T) {
		addr := startTestDNSServer(t, func(w mdns.ResponseWriter, r *mdns.Msg) {
			resp := new(mdns.Msg)
			resp.SetReply(r)
			resp.Answer = []mdns.RR{
				&mdns.TXT{
					Hdr: mdns.RR_Header{
						Name:   r.Question[0].Name,
						Rrtype: mdns.TypeTXT,
						Class:  mdns.ClassCHAOS,
					},
					Txt: []string{"not-an-ip"},
				},
			}
			_ = w.WriteMsg(resp)
		})

		resolver := NewResolver(addr, "whoami.cloudflare")
		if _, err := resolver.GetWANIP(context.Background()); err == nil {
			t.Fatal("GetWANIP() expected error for invalid IP, got nil")
		}
	})

	t.Run("errors on empty TXT strings", func(t *testing.T) {
		addr := startTestDNSServer(t, func(w mdns.ResponseWriter, r *mdns.Msg) {
			resp := new(mdns.Msg)
			resp.SetReply(r)
			resp.Answer = []mdns.RR{
				&mdns.TXT{
					Hdr: mdns.RR_Header{
						Name:   r.Question[0].Name,
						Rrtype: mdns.TypeTXT,
						Class:  mdns.ClassCHAOS,
					},
					Txt: nil,
				},
			}
			_ = w.WriteMsg(resp)
		})

		resolver := NewResolver(addr, "whoami.cloudflare")
		if _, err := resolver.GetWANIP(context.Background()); err == nil {
			t.Fatal("GetWANIP() expected error for empty TXT record, got nil")
		}
	})

	t.Run("errors on IPv6 address in TXT", func(t *testing.T) {
		addr := startTestDNSServer(t, func(w mdns.ResponseWriter, r *mdns.Msg) {
			resp := new(mdns.Msg)
			resp.SetReply(r)
			resp.Answer = []mdns.RR{
				&mdns.TXT{
					Hdr: mdns.RR_Header{
						Name:   r.Question[0].Name,
						Rrtype: mdns.TypeTXT,
						Class:  mdns.ClassCHAOS,
					},
					Txt: []string{"2001:db8::1"},
				},
			}
			_ = w.WriteMsg(resp)
		})

		resolver := NewResolver(addr, "whoami.cloudflare")
		if _, err := resolver.GetWANIP(context.Background()); err == nil {
			t.Fatal("GetWANIP() expected error for IPv6 address, got nil")
		}
	})

	t.Run("honors context deadline", func(t *testing.T) {
		addr := startTestDNSServer(t, func(w mdns.ResponseWriter, r *mdns.Msg) {
			time.Sleep(250 * time.Millisecond)
		})

		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
		defer cancel()

		resolver := NewResolver(addr, "whoami.cloudflare")
		if _, err := resolver.GetWANIP(ctx); err == nil {
			t.Fatal("GetWANIP() expected timeout error, got nil")
		}
	})
}
