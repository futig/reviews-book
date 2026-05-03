package handler

import (
	"encoding/json"
	"net/http"

	"github.com/futig/guestbook/internal/repository"
)

type Handler struct {
	repo      *repository.Repository
	version   string
	replicaID string
}

func New(repo *repository.Repository, version, replicaID string) *Handler {
	return &Handler{
		repo:      repo,
		version:   version,
		replicaID: replicaID,
	}
}

func (h *Handler) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/messages", h.messages)
	mux.HandleFunc("/api/version", h.versionInfo)
	return corsMiddleware(mux)
}

func (h *Handler) messages(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getMessages(w, r)
	case http.MethodPost:
		h.postMessage(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) getMessages(w http.ResponseWriter, r *http.Request) {
	msgs, err := h.repo.ListMessages(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse(err))
		return
	}
	writeJSON(w, http.StatusOK, msgs)
}

func (h *Handler) postMessage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Author  string `json:"author"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse(err))
		return
	}
	if req.Author == "" || req.Message == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "author and message are required"})
		return
	}

	msg, err := h.repo.AddMessage(r.Context(), req.Author, req.Message)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse(err))
		return
	}
	writeJSON(w, http.StatusCreated, msg)
}

func (h *Handler) versionInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"version":    h.version,
		"replica_id": h.replicaID,
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func errorResponse(err error) map[string]string {
	return map[string]string{"error": err.Error()}
}
