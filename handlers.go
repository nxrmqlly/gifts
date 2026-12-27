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

func (ro *Router) handleLoginView(w http.ResponseWriter, r *http.Request) {
	ro.RenderPage(w, r, "login", "admin login", nil)
}

func (ro *Router) handleLogin(w http.ResponseWriter, r *http.Request) {
	password := r.FormValue("password")
	if !verifyPassword("", password) {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	id, err := ro.sessions.Create()
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "gifts_session",
		Value:    id,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	})

	http.Redirect(w, r, "/manage", http.StatusSeeOther)
}

func (ro *Router) handleLogout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("gifts_session")
	if err == nil {
		ro.sessions.Delete(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "gifts_session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
