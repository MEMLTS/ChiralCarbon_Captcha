package main

import (
	"log"
	"net/http"
	"os"

	"chiralcarboncaptcha/internal/captcha"
	"chiralcarboncaptcha/internal/httpapi"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "9999"
	}
	service, err := captcha.NewService()
	if err != nil {
		log.Fatalf("init captcha service: %v", err)
	}
	mux := http.NewServeMux()
	httpapi.NewHandler(service).Register(mux)
	addr := ":" + port
	log.Printf("chiral-carbon-captcha listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
