package probe

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/4nshumaan/modelmap/internal/model"
)

func TestRunMatchesMLflowResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Server", "mlflow/2.9.0")
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusOK)
		_, _ = writer.Write([]byte(`{"experiments": []}`))
	}))
	defer server.Close()
	var target model.Target
	if _, err := fmt.Sscanf(server.URL, "http://127.0.0.1:%d", &target.Port); err != nil {
		t.Fatal(err)
	}
	target.Host = "127.0.0.1"
	rule := model.Rule{ID: "mlflow-unauth", Service: "mlflow", Severity: "high", ATLAS: "AML.T0007", Probe: model.Probe{Type: "http", Method: "GET", Path: "/api/2.0/mlflow/experiments/search"}, Matchers: []model.Matcher{{Status: intPtr(http.StatusOK)}, {BodyJSON: map[string]interface{}{"path": "$.experiments", "exists": true}}}}
	finding, matched, err := Run(context.Background(), target, rule)
	if err != nil || !matched || finding.Service != "mlflow" {
		t.Fatalf("unexpected result: %#v, %v, %v", finding, matched, err)
	}
}

func intPtr(value int) *int { return &value }
