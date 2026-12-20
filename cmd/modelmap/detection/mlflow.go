package detection

import (
	"encoding/json"
	"net/http"
)

// MLflow's REST API lives under the /api/2.0/mlflow/ namespace, which is
// unique to MLflow. We ask the tracking server for the default experiment
// (id "0"). A real MLflow answers with JSON holding an "experiment" object;
// if that id has been removed it still answers with MLflow's own error schema
// ("error_code"). A non-MLflow server returns HTML or an empty body, so this
// identifies MLflow from its API response rather than from the web UI's HTML
// title (which is brittle and easy to change).
func check_for_mlflow_service(body []byte, header http.Header) bool {
	var response struct {
		Experiment json.RawMessage `json:"experiment"`
		ErrorCode  string          `json:"error_code"`
	}
	if json.Unmarshal(body, &response) != nil {
		return false // not JSON -> not an MLflow API response
	}
	return len(response.Experiment) > 0 || response.ErrorCode != ""
}
