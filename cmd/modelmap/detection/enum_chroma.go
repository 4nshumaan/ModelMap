package detection

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// enumerateChroma reads the tenant/database, lists collections, then
// reads each collection's records (by id) to surface secrets.
func enumerateChroma(client *http.Client, base string) Finding {
	var f Finding

	// identity names the tenant and databases to enumerate.
	identity := httpGet(client, base+"/api/v2/auth/identity")
	tenant, database := "default_tenant", "default_database"
	if identity != nil {
		var id struct {
			Tenant    string   `json:"tenant"`
			Databases []string `json:"databases"`
		}
		if json.Unmarshal([]byte(identity.body), &id) == nil {
			if id.Tenant != "" {
				tenant = id.Tenant
			}
			if len(id.Databases) > 0 {
				database = id.Databases[0]
			}
			f.Notes = append(f.Notes, fmt.Sprintf("tenant=%s databases=%v", id.Tenant, id.Databases))
		}
	}

	root := fmt.Sprintf("%s/api/v2/tenants/%s/databases/%s", base, tenant, database)
	list := httpGet(client, root+"/collections")
	if list == nil {
		f.Notes = append(f.Notes, "could not read collections")
		return f
	}

	var collections []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if json.Unmarshal([]byte(list.body), &collections) != nil {
		f.Notes = append(f.Notes, "collections list was not valid JSON")
		return f
	}

	for _, c := range collections {
		count := chromaCount(client, root, c.ID)
		f.addItem(fmt.Sprintf("collection %s (%d records)", c.Name, count), fmt.Sprintf("%s/collections/%s", root, c.ID))

		// get reads the documents; records are addressed by collection id.
		getURL := fmt.Sprintf("%s/collections/%s/get", root, c.ID)
		get := httpDo(client, "POST", getURL, nil, `{"limit":1000,"include":["documents","metadatas"]}`)
		if get != nil {
			for _, secret := range findSecrets(get.body) {
				f.addSecret(fmt.Sprintf("%s (in collection %s)", secret, c.Name), getURL)
			}
		}
	}

	f.Compromise = append(f.Compromise, "no authentication: tenants, databases and all records are readable")
	return f
}

func chromaCount(client *http.Client, root, id string) int {
	res := httpGet(client, fmt.Sprintf("%s/collections/%s/count", root, id))
	if res == nil {
		return -1
	}
	var n int
	if json.Unmarshal([]byte(res.body), &n) != nil {
		return -1
	}
	return n
}
