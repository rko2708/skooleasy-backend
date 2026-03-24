package health

import "net/http"

type Handler struct{}

func NewHandler() Handler {
	return Handler{}
}

func (h Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
