package detection

import (
	"fmt"
	"net/http"
	"strings"
)

// TensorFlow Serving has no endpoint that lists models, so we try a short
// list of common names. The lab serves "half_plus_two".
var tfservingModelGuesses = []string{"half_plus_two", "model", "default", "serving_default", "resnet", "1"}

// enumerateTFServing finds which guessed model names are being served and
// reads each one's metadata (input/output tensor shapes).
func enumerateTFServing(client *http.Client, base string) Finding {
	var f Finding

	for _, name := range tfservingModelGuesses {
		status := httpGet(client, base+"/v1/models/"+name)
		if status == nil || !strings.Contains(status.body, "model_version_status") {
			continue // not served under this name
		}
		f.addItem("model "+name, base+"/v1/models/"+name)

		metaURL := base + "/v1/models/" + name + "/metadata"
		if meta := httpGet(client, metaURL); meta != nil {
			for _, secret := range findSecrets(meta.body) {
				f.addSecret(fmt.Sprintf("%s (in model %s metadata)", secret, name), metaURL)
			}
		}
	}

	if len(f.Items) == 0 {
		f.Notes = append(f.Notes, "no model found under the guessed names")
	}
	f.Compromise = append(f.Compromise, "no authentication: anyone can query served models (only guessed names are visible)")
	return f
}
