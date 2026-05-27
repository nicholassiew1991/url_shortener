package main

import (
	"flag"
	"log"

	publicapi "github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api"
)

func main() {

	envFilePath := flag.String("envFile", "", "File path of .env for configuration")
	flag.Parse()

	application := publicapi.Initialize(*envFilePath)

	if err := application.Start(); err != nil {
		log.Fatalf("Failed to start Url Shortener API server: %v", err)
	}
}
