package detection

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
)

// enumerateMinIO reads anything exposed to anonymous users, then tries the
// well-known default credentials (minioadmin/minioadmin). If they work it
// lists every bucket and reads the objects, surfacing any secrets.
func enumerateMinIO(client *http.Client, base string) Finding {
	var f Finding
	seen := map[string]bool{} // secrets already recorded

	addSecrets := func(where, text string) {
		url := base + "/" + where
		for _, s := range findSecrets(text) {
			if seen[url+s] {
				continue
			}
			seen[url+s] = true
			f.addSecret(fmt.Sprintf("%s (in %s)", s, where), url)
		}
	}

	// 1. Anonymous: a public bucket can be read without any credentials.
	// We can't list buckets anonymously, but "public-datasets" is a common
	// name and the lab exposes it.
	for _, key := range minioListKeys(httpGet(client, base+"/public-datasets?list-type=2")) {
		f.addItem("public-datasets/"+key+" (anonymous)", base+"/public-datasets/"+key)
		if obj := httpGet(client, base+"/public-datasets/"+key); obj != nil {
			addSecrets("public-datasets/"+key, obj.body)
		}
	}

	// 2. Default credentials.
	all := minioSignedGet(client, base+"/", "minioadmin", "minioadmin")
	if all == nil || all.status != 200 {
		f.Notes = append(f.Notes, "default credentials minioadmin:minioadmin did not work")
		return f
	}
	f.Compromise = append(f.Compromise, "default credentials minioadmin:minioadmin accepted (full admin over object storage)")

	var buckets struct {
		Buckets []struct {
			Name string `xml:"Name"`
		} `xml:"Buckets>Bucket"`
	}
	if xml.Unmarshal([]byte(all.body), &buckets) != nil {
		f.Notes = append(f.Notes, "could not parse bucket list")
		return f
	}

	for _, b := range buckets.Buckets {
		keys := minioListKeys(minioSignedGet(client, base+"/"+b.Name+"?list-type=2", "minioadmin", "minioadmin"))
		f.addItem(fmt.Sprintf("bucket %s (%d objects)", b.Name, len(keys)), base+"/"+b.Name+"?list-type=2")

		for i, key := range keys {
			if i >= 50 { // safety cap
				break
			}
			if obj := minioSignedGet(client, base+"/"+b.Name+"/"+key, "minioadmin", "minioadmin"); obj != nil {
				addSecrets(b.Name+"/"+key, obj.body)
			}
		}
	}
	return f
}

// minioListKeys parses an S3 "list objects" XML response into object keys.
func minioListKeys(res *httpResult) []string {
	if res == nil || res.status != 200 {
		return nil
	}
	var listing struct {
		Contents []struct {
			Key string `xml:"Key"`
		} `xml:"Contents"`
	}
	if xml.Unmarshal([]byte(res.body), &listing) != nil {
		return nil
	}
	keys := make([]string, 0, len(listing.Contents))
	for _, c := range listing.Contents {
		keys = append(keys, c.Key)
	}
	return keys
}

// minioSignedGet makes a GET request signed with AWS SigV4 (the way S3
// clients authenticate) and returns the response.
func minioSignedGet(client *http.Client, url, accessKey, secretKey string) *httpResult {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil
	}
	signV4(req, accessKey, secretKey, "us-east-1")

	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil
	}
	return &httpResult{status: resp.StatusCode, body: string(body)}
}
