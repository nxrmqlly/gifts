package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/nxrmqlly/gifts/store"
)

func generatePublicID() (string, error) {
	const digits = 8

	n, err := rand.Int(rand.Reader, big.NewInt(100_000_000))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%0*d", digits, n.Int64()), nil
}

func (ro *Router) handleHome(w http.ResponseWriter, r *http.Request) {
	site := os.Getenv("SITE_NAME")
	if site == "" {
		site = "gifts."
	}
	ro.RenderPage(w, r, "home", "gifts!", site)
}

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
	if !verifyPassword(os.Getenv("ADMIN_PASSWORD_HASH"), password) {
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
		Secure:   false,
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
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (ro *Router) handleNewView(w http.ResponseWriter, r *http.Request) {
	ro.RenderPage(w, r, "new", "new gift", nil)
}

func (ro *Router) handleNewPost(w http.ResponseWriter, r *http.Request) {
	message := strings.TrimSpace(r.FormValue("message"))
	secret := strings.TrimSpace(r.FormValue("secret"))
	maxViewsRaw := strings.TrimSpace(r.FormValue("max_views"))

	if message == "" {
		http.Error(w, "message is required", http.StatusBadRequest)
		return
	}
	var maxViews *int32

	if maxViewsRaw != "" {
		n, err := strconv.ParseInt(maxViewsRaw, 10, 32)
		if err != nil || n <= 0 {
			http.Error(w, "invalid max_views", http.StatusBadRequest)
			return
		}

		v := int32(n)
		maxViews = &v
	}

	id, err := generatePublicID()
	if err != nil {
		http.Error(w, "could not generate ID", http.StatusInternalServerError)
		return
	}

	_, err = ro.queries.CreateGift(r.Context(), store.CreateGiftParams{
		PublicID:   id,
		Message:    message,
		SecretText: &secret,
		MaxViews:   maxViews,
	})
	if err != nil {
		log.Println(err)
		http.Error(w, "could not create gift", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/manage", http.StatusSeeOther)
}

type managePageData struct {
	Gifts []store.Gift
}

func (ro *Router) handleManageView(w http.ResponseWriter, r *http.Request) {
	gs, err := ro.queries.ListGifts(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, "could not load gifts", http.StatusInternalServerError)
		return
	}
	ro.RenderPage(w, r, "manage", "manage gifts", managePageData{Gifts: gs})
}

func (ro *Router) handleManageEditView(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	gift, err := ro.queries.GetGiftByID(r.Context(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	ro.RenderPage(w, r, "edit", "edit gift", gift)
}

func (ro *Router) handleManageEdit(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	message := strings.TrimSpace(r.FormValue("message"))
	secret := strings.TrimSpace(r.FormValue("secret"))
	maxViewsRaw := strings.TrimSpace(r.FormValue("max_views"))

	if message == "" {
		http.Error(w, "message is required", http.StatusBadRequest)
		return
	}

	var secretPtr *string
	if secret != "" {
		secretPtr = &secret
	}

	var maxViews *int32
	if maxViewsRaw != "" {
		n, err := strconv.ParseInt(maxViewsRaw, 10, 32)
		if err != nil || n <= 0 {
			http.Error(w, "invalid max views", http.StatusBadRequest)
			return
		}
		v := int32(n)
		maxViews = &v
	}

	_, err = ro.queries.UpdateGift(r.Context(), store.UpdateGiftParams{
		ID:         id,
		Message:    message,
		SecretText: secretPtr,
		MaxViews:   maxViews,
		Disabled:   r.FormValue("disabled") == "on",
	})
	if err != nil {
		http.Error(w, "could not update gift", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/manage", http.StatusSeeOther)
}

func (ro *Router) handleManageDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid gift ID", http.StatusBadRequest)
		return
	}

	if err := ro.queries.DeleteGift(r.Context(), id); err != nil {
		http.Error(w, "could not delete gift", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/manage", http.StatusSeeOther)
}
