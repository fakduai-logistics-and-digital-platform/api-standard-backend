package services_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fdlp-standard-api/internal/handler"
	"fdlp-standard-api/internal/services"
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
)

func TestWebSocketOrigin(t *testing.T) {
	e := echo.New()
	h := handler.NewWebsocketHandler(services.NewWebSocketService(), websocket.Upgrader{})
	e.GET("/ws", h.WebSocketInit)
	srv := httptest.NewServer(e)
	defer srv.Close()
	for _, tc := range []struct {
		name    string
		origins []string
		allowed bool
	}{
		{"native", nil, true},
		{"same", []string{srv.URL}, true},
		{"frontend", []string{"http://localhost:5173"}, true},
		{"foreign", []string{"https://other.example"}, false},
		{"spoofed", []string{"http://localhost:5173.example.com"}, false},
		{"null", []string{"null"}, false},
		{"duplicate", []string{srv.URL, "https://other.example"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			headers := http.Header{}
			for _, o := range tc.origins {
				headers.Add("Origin", o)
			}
			conn, resp, err := websocket.DefaultDialer.DialContext(t.Context(), "ws"+strings.TrimPrefix(srv.URL, "http")+"/ws", headers)
			if conn != nil {
				defer conn.Close()
			}
			if resp != nil {
				defer resp.Body.Close()
			}
			if tc.allowed {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || resp == nil || resp.StatusCode != http.StatusForbidden {
				t.Fatalf("expected 403, got %v (%v)", resp, err)
			}
		})
	}
}
