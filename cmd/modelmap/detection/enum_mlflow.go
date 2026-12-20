package detection

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// enumerateMLflow lists experiments and registered models, then searches
// each experiment's runs, whose parameters can hold leaked secrets.
func enumerateMLflow(client *http.Client, base string) Finding {
	var f Finding
	api := base + "/api/2.0/mlflow"

	// experiments/search is a POST.
	exps := httpDo(client, "POST", api+"/experiments/search", nil, `{"max_results":1000}`)
	if exps == nil {
		f.Notes = append(f.Notes, "could not read experiments/search")
		return f
	}
	var experiments struct {
		Experiments []struct {
			ID   string `json:"experiment_id"`
			Name string `json:"name"`
		} `json:"experiments"`
	}
	if json.Unmarshal([]byte(exps.body), &experiments) != nil {
		f.Notes = append(f.Notes, "experiments/search was not valid JSON")
		return f
	}

	for _, e := range experiments.Experiments {
		f.addItem(fmt.Sprintf("experiment %s (id %s)", e.Name, e.ID), api+"/experiments/get?experiment_id="+e.ID)

		// runs/search is a POST; parameters and tags come back in the body.
		runs := httpDo(client, "POST", api+"/runs/search", nil,
			fmt.Sprintf(`{"experiment_ids":[%q],"max_results":1000}`, e.ID))
		if runs != nil {
			for _, secret := range findSecrets(runs.body) {
				f.addSecret(fmt.Sprintf("%s (in experiment %s)", secret, e.Name), api+"/runs/search")
			}
		}
	}

	// registered-models/search is a GET (POST returns 405).
	models := httpGet(client, api+"/registered-models/search?max_results=1000")
	if models != nil {
		var registered struct {
			RegisteredModels []struct {
				Name string `json:"name"`
			} `json:"registered_models"`
		}
		if json.Unmarshal([]byte(models.body), &registered) == nil {
			for _, m := range registered.RegisteredModels {
				f.addItem("registered model "+m.Name, api+"/registered-models/get?name="+m.Name)
			}
		}
	}

	f.Compromise = append(f.Compromise, "no authentication: experiments, runs, parameters and model registry are all readable")
	return f
}
