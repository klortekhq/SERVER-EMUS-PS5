package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/klortekhq/server-emus-ps5/internal/catalog"
	"github.com/klortekhq/server-emus-ps5/internal/config"
	"github.com/klortekhq/server-emus-ps5/internal/discovery"
	"github.com/klortekhq/server-emus-ps5/internal/httpapi"
	setupwizard "github.com/klortekhq/server-emus-ps5/internal/setup"
	"github.com/klortekhq/server-emus-ps5/internal/systems"
)

func main() {
	configPath := flag.String("config", "config.json", "path to JSON configuration")
	autoRoot := flag.String("auto-root", "", "auto-discover console subfolders under this ROM root (read-only)")
	listenOverride := flag.String("listen", "", "override listen address (e.g. 0.0.0.0:8788)")
	savesDirOverride := flag.String("saves-dir", "", "enable save sync endpoint backed by this directory")
	discoveryPortOverride := flag.Int("discovery-port", 0, "UDP LAN discovery port (0 disables)")
	rescan := flag.Duration("rescan", 5*time.Minute, "catalog rescan interval; 0 disables automatic rescans")
	setupMode := flag.Bool("setup", false, "interactive bilingual configuration wizard")
	healthcheck := flag.String("healthcheck", "", "probe URL and exit 0 if HTTP 200")
	flag.Parse()

	if *healthcheck != "" {
		client := &http.Client{Timeout: 3 * time.Second}
		resp, err := client.Get(*healthcheck)
		if err != nil {
			os.Exit(1)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		return
	}

	if *setupMode {
		if err := setupwizard.Run(os.Stdin, os.Stdout, *configPath); err != nil {
			log.Fatalf("setup: %v", err)
		}
		return
	}

	var (
		cfg        config.Config
		managedCfg string
		err        error
	)
	if *autoRoot != "" {
		libs, discoverErr := systems.AutoDiscoverLibraries(*autoRoot)
		if discoverErr != nil {
			log.Fatalf("auto-root: %v", discoverErr)
		}
		cfg = config.Config{
			Listen:        "0.0.0.0:8787",
			SavesDir:      *savesDirOverride,
			DiscoveryPort: *discoveryPortOverride,
			Libraries:     libs,
		}
		if *listenOverride != "" {
			cfg.Listen = *listenOverride
		}
		cfg, err = config.Normalize(cfg)
		if err != nil {
			log.Fatalf("config: %v", err)
		}
	} else {
		cfg, err = config.Load(*configPath)
		if err != nil {
			log.Fatalf("config: %v", err)
		}
		if *listenOverride != "" {
			cfg.Listen = *listenOverride
		}
		if *savesDirOverride != "" {
			cfg.SavesDir = *savesDirOverride
		}
		if *discoveryPortOverride > 0 {
			cfg.DiscoveryPort = *discoveryPortOverride
		}
		cfg, err = config.Normalize(cfg)
		if err != nil {
			log.Fatalf("config: %v", err)
		}
		managedCfg = *configPath
	}

	cat, err := catalog.New(cfg)
	if err != nil {
		log.Fatalf("catalog: %v", err)
	}

	api := httpapi.NewManaged(cat, cfg, managedCfg)
	server := &http.Server{
		Addr:              cfg.Listen,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	listener, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		log.Fatalf("listen %s: %v", cfg.Listen, err)
	}
	log.Printf("SERVER-EMUS-PS5 listening on http://%s", listener.Addr())
	totalFiles := 0
	for _, stat := range cat.Systems() {
		log.Printf("system=%s files=%d", stat.System, stat.Files)
		totalFiles += stat.Files
	}
	log.Printf("total_games=%d saves_sync=%t discovery_port=%d", totalFiles, cfg.SavesDir != "", cfg.DiscoveryPort)

	discCtx, discCancel := context.WithCancel(context.Background())
	if cfg.DiscoveryPort > 0 {
		addr := fmt.Sprintf("0.0.0.0:%d", cfg.DiscoveryPort)
		if pconn, err := net.ListenPacket("udp4", addr); err != nil {
			log.Printf("discovery disabled (%s): %v", addr, err)
		} else {
			httpPort := discovery.ParseHTTPPort(cfg.Listen)
			go func() {
				if err := discovery.Serve(discCtx, pconn, func() discovery.Beacon {
					stats := cat.Systems()
					games := 0
					for _, st := range stats {
						games += st.Files
					}
					return discovery.Beacon{
						Service:      "SERVER-EMUS-PS5",
						API:          "v1",
						HTTPPort:     httpPort,
						Systems:      len(stats),
						Games:        games,
						AuthRequired: cfg.Token != "",
						Capabilities: map[string]bool{
							"byte_ranges": true,
							"shelf_tsv":   true,
							"covers":      true,
							"save_sync":   cfg.SavesDir != "",
						},
					}
				}); err != nil {
					log.Printf("discovery error: %v", err)
				}
			}()
		}
	}

	stopRescan := make(chan struct{})
	if *rescan > 0 {
		go func() {
			ticker := time.NewTicker(*rescan)
			defer ticker.Stop()
			for {
				select {
				case <-ticker.C:
					if err := cat.Rebuild(); err != nil {
						log.Printf("catalog rescan failed: %v", err)
					}
				case <-stopRescan:
					return
				}
			}
		}()
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- server.Serve(listener)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		log.Printf("shutdown signal: %s", sig)
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}

	discCancel()
	close(stopRescan)
	ctx, cancel := context.WithTimeout(context.Background(), 10 * time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "shutdown: %v\n", err)
	}
}
