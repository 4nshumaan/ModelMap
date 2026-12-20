package detection

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// TestLiveEnumerate enumerates each service on the real lab and checks the
// planted canary is recovered. Runs only when MODELMAP_LAB is set:
//
//	MODELMAP_LAB=3.85.94.250 go test ./cmd/modelmap/detection/ -run TestLiveEnumerate -v
func TestLiveEnumerate(t *testing.T) {
	host := os.Getenv("MODELMAP_LAB")
	if host == "" {
		t.Skip("set MODELMAP_LAB=<ip> to run the live lab enumeration")
	}

	cases := []struct {
		service string
		port    int
		canary  string // "" = no canary expected, just print the finding
	}{
		{"Ollama", 11434, "LAB-CANARY-OLLAMA-"},
		{"Qdrant", 6333, "LAB-CANARY-QDRANT-"},
		{"Chroma", 8000, "LAB-CANARY-CHROMA-"},
		{"Weaviate", 8080, "LAB-CANARY-WEAVIATE-"},
		{"MLflow", 5000, "LAB-CANARY-MLFLOW-"},
		{"MinIO", 9000, "LAB-CANARY-MINIO-"},
		{"Jupyter", 8888, "LAB-CANARY-JUPYTER-"},
		{"TensorFlow Serving", 8501, ""},
	}

	client := &http.Client{Timeout: 20 * time.Second}
	for _, c := range cases {
		base := fmt.Sprintf("http://%s:%d", host, c.port)
		finding, ok := Enumerate(client, base, c.service)
		if !ok {
			t.Errorf("%s: no enumerator", c.service)
			continue
		}
		t.Logf("%s items=%v secrets=%v compromise=%v notes=%v",
			c.service, finding.Items, finding.Secrets, finding.Compromise, finding.Notes)

		if c.canary != "" && !anyHasPrefix(finding.Secrets, c.canary) {
			t.Errorf("%s: canary %s not found in %v", c.service, c.canary, finding.Secrets)
		}
	}
}

func anyHasPrefix(hits []Hit, prefix string) bool {
	for _, h := range hits {
		if strings.HasPrefix(h.What, prefix) {
			return true
		}
	}
	return false
}
