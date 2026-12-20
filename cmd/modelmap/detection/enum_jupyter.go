package detection

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// tokens we try for Jupyter: none (some servers are open) and "lab-token"
// (a known default). A real engagement would plug in a wordlist here.
var jupyterTokens = []string{"", "lab-token"}

// enumerateJupyter finds a working token, lists the notebook files (whose
// code cells can contain secrets) and reports the kernel/terminal APIs,
// which give code execution on the server.
func enumerateJupyter(client *http.Client, base string) Finding {
	var f Finding

	// Without a token the content API is locked.
	if noAuth := httpGet(client, base+"/api/contents"); noAuth != nil && noAuth.status == 200 {
		f.Compromise = append(f.Compromise, "contents API is open with no token at all")
	}

	token, headers := jupyterWorkingToken(client, base)
	if headers == nil {
		f.Notes = append(f.Notes, "no working token found (tried: none, lab-token)")
		return f
	}
	f.Compromise = append(f.Compromise, fmt.Sprintf("token %q grants access", token))

	// List files under work/ and read them.
	walkJupyter(client, base, "work", headers, &f, 0)

	// Kernels and terminals mean code execution.
	if k := httpDo(client, "GET", base+"/api/kernels", headers, ""); k != nil && k.status == 200 {
		f.Compromise = append(f.Compromise, "kernels API reachable: can run code on the server (RCE)")
	}
	if tm := httpDo(client, "GET", base+"/api/terminals", headers, ""); tm != nil && tm.status == 200 {
		f.Compromise = append(f.Compromise, "terminals API reachable: can open a shell on the server (RCE)")
	}
	return f
}

// jupyterWorkingToken returns the first token that is accepted, along with
// the header map to use. headers is nil if none worked.
func jupyterWorkingToken(client *http.Client, base string) (string, map[string]string) {
	for _, token := range jupyterTokens {
		headers := map[string]string{}
		if token != "" {
			headers["Authorization"] = "token " + token
		}
		status := httpDo(client, "GET", base+"/api/status", headers, "")
		if status != nil && status.status == 200 {
			return token, headers
		}
	}
	return "", nil
}

// walkJupyter lists a directory and recurses into subdirectories, reading
// each file and recording any secrets. depth guards against deep trees.
func walkJupyter(client *http.Client, base, path string, headers map[string]string, f *Finding, depth int) {
	if depth > 6 {
		return
	}
	res := httpDo(client, "GET", base+"/api/contents/"+path, headers, "")
	if res == nil || res.status != 200 {
		return
	}

	// For a directory, "content" is a list of children. For a file or
	// notebook it is a string or object (the file itself), so we only try
	// to decode it as a child list when the type says directory.
	var node struct {
		Type    string          `json:"type"`
		Content json.RawMessage `json:"content"`
	}
	if json.Unmarshal([]byte(res.body), &node) != nil {
		return
	}

	if node.Type != "directory" {
		// A file: its content is already in res.body, so scan that.
		fileURL := base + "/api/contents/" + path
		f.addItem("file "+path, fileURL)
		for _, secret := range findSecrets(res.body) {
			f.addSecret(fmt.Sprintf("%s (in %s)", secret, path), fileURL)
		}
		return
	}

	// A directory: recurse into each child.
	var children []struct {
		Path string `json:"path"`
	}
	if json.Unmarshal(node.Content, &children) != nil {
		return
	}
	for _, child := range children {
		walkJupyter(client, base, child.Path, headers, f, depth+1)
	}
}
