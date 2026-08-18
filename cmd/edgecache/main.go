package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Bz-Lxt/edgecache/config"
	"github.com/Bz-Lxt/edgecache/engine"
	"github.com/Bz-Lxt/edgecache/httpapi"
)

func main() {
	var (
		dir    = flag.String("data", "data", "data directory")
		addr   = flag.String("addr", ":8080", "listen address")
		web    = flag.String("web", "web", "static ui directory or embedded assets")
		origin = flag.String("origin", "", "origin source directory to simulate CDN fallback")
		l1cap  = flag.Int("l1cap", 1024, "L1 memory capacity in entries")
	)
	flag.Parse()
	cfg, err := config.Normalize(config.FromEnv(config.Config{
		Dir: *dir, Addr: *addr, Web: *web, Origin: *origin, L1Cap: *l1cap,
	}))
	if err != nil {
		log.Fatal(err)
	}
	eng, err := engine.Open(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer eng.Close()
	srv := httpapi.New(eng, cfg.Addr, cfg.Web)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()
	log.Printf("edgecache listen %s data=%s origin=%s", cfg.Addr, cfg.Dir, cfg.Origin)
	if err := srv.ListenAndServe(); err != nil {
		log.Print(err)
	}
}
