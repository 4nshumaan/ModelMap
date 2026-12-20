package detection

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckForMLflowService(t *testing.T) {
	// A real MLflow tracking server answers the Get Experiment endpoint with
	// JSON describing the experiment.
	experiment := []byte(`{"experiment":{"experiment_id":"0","name":"Default","lifecycle_stage":"active"}}`)
	if !check_for_mlflow_service(experiment, nil) {
		t.Fatal("check_for_mlflow_service() = false, want true for an MLflow experiment response")
	}

	// If the default experiment was deleted, MLflow's own error schema still
	// identifies it.
	errResponse := []byte(`{"error_code":"RESOURCE_DOES_NOT_EXIST","message":"No Experiment with id=0"}`)
	if !check_for_mlflow_service(errResponse, nil) {
		t.Fatal("check_for_mlflow_service() = false, want true for an MLflow error response")
	}

	// The web UI's HTML (even with the MLflow title) is no longer what we key
	// on: detection is response-based, so HTML must not match.
	htmlPage := []byte(`<!doctype html><html><head><title>MLflow</title></head><body></body></html>`)
	if check_for_mlflow_service(htmlPage, nil) {
		t.Fatal("check_for_mlflow_service() = true for HTML, want false")
	}
}

// Fake Ollama server: Scan should find Ollama and download "/" only once.
func TestScanFindsOllama(t *testing.T) {
	timesRootWasFetched := 0

	fakeServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			timesRootWasFetched++
			w.Write([]byte("Ollama is running"))
		}
		if r.URL.Path == "/api/tags" {
			w.Write([]byte(`{"models":[{"name":"llama3"}]}`))
		}
	}))
	defer fakeServer.Close()

	found := Scan(fakeServer.Client(), fakeServer.URL)

	if len(found) != 1 || found[0] != "Ollama" {
		t.Fatalf("Scan() = %v, want [Ollama]", found)
	}
	if timesRootWasFetched != 1 {
		t.Fatalf(`"/" was fetched %d times, want 1`, timesRootWasFetched)
	}
}
