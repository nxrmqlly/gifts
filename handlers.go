package main

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
)

type giftPageData struct {
	PubID         string
	Message       string
	Secret        string
	ShowSecret    bool
	IsSecretThere bool
}

func (ro *Router) handleGiftView(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	g, err := ro.queries.GetGift(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	ro.RenderPage(w, r, "gift", "you've been gifted!", giftPageData{
		PubID:         g.PublicID,
		Message:       g.Message,
		IsSecretThere: g.SecretText != nil,
	})
}

func (ro *Router) handleGiftReveal(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	g, err := ro.queries.RevealGift(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "gift unavailable or already exhausted", http.StatusGone)
			return
		}

		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	ro.RenderPage(w, r, "gift", "you've been gifted!", giftPageData{
		PubID:         g.PublicID,
		Message:       g.Message,
		Secret:        *g.SecretText,
		ShowSecret:    true,
		IsSecretThere: true,
	})
}
