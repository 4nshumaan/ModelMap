package detection

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// enumerateWeaviate lists the schema classes with their object counts and
// reads each class's objects to surface secrets.
func enumerateWeaviate(client *http.Client, base string) Finding {
	var f Finding

	schema := httpGet(client, base+"/v1/schema")
	if schema == nil {
		f.Notes = append(f.Notes, "could not read /v1/schema")
		return f
	}

	var parsed struct {
		Classes []struct {
			Class string `json:"class"`
		} `json:"classes"`
	}
	if json.Unmarshal([]byte(schema.body), &parsed) != nil {
		f.Notes = append(f.Notes, "/v1/schema was not valid JSON")
		return f
	}

	counts := weaviateCounts(client, base) // class name -> object count

	for _, c := range parsed.Classes {
		count, ok := counts[c.Class]
		if !ok {
			count = -1
		}
		objectsURL := fmt.Sprintf("%s/v1/objects?class=%s&limit=100", base, c.Class)
		f.addItem(fmt.Sprintf("class %s (%d objects)", c.Class, count), objectsURL)

		objects := httpGet(client, objectsURL)
		if objects != nil {
			for _, secret := range findSecrets(objects.body) {
				f.addSecret(fmt.Sprintf("%s (in class %s)", secret, c.Class), objectsURL)
			}
		}
	}

	f.Compromise = append(f.Compromise, "anonymous access enabled: schema and all objects are readable")
	return f
}

// weaviateCounts reads /v1/nodes?output=verbose and returns each class's
// object count.
func weaviateCounts(client *http.Client, base string) map[string]int {
	counts := map[string]int{}
	res := httpGet(client, base+"/v1/nodes?output=verbose")
	if res == nil {
		return counts
	}
	var parsed struct {
		Nodes []struct {
			Shards []struct {
				Class       string `json:"class"`
				ObjectCount int    `json:"objectCount"`
			} `json:"shards"`
		} `json:"nodes"`
	}
	if json.Unmarshal([]byte(res.body), &parsed) != nil {
		return counts
	}
	for _, node := range parsed.Nodes {
		for _, shard := range node.Shards {
			counts[shard.Class] += shard.ObjectCount
		}
	}
	return counts
}
