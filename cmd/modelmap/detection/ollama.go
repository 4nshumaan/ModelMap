package detection

import (
	"encoding/json"
	"net/http"
)

// Ollama answers /api/tags with JSON like {"models":[...]}.
func check_for_ollama_service(body []byte, header http.Header) bool {
	var result map[string]any
	if json.Unmarshal(body, &result) != nil {
		return false // not JSON
	}
	_, hasModels := result["models"]
	return hasModels
}
