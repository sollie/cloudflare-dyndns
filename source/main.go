package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/sollie/cloudflare-dyndns/cloudflare"
	"github.com/sollie/cloudflare-dyndns/dns"
	"github.com/sollie/cloudflare-dyndns/updater"
)

var (
	version = "GIT"
	commit  = "none"
	date    = "unknown"
)

func main() {
	showVersion := flag.Bool("version", false, "print version information and exit")
	flag.Parse()
	if *showVersion {
		fmt.Printf("cloudflare-dyndns %s (commit %s, built %s)\n", version, commit, date)
		return
	}

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelWarn,
	})))

	cfg, err := LoadConfig(os.Getenv)
	if err != nil {
		slog.Error(fmt.Sprintf("Configuration failed: %v", err))
		os.Exit(1)
	}

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: false,
		Level:     cfg.LogLevel,
	})))

	slog.Info(os.Args[0] + " version " + version)

	resolver := dns.NewResolver("1.1.1.1:53", "whoami.cloudflare")
	wanCtx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	wanIP, err := resolver.GetWANIP(wanCtx)
	cancel()
	if err != nil {
		slog.Error(fmt.Sprintf("Failed to get WAN IP: %v", err))
		os.Exit(1)
	}
	slog.Info("WAN IP: " + wanIP)

	cfClient, err := cloudflare.NewClient(cfg.Token)
	if err != nil {
		slog.Error(fmt.Sprintf("Failed to initialize Cloudflare client: %v", err))
		os.Exit(1)
	}

	syncer := updater.NewSyncer(cfClient, cfg.Timeout, cfg.TTL)
	if err := syncer.Sync(context.Background(), cfg.Zones, wanIP); err != nil {
		os.Exit(1)
	}
}
