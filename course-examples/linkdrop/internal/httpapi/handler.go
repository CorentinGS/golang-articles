// Package httpapi exposes Linkdrop over HTTP.
package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"example.com/linkdrop/internal/links"
)

type handler struct {
	svc *links.Service
}

// NewHandler routes Linkdrop's endpoints to the service.
func NewHandler(svc *links.Service) http.Handler {
	h := &handler{svc: svc}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /links", h.create)
	mux.HandleFunc("GET /links", h.list)
	return mux
}

type createRequest struct {
	URL  string `json:"url"`
	Note string `json:"note"`
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "body must be a JSON object")
		return
	}
	link, err := h.svc.Create(r.Context(), req.URL, req.Note)
	switch {
	case errors.Is(err, links.ErrInvalidURL):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, links.ErrDuplicateURL):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		log.Printf("create link: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
	default:
		writeJSON(w, http.StatusCreated, link)
	}
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	ls, err := h.svc.List(r.Context())
	if err != nil {
		log.Printf("list links: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if ls == nil {
		ls = []links.Link{} // JSON clients expect [], not null
	}
	writeJSON(w, http.StatusOK, ls)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
