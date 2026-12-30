package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"basekarya-backend/internal/bootstrap"
	"basekarya-backend/internal/middleware"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

const gatewayAddr = "172.18.0.5:40000"

// The gateway sets X-Real-IP, and passes any X-Forwarded-For of the client through unchanged.
func TestRouter_RealIP(t *testing.T) {
	tests := []struct {
		name         string
		peer         string
		realIP       string
		forwardedFor string
		want         string
	}{
		{"client behind the gateway", gatewayAddr, "203.0.113.7", "", "203.0.113.7"},
		{"forged X-Forwarded-For is ignored", gatewayAddr, "203.0.113.7", "198.51.100.1", "203.0.113.7"},
		{"forged X-Real-IP from a public peer is ignored", "203.0.113.7:40000", "198.51.100.1", "", "203.0.113.7"},
		{"no gateway", "127.0.0.1:40000", "", "", "127.0.0.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newRouter(&bootstrap.Container{}).app
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tt.peer
			if tt.realIP != "" {
				req.Header.Set(echo.HeaderXRealIP, tt.realIP)
			}
			if tt.forwardedFor != "" {
				req.Header.Set(echo.HeaderXForwardedFor, tt.forwardedFor)
			}

			assert.Equal(t, tt.want, app.NewContext(req, httptest.NewRecorder()).RealIP())
		})
	}
}

func TestRouter_RateLimitIsPerClient(t *testing.T) {
	app := newRouter(&bootstrap.Container{}).app
	app.GET("/limited", func(c echo.Context) error { return c.NoContent(http.StatusOK) },
		middleware.NewRateLimiterMiddleware().Init())
	call := func(client, forged string) int {
		req := httptest.NewRequest(http.MethodGet, "/limited", nil)
		req.RemoteAddr = gatewayAddr
		req.Header.Set(echo.HeaderXRealIP, client)
		req.Header.Set(echo.HeaderXForwardedFor, forged)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		return rec.Code
	}

	for _, forged := range []string{"1.1.1.1", "1.1.1.2", "1.1.1.3", "1.1.1.4", "1.1.1.5"} {
		assert.Equal(t, http.StatusOK, call("203.0.113.7", forged))
	}
	assert.Equal(t, http.StatusTooManyRequests, call("203.0.113.7", "1.1.1.6"), "a forged header does not reset the limit")
	assert.Equal(t, http.StatusOK, call("203.0.113.8", "1.1.1.1"), "another client has its own limit")
}
