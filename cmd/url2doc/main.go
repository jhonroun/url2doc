package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"git.lemtech.ru/rusernam/url2doc/internal/app"
	"git.lemtech.ru/rusernam/url2doc/internal/config"
	"git.lemtech.ru/rusernam/url2doc/internal/renderservice"
	"git.lemtech.ru/rusernam/url2doc/internal/version"
)

func main() {
	cfg, err := config.Parse(os.Args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		log.Fatalf("config error: %v", err)
	}
	if cfg.ShowVersion {
		fmt.Printf("url2doc %s\n", version.Version)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg.AutoRenderService {
		stopRender, err := renderservice.EnsureLocal(ctx, cfg.RenderEndpoint, cfg.RenderTimeout)
		if err != nil {
			log.Fatalf("render service error: %v", err)
		}
		defer stopRender()
	}

	if err := app.Run(ctx, cfg); err != nil {
		if errors.Is(err, context.Canceled) {
			log.Printf("interrupted")
			return
		}
		log.Fatalf("run error: %v", err)
	}
}
