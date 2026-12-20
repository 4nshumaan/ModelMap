package detection

import (
	"encoding/json"
	"net/http"
)

// TorchServe's management API answers GET /models with a JSON object that has
// a "models" key (an array, possibly empty: {"models":[]}). We confirm the
// key is present rather than just searching for the word, so an empty model
// list still identifies the server. This is the management port (8081), which
// is the one worth finding because its API can register models (RCE).
func check_for_torchserve_service(body []byte, header http.Header) bool {
	var parsed map[string]json.RawMessage
	if json.Unmarshal(body, &parsed) != nil {
		return false
	}
	_, hasModels := parsed["models"]
	return hasModels
}
