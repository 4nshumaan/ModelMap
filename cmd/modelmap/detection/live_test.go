package detection

import (
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"
)

// TestLiveLab scans the real AI lab and checks each service is identified
// on its port. It only runs when MODELMAP_LAB is set to the lab's IP, e.g.
//
//	MODELMAP_LAB=3.85.94.250 go test ./cmd/modelmap/detection/ -run TestLiveLab -v
func TestLiveLab(t *testing.T) {
	host := os.Getenv("MODELMAP_LAB")
	if host == "" {
		t.Skip("set MODELMAP_LAB=<ip> to run the live lab scan")
	}

	want := map[int]string{
		11434: "Ollama",
		6333:  "Qdrant",
		8000:  "Chroma",
		8080:  "Weaviate",
		5000:  "MLflow",
		9000:  "MinIO",
		9001:  "MinIO Console",
		8888:  "Jupyter",
		8501:  "TensorFlow Serving",
	}

	client := &http.Client{Timeout: 10 * time.Second}
	for port, expected := range want {
		base := fmt.Sprintf("http://%s:%d", host, port)
		found := Scan(client, base)
		t.Logf("port %-5d -> %v", port, found)
		if !containsName(found, expected) {
			t.Errorf("port %d: expected to find %q, got %v", port, expected, found)
		}
	}
}

func containsName(names []string, want string) bool {
	for _, n := range names {
		if n == want {
			return true
		}
	}
	return false
}
