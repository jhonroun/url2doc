package main

import (
	"context"
	"log"
	"os"

	"git.lemtech.ru/rusernam/url2doc/internal/app"
	"git.lemtech.ru/rusernam/url2doc/internal/config"
)

func main() {
	cfg, err := config.Parse(os.Args[1:])
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	if err := app.Run(context.Background(), cfg); err != nil {
		log.Fatalf("run error: %v", err)
	}
}
