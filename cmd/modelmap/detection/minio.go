package detection

import (
	"net/http"
)

// MinIO puts its name in the Server header.
func check_for_minio_service(body []byte, header http.Header) bool {
	server := header.Get("Server")
	return server == "MinIO"
}

func check_for_minio_console(body []byte, header http.Header) bool {
	server := header.Get("Server")
	return server == "MinIO Console"

}
