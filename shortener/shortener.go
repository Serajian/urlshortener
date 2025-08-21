package shortener

import (
	"fmt"
	"log/slog"
	"math/rand"
	"net/http"
)

const (
	shortURLLen = 4
)

var (
	baseURL string
	letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0987654321")
	urlMap  = make(map[string]string)
)

func InitBaseURL(bURL string) {
	if bURL != "" {
		return
	}
	baseURL = bURL
}

// GenerateShortURL creates a unique short URL code
func GenerateShortURL() string {
	shortURL := make([]rune, shortURLLen)
	for i := range shortURL {
		shortURL[i] = letters[rand.Intn(len(letters))]
	}
	return string(shortURL)
}

// ShortenHandler handles /shorten requests
func ShortenHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		url := r.FormValue("url")

		if url == "" {
			slog.Warn("URL is empty")
			http.Error(w, "url required", http.StatusBadRequest)
			return
		}

		shortURL := GenerateShortURL()
		urlMap[shortURL] = url
		shortedURL := baseURL + shortURL

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `click on shortedURL: <a href="%s">%s</a>`, shortedURL, shortedURL)
	}
}

// RedirectHandler handles redirection from short URL to original
func RedirectHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		shortURL := r.URL.Path[1:]
		if url, ok := urlMap[shortURL]; ok {
			slog.Info("Redirecting to: ", url)
			http.Redirect(w, r, url, http.StatusFound)
		} else {
			slog.Warn("URL not found: ", shortURL)
			http.NotFound(w, r)
		}
	}
}
