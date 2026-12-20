package detection

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// enumerateTorchServe lists the models registered on the management API and
// reports that the API is open. An open management API is the real finding:
// POST /models?url=... registers a model archive from any URL, which runs
// code on the server (RCE). We only read; we never register anything.
func enumerateTorchServe(client *http.Client, base string) Finding {
	var f Finding

	res := httpGet(client, base+"/models")
	if res == nil {
		f.Notes = append(f.Notes, "could not read /models")
		return f
	}

	var parsed struct {
		Models []struct {
			ModelName string `json:"modelName"`
			ModelURL  string `json:"modelUrl"`
		} `json:"models"`
	}
	if json.Unmarshal([]byte(res.body), &parsed) == nil {
		for _, m := range parsed.Models {
			f.addItem(fmt.Sprintf("model %s (%s)", m.ModelName, m.ModelURL), base+"/models/"+m.ModelName)
		}
	}

	f.Compromise = append(f.Compromise,
		"management API is open: POST /models?url=... registers a model from a URL, which is remote code execution (not exercised)")
	return f
}
