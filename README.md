# 📦 urlshortener - Simple URL Shortener in Go

A lightweight and practical package written in Go to shorten URLs and redirect users to the original ones.  
Perfect for learning how to build web services in Go and a great starting point for tools like Bitly.

---

## 🎯 Why use this project?

- Convert long URLs into short random codes
- Redirect users from short links to original URLs
- Learn how to build web services using `net/http` in Go
- Reusable as a module in other Go projects
- A great base for extending to use databases, REST APIs, etc.

---

## 🚀 Installation

```bash
go get github.com/Serajian/urlshortener
```

## 🚀 Usage Example

```go
package main

import (
	"log/slog"
	"net/http"

	"github.com/Serajian/urlshortener/shortener"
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

```

## 🌐 How to test

Run your server:

```bash
go run main.go
```

In your browser, open:

```bash
http://localhost:8080/shorten?url=https://www.google.com
```

You should see a response like:

```bash
click on shortedURL: FqwG
```

Click the generated short link and it will redirect you to https://www.google.com.

---

## 🤝 Contributing

Feel free to contribute by opening pull requests to help improve and extend this project.  
Your contributions are always welcome!
