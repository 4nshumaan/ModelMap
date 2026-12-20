package detection

import (
	"net/http"
	"strings"
)

// Ray's dashboard answers GET /api/version with JSON that includes
// "ray_version" (e.g. {"version":"1","ray_version":"2.9.3","ray_commit":"..."}).
// Nothing else uses that field, so it's a clean identifier.
func check_for_ray_service(body []byte, header http.Header) bool {
	return strings.Contains(string(body), "ray_version")
}
