package detection

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// enumerateOllama lists the models and reads each model's details with
// /api/show, where a system prompt can leak secrets. It also reports the
// unauthenticated write endpoints, which let an attacker plant models.
func enumerateOllama(client *http.Client, base string) Finding {
	var f Finding

	tags := httpGet(client, base+"/api/tags")
	if tags == nil {
		f.Notes = append(f.Notes, "could not read /api/tags")
		return f
	}

	var list struct {
		Models []struct {
			Name    string `json:"name"`
			Details struct {
				Family string `json:"family"`
			} `json:"details"`
		} `json:"models"`
	}
	if json.Unmarshal([]byte(tags.body), &list) != nil {
		f.Notes = append(f.Notes, "/api/tags was not valid JSON")
		return f
	}

	for _, m := range list.Models {
		f.addItem(fmt.Sprintf("model %s (family %s)", m.Name, m.Details.Family), base+"/api/tags")

		// /api/show returns the model's system prompt, template and parameters.
		show := httpDo(client, "POST", base+"/api/show", nil, fmt.Sprintf(`{"model":%q}`, m.Name))
		if show != nil {
			for _, secret := range findSecrets(show.body) {
				f.addSecret(fmt.Sprintf("%s (in model %s)", secret, m.Name), base+"/api/show")
			}
		}
	}

	f.Compromise = append(f.Compromise,
		"no authentication: /api/pull, /api/create and /api/generate are open, so an attacker can load or replace models (not exercised)")
	return f
}
