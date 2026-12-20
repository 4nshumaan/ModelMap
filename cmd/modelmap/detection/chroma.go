package detection

import (
	"net/http"
	"strings"
)

// Chroma answers /api/v2/heartbeat with {"nanosecond heartbeat": ...}.
func check_for_chroma_service(body []byte, header http.Header) bool {
	return strings.Contains(string(body), "nanosecond heartbeat")
}
