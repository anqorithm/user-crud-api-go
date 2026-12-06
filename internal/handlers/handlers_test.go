package handlers

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"user-crud-api-go/internal/config"
)

func setup(t *testing.T) (*fiber.App, *Handlers) {
	h := New(nil, nil, &config.Config{JWTSecret: "test", JWTExpiration: 1, RefreshExp: 1})
	app := fiber.New()
	h.Routes(app)
	return app, h
}

func status(t *testing.T, app *fiber.App, method, path, auth, body string) int {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	resp, err := app.Test(req, int(time.Second/time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode
}

func TestProtectedRoutesNeedAccessToken(t *testing.T) {
	app, h := setup(t)
	refresh, _ := h.generateRefreshToken(uuid.New(), "a@b.c")
	for _, auth := range []string{"", "Bearer", "Bearer garbage", "Basic x", "Bearer " + refresh} {
		for _, path := range []string{"/api/v1/users/", "/api/v1/tasks/"} {
			if got := status(t, app, "GET", path, auth, ""); got != 401 {
				t.Errorf("GET %s with %q: got %d, want 401", path, auth, got)
			}
		}
	}
}

func TestUserWritesAreOwnerOnly(t *testing.T) {
	app, h := setup(t)
	access, _ := h.generateToken(uuid.New(), "a@b.c")
	other := "/api/v1/users/" + uuid.NewString()
	// lowercase scheme must pass the middleware and reach the owner check
	for _, auth := range []string{"Bearer " + access, "bearer " + access} {
		if got := status(t, app, "PATCH", other, auth, `{"name":"x"}`); got != 403 {
			t.Errorf("PATCH other user with %q: got %d, want 403", auth[:6], got)
		}
		if got := status(t, app, "DELETE", other, auth, ""); got != 403 {
			t.Errorf("DELETE other user: got %d, want 403", got)
		}
	}
}

func TestRefreshRejectsAccessToken(t *testing.T) {
	app, h := setup(t)
	access, _ := h.generateToken(uuid.New(), "a@b.c")
	if got := status(t, app, "POST", "/api/v1/auth/refresh", "", `{"refresh_token":"`+access+`"}`); got != 401 {
		t.Errorf("refresh with access token: got %d, want 401", got)
	}
	refresh, _ := h.generateRefreshToken(uuid.New(), "a@b.c")
	if got := status(t, app, "POST", "/api/v1/auth/refresh", "", `{"refresh_token":"`+refresh+`"}`); got != 200 {
		t.Errorf("refresh with refresh token: got %d, want 200", got)
	}
}
