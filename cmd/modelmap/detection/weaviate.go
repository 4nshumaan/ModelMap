package detection

import (
	"net/http"
	"strings"
)

// Weaviate answers /v1/meta with JSON that lists its "modules" and its
// "version". Requiring both together is a reliable fingerprint.
func check_for_weaviate_service(body []byte, header http.Header) bool {
	text := string(body)
	return strings.Contains(text, "\"modules\"") && strings.Contains(text, "\"version\"")
}
