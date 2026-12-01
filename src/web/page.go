package web

import (
	_ "embed"
	"net/http"
)

//go:embed index.html
var gamePage string

func showGamePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(gamePage))
}

// это уже делал не я, страница для тестов сделана при помощи ИИ
