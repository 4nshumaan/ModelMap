package detection

import (
	"net/http"
	"strings"
)

// Jupyter answers /api with {"version": "..."} and needs no token.
// It runs on the Tornado web server, so we check that header too.
func check_for_jupyter_service(body []byte, header http.Header) bool {
	onTornado := strings.HasPrefix(header.Get("Server"), "TornadoServer")
	return onTornado && strings.Contains(string(body), "\"version\"")
}
