package main

import (
	"log/slog"
	"net/http"

	"github.com/Serajian/urlshortener.git/shortener"
)

const (
	baseURL = "http://localhost:8080/"
)

func main() {
	shortener.InitBaseURL(baseURL)
	http.HandleFunc("/", shortener.RedirectHandler())
	http.HandleFunc("/shorten", shortener.ShortenHandler())

	slog.Info("Starting server at :8080")
	if err := http.ListenAndServe("localhost:8080", nil); err != nil {
		slog.Error(err.Error())
	}
}
