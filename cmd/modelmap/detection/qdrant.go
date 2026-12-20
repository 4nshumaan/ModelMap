package detection

import (
	"net/http"
	"strings"
)

func check_for_qdrant_service(body []byte, header http.Header) bool {
	//fmt.Printf("Response body: %s\n", string(body))
	return strings.Contains(strings.ToLower(string(body)), "qdrant")
}
