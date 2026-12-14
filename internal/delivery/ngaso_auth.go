package delivery

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"sync"
	"time"

	"github.com/Back-Seat-Boy/kumpul-be/internal/model"
	"github.com/labstack/echo/v4"
)

// The existing Google callback and Kumpul bearer session stay on Kumpul.
// Only a short-lived, single-use code crosses to the allowlisted Ngaso callbacks.
type ngasoGrant struct {
	UserID, Email, Challenge string
	Expires, SessionExpires  time.Time
	Preview                  bool
}

type ngasoGrants struct {
	mu    sync.Mutex
	codes map[string]ngasoGrant
}

func validNgasoToken(s string) bool {
	b, err := base64.RawURLEncoding.Strict().DecodeString(s)
	return len(s) == 43 && err == nil && len(b) == 32
}

func (g *ngasoGrants) issue(c echo.Context) error {
	var req struct {
		Challenge string `json:"challenge"`
		Preview   bool   `json:"preview"`
	}
	if c.Bind(&req) != nil || !validNgasoToken(req.Challenge) {
		return echo.ErrBadRequest
	}
	user, ok := c.Get(string(model.ContextKeyUser)).(UserInfo)
	session, _ := c.Get(string(model.ContextKeySession)).(*model.Session)
	now := time.Now()
	if !ok || !user.EmailVerified || user.ID == "" || session == nil || session.UserID != user.ID || !session.ExpiresAt.After(now) {
		return echo.ErrForbidden
	}
	var nonce [32]byte
	rand.Read(nonce[:])
	code := base64.RawURLEncoding.EncodeToString(nonce[:])
	g.mu.Lock()
	for key, grant := range g.codes {
		if !grant.Expires.After(now) {
			delete(g.codes, key)
		}
	}
	if len(g.codes) >= 4096 {
		g.mu.Unlock()
		return echo.ErrTooManyRequests
	}
	g.codes[code] = ngasoGrant{
		UserID: user.ID, Email: user.Email, Challenge: req.Challenge, Preview: req.Preview,
		Expires: now.Add(time.Minute), SessionExpires: session.ExpiresAt,
	}
	g.mu.Unlock()
	c.Response().Header().Set("Cache-Control", "no-store")
	return c.JSON(http.StatusOK, successResponse("Ngaso sign-in", map[string]string{"code": code}))
}

func (g *ngasoGrants) exchange(c echo.Context) error {
	var req struct {
		Code     string `json:"code"`
		Verifier string `json:"verifier"`
		Preview  bool   `json:"preview"`
	}
	if c.Bind(&req) != nil || !validNgasoToken(req.Code) || !validNgasoToken(req.Verifier) {
		return echo.ErrBadRequest
	}
	sum := sha256.Sum256([]byte(req.Verifier))
	g.mu.Lock()
	grant, ok := g.codes[req.Code]
	if ok && grant.Preview == req.Preview && grant.Challenge == base64.RawURLEncoding.EncodeToString(sum[:]) {
		delete(g.codes, req.Code)
	} else {
		ok = false
	}
	g.mu.Unlock()
	now := time.Now()
	if !ok || !grant.Expires.After(now) || !grant.SessionExpires.After(now) {
		return echo.ErrUnauthorized
	}
	c.Response().Header().Set("Cache-Control", "no-store")
	return c.JSON(http.StatusOK, successResponse("Ngaso account", map[string]any{
		"id": grant.UserID, "email": grant.Email, "email_verified": true, "expires": grant.SessionExpires.UnixMilli(),
	}))
}
