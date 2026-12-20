package detection

import (
	"fmt"
	"io"
	"net/http"
)

// One entry per service: its name, the URL path to ask for,
// and the function that looks at the answer and says yes/no.
type Service struct {
	Name  string
	Path  string
	Check func(body []byte, header http.Header) bool
}

// To add a new service: write a check function, then add one line here.
var services = []Service{
	{Name: "MLflow", Path: "/api/2.0/mlflow/experiments/get?experiment_id=0", Check: check_for_mlflow_service},
	{Name: "Qdrant", Path: "/", Check: check_for_qdrant_service},
	{Name: "MinIO", Path: "/", Check: check_for_minio_service},
	{Name: "MinIO Console", Path: "/minio", Check: check_for_minio_console},
	{Name: "Ollama", Path: "/api/tags", Check: check_for_ollama_service},
	{Name: "Chroma", Path: "/api/v2/heartbeat", Check: check_for_chroma_service},
	{Name: "Weaviate", Path: "/v1/meta", Check: check_for_weaviate_service},
	{Name: "Jupyter", Path: "/api", Check: check_for_jupyter_service},
	{Name: "TensorFlow Serving", Path: "/v1/models/modelmap-probe", Check: check_for_tfserving_service},
	{Name: "Ray", Path: "/api/version", Check: check_for_ray_service},
	{Name: "TorchServe", Path: "/models", Check: check_for_torchserve_service},
}

// A response we downloaded from the target.
type Page struct {
	Body   []byte
	Header http.Header
}

// Scan checks one address (like "http://10.0.0.5:11434") for every service.
// If two services need the same path, it only downloads that path once.
func Scan(client *http.Client, address string) []string {
	downloaded := map[string]*Page{} // path -> page
	found := []string{}

	for _, service := range services {
		response, alreadyDownloaded := downloaded[service.Path]
		if !alreadyDownloaded {
			response = download(client, address+service.Path)
			downloaded[service.Path] = response
		}

		if response != nil && service.Check(response.Body, response.Header) {
			found = append(found, service.Name)
		}
	}
	return found
}

// download fetches one URL. It returns nil if anything goes wrong.
func download(client *http.Client, url string) *Page {
	resp, err := client.Get(url)
	if err != nil {
		//fmt.Printf("Error requesting %s: %v\n", url, err)
		return nil // stop here: resp is nil, so resp.Body below would crash
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading body from %s: %v\n", url, err)
		return nil
	}
	return &Page{Body: body, Header: resp.Header}
}
