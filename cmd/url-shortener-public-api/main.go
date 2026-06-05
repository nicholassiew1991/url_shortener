package main

import (
	"flag"

	publicapi "github.com/nicholassiew1991/url-shortener/internal/url-shortener-public-api"
)

func main() {

	envFilePath := flag.String("envFile", "", "File path of .env for configuration")
	flag.Parse()

	application := publicapi.Initialize(*envFilePath)
	application.Start()
}
