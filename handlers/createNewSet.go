package handlers

import "net/http"

func (h *Handler) CreateNewSet(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello World"))
}
