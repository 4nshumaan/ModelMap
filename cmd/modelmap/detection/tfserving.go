package detection

import (
	"net/http"
	"strings"
)

// TensorFlow Serving has no endpoint that lists models, so the router
// asks it about the model name "modelmap-probe", which should not exist.
// TF Serving replies with its tell-tale "Could not find any versions of
// model" error. (If the name did exist we'd get a model_version_status
// block instead, so we accept either.)
func check_for_tfserving_service(body []byte, header http.Header) bool {
	text := string(body)
	return strings.Contains(text, "Could not find any versions of model") ||
		strings.Contains(text, "model_version_status")
}
