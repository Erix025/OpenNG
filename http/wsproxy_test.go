package http

import (
	"net/http"
	"testing"
)

func TestWebsocketUpgradeHeadersForwardPaseoSessionProtocol(t *testing.T) {
	response := http.Header{}
	response.Set("X-Paseo-Session-Protocol", "1")
	response.Set("Sec-Websocket-Protocol", "paseo")
	response.Set("Set-Cookie", "session=value")
	response.Set("X-Internal-Debug", "must-not-forward")

	got := websocketUpgradeHeaders(response)
	if got.Get("X-Paseo-Session-Protocol") != "1" {
		t.Fatalf("session protocol header = %q, want %q", got.Get("X-Paseo-Session-Protocol"), "1")
	}
	if got.Get("Sec-Websocket-Protocol") != "paseo" {
		t.Fatalf("websocket protocol header = %q, want %q", got.Get("Sec-Websocket-Protocol"), "paseo")
	}
	if got.Get("Set-Cookie") != "session=value" {
		t.Fatalf("set-cookie header = %q, want %q", got.Get("Set-Cookie"), "session=value")
	}
	if got.Get("X-Internal-Debug") != "" {
		t.Fatalf("unexpected header was forwarded: %q", got.Get("X-Internal-Debug"))
	}
}
