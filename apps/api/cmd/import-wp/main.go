// import-wp copies all stories and photos of the old WordPress site into the CMS.
//
//	docker compose exec api /app/import-wp                 everything (safe to run again)
//	docker compose exec api /app/import-wp -limit 100      only the newest 100, as a trial
//	docker compose exec api /app/import-wp -key            a key for the WordPress plugin (deploy/wordpress-plugin), valid 14 days
//	... -ip 1.2.3.4   read the old site from this server after the domain has moved
package main

import (
	"context"
	"crypto/tls"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sabbir073/notun-chitro/apps/api/internal/config"
	"github.com/sabbir073/notun-chitro/apps/api/internal/db"
	"github.com/sabbir073/notun-chitro/apps/api/internal/media"
	"github.com/sabbir073/notun-chitro/apps/api/internal/wpimport"
)

func main() {
	site := flag.String("site", "https://ajkeralokitosokal.com", "address of the WordPress site")
	ip := flag.String("ip", "", "IP address of the old server, once the domain points to the new one")
	workers := flag.Int("workers", 4, "how many stories to copy at the same time")
	limit := flag.Int("limit", 0, "only the newest N stories (0 = all)")
	key := flag.Bool("key", false, "print a new key for the WordPress plugin; older keys stop working")
	revoke := flag.Bool("revoke", false, "cancel the plugin key")
	flag.Parse()
	cfg := config.Load()
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	must(err)
	must(db.Migrate(ctx, pool))
	if *key || *revoke {
		k, err := wpimport.NewKey(ctx, pool, *key)
		must(err)
		fmt.Println(k)
		return
	}
	store, err := media.NewStore(cfg.MinioEndpoint, cfg.MinioAccessKey, cfg.MinioSecretKey, cfg.MinioBucket, cfg.MinioUseSSL)
	must(err)

	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConnsPerHost = *workers
	if *ip != "" {
		u, err := url.Parse(*site)
		must(err)
		dialer := &net.Dialer{Timeout: 20 * time.Second}
		tr.Proxy = nil
		tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, _ := net.SplitHostPort(addr)
			if host == u.Hostname() || host == "www."+u.Hostname() {
				addr = net.JoinHostPort(*ip, port)
			}
			return dialer.DialContext(ctx, network, addr)
		}
		tr.TLSClientConfig = &tls.Config{ServerName: u.Hostname()}
	}
	im := &wpimport.Importer{Site: *site, DB: pool, Media: store, Workers: max(1, *workers), Limit: *limit,
		HTTP: &http.Client{Timeout: 2 * time.Minute, Transport: tr}}
	must(im.Run(ctx))
}

func must(err error) {
	if err != nil {
		slog.Error("import", "err", err)
		os.Exit(1)
	}
}
