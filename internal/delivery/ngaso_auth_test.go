package delivery

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Back-Seat-Boy/kumpul-be/internal/model"
	"github.com/labstack/echo/v4"
)

func TestNgasoHandoff(t *testing.T) {
	g := ngasoGrants{codes: make(map[string]ngasoGrant)}
	e := echo.New()
	verified := true
	e.POST("/issue", func(c echo.Context) error {
		c.Set(string(model.ContextKeyUser), UserInfo{ID: "player", Email: "member@example.org", EmailVerified: verified})
		c.Set(string(model.ContextKeySession), &model.Session{UserID: "player", ExpiresAt: time.Now().Add(time.Hour)})
		return g.issue(c)
	})
	e.POST("/exchange", g.exchange)
	post := func(route, body string, want int) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, route, strings.NewReader(body))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		res := httptest.NewRecorder()
		e.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s returned %d, want %d", route, res.Code, want)
		}
		return res.Body.String()
	}
	verifier := strings.Repeat("A", 43)
	digest := sha256.Sum256([]byte(verifier))
	start := `{"challenge":"` + base64.RawURLEncoding.EncodeToString(digest[:]) + `"}`
	post("/issue", `{}`, 400)
	verified = false
	post("/issue", start, 403)
	verified = true
	issue := func() string {
		var result struct{ Data struct{ Code string } }
		if err := json.Unmarshal([]byte(post("/issue", start, 200)), &result); err != nil {
			t.Fatal(err)
		}
		return result.Data.Code
	}
	redeem := func(code, token string, want int) string {
		return post("/exchange", `{"code":"`+code+`","verifier":"`+token+`"}`, want)
	}
	code := issue()
	post("/exchange", `{"code":"`+code+`","verifier":"`+verifier+`","preview":true}`, 401)
	redeem(code, "B"+verifier[1:], 401)
	if !strings.Contains(redeem(code, verifier, 200), `"id":"player"`) {
		t.Fatal("missing identity")
	}
	redeem(code, verifier, 401)
	code = issue()
	start = strings.TrimSuffix(start, "}") + `,"preview":true}`
	localCode := issue()
	redeem(localCode, verifier, 401)
	post("/exchange", `{"code":"`+localCode+`","verifier":"`+verifier+`","preview":true}`, 200)
	grant := g.codes[code]
	grant.Expires = time.Now().Add(-time.Minute)
	g.codes[code] = grant
	redeem(code, verifier, 401)
}
