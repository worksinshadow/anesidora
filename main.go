package main

import (
	"embed"
	"log"

	"anesidora-go/src/api"
	"anesidora-go/src/app"
	"anesidora-go/src/web"

	"github.com/RyannKim327/constellation"
	"github.com/joho/godotenv"
)

//go:embed all:static
var StaticFS embed.FS

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found; using system environment variables")
	}

	application, err := app.New()
	if err != nil {
		log.Fatalf("Anesidora failed to start: %v", err)
	}

	constellation.SetErrorPages(web.ErrorPages(application))
	for _, endpoint := range web.Endpoints(application) {
		constellation.AddEndpoint(endpoint)
	}
	for _, endpoint := range api.Endpoints(application) {
		constellation.AddEndpoint(endpoint)
	}

	css, err := StaticFS.ReadFile("static/styles.css")
	if err != nil {
		log.Fatalf("read stylesheet: %v", err)
	}
	logo, err := StaticFS.ReadFile("static/logo.svg")
	if err != nil {
		log.Fatalf("read logo: %v", err)
	}

	if !application.TG.Ready() {
		log.Println("Warning: TELEGRAM_BOT_TOKEN / TELEGRAM_CHAT_ID not set; uploads will be disabled")
	}

	constellation.SetStaticDir("static/")

	constellation.StartServer(css, logo)
}
