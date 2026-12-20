package detection

import (
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
)

// A Hit is one thing enumeration found, together with the URL where you can
// go and see it for yourself.
type Hit struct {
	What string // a short description, e.g. "collection support_tickets (60 points)" or a secret value
	URL  string // where it lives, e.g. "http://10.0.0.5:6333/collections/support_tickets"
}

// Finding is the structured result of enumerating one service. Every
// field is optional; an enumerator fills in what it can reach.
type Finding struct {
	Service    string   // "Ollama", "MinIO", ...
	Base       string   // "http://10.0.0.5:9000"
	Items      []Hit    // data we listed: models, collections, buckets, files (with counts) and their URLs
	Secrets    []Hit    // secrets found in the data (canaries, API keys) and the URL they came from
	Compromise []string // things that let an attacker take over (default creds, code execution)
	Notes      []string // anything else worth reporting, including errors
}

// addItem and addSecret keep the enumerators to a single readable line each.
func (f *Finding) addItem(what, url string) { f.Items = append(f.Items, Hit{What: what, URL: url}) }
func (f *Finding) addSecret(value, url string) {
	f.Secrets = append(f.Secrets, Hit{What: value, URL: url})
}

// enumerators maps a service name (as returned by Scan) to the function
// that enumerates it. To add one: write the function and add a line here.
var enumerators = map[string]func(client *http.Client, base string) Finding{
	"Ollama":             enumerateOllama,
	"Qdrant":             enumerateQdrant,
	"Chroma":             enumerateChroma,
	"Weaviate":           enumerateWeaviate,
	"MLflow":             enumerateMLflow,
	"MinIO":              enumerateMinIO,
	"Jupyter":            enumerateJupyter,
	"TensorFlow Serving": enumerateTFServing,
	"Ray":                enumerateRay,
	"TorchServe":         enumerateTorchServe,
}

// Enumerate runs the enumerator for one identified service. The bool is
// false when we don't have an enumerator for that service name.
func Enumerate(client *http.Client, base, service string) (Finding, bool) {
	fn, ok := enumerators[service]
	if !ok {
		return Finding{}, false
	}
	finding := fn(client, base)
	finding.Service = service
	finding.Base = base
	return finding, true
}

// --- small HTTP helper that can do more than GET ---

// httpResult is one HTTP answer for enumeration (status code + body text).
type httpResult struct {
	status int
	body   string
}

// httpDo makes one request. method is "GET" or "POST"; headers and
// jsonBody are optional. It returns nil only if the request could not be
// made at all; a 403 or 404 still comes back as a result.
func httpDo(client *http.Client, method, url string, headers map[string]string, jsonBody string) *httpResult {
	var reader io.Reader
	if jsonBody != "" {
		reader = strings.NewReader(jsonBody)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		return nil
	}
	if jsonBody != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20)) // up to 4 MB
	if err != nil {
		return nil
	}
	return &httpResult{status: resp.StatusCode, body: string(body)}
}

// httpGet is the common case: a plain GET.
func httpGet(client *http.Client, url string) *httpResult {
	return httpDo(client, "GET", url, nil, "")
}

// --- finding secrets in response bodies ---

// A planted lab secret looks like LAB-CANARY-SERVICE-HEXID.
var canaryPattern = regexp.MustCompile(`LAB-CANARY-[A-Z0-9]+-[0-9A-Fa-f]+`)

// A few common real-world secret keys, so the scanner is useful beyond
// the lab's canaries too.
var secretKeyPattern = regexp.MustCompile(`(?i)(api[_-]?key|secret|password|token)\s*[=:]\s*\S+`)

// findSecrets returns any canaries or secret-looking values in text,
// with duplicates removed.
func findSecrets(text string) []string {
	hits := map[string]bool{}
	for _, m := range canaryPattern.FindAllString(text, -1) {
		hits[m] = true
	}
	for _, m := range secretKeyPattern.FindAllString(text, -1) {
		hits[strings.TrimSpace(m)] = true
	}
	return sortedKeys(hits)
}

func sortedKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
