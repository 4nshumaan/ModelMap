package detection

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// enumerateQdrant lists collections, reads each one's point count, and
// scrolls through the points to surface any secrets in the payloads.
func enumerateQdrant(client *http.Client, base string) Finding {
	var f Finding

	list := httpGet(client, base+"/collections")
	if list == nil {
		f.Notes = append(f.Notes, "could not read /collections")
		return f
	}

	var collections struct {
		Result struct {
			Collections []struct {
				Name string `json:"name"`
			} `json:"collections"`
		} `json:"result"`
	}
	if json.Unmarshal([]byte(list.body), &collections) != nil {
		f.Notes = append(f.Notes, "/collections was not valid JSON")
		return f
	}

	for _, c := range collections.Result.Collections {
		count := qdrantPointCount(client, base, c.Name)
		f.addItem(fmt.Sprintf("collection %s (%d points)", c.Name, count), base+"/collections/"+c.Name)

		// scroll reads the stored payloads, where secrets may live.
		scrollURL := base + "/collections/" + c.Name + "/points/scroll"
		scroll := httpDo(client, "POST", scrollURL, nil, `{"limit":1000,"with_payload":true}`)
		if scroll != nil {
			for _, secret := range findSecrets(scroll.body) {
				f.addSecret(fmt.Sprintf("%s (in collection %s)", secret, c.Name), scrollURL)
			}
		}
	}

	f.Compromise = append(f.Compromise, "no API key set: all collections are readable without authentication")
	return f
}

// qdrantPointCount returns the number of points in one collection, or -1
// if it can't be read.
func qdrantPointCount(client *http.Client, base, name string) int {
	info := httpGet(client, base+"/collections/"+name)
	if info == nil {
		return -1
	}
	var parsed struct {
		Result struct {
			PointsCount int `json:"points_count"`
		} `json:"result"`
	}
	if json.Unmarshal([]byte(info.body), &parsed) != nil {
		return -1
	}
	return parsed.Result.PointsCount
}
