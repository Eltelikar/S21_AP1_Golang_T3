package web

import "net/http"

func NewRouter(handler *Handler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /game", handler.CreateSession)
	mux.HandleFunc("POST /game/{id}", handler.MakeMove)
	mux.HandleFunc("GET /{$}", showGamePage)

	return mux
}
