package detection

import (
	"net/http"
)

// enumerateRay reads the dashboard's version and its Jobs API. The Jobs API
// is the prize: on an open Ray head node anyone can submit a job, which runs
// arbitrary code on the cluster (RCE). We only read it; we never submit a job.
func enumerateRay(client *http.Client, base string) Finding {
	var f Finding

	// Version tells us which Ray this is.
	if version := httpGet(client, base+"/api/version"); version != nil {
		f.addItem("dashboard "+strings_oneLine(version.body), base+"/api/version")
	}

	// The Jobs API lists every job; its entrypoints and runtime env often
	// carry secrets, so scan the raw response too.
	jobs := httpGet(client, base+"/api/jobs/")
	if jobs == nil {
		f.Notes = append(f.Notes, "could not read /api/jobs/")
	} else {
		for _, secret := range findSecrets(jobs.body) {
			f.addSecret(secret, base+"/api/jobs/")
		}
		f.Compromise = append(f.Compromise,
			"Jobs API is reachable with no authentication: POST /api/jobs/ runs arbitrary code on the cluster (RCE); not exercised")
	}

	return f
}

// strings_oneLine trims a body to a short single line so it prints tidily.
func strings_oneLine(s string) string {
	if len(s) > 200 {
		s = s[:200]
	}
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' || r == '\t' {
			r = ' '
		}
		out = append(out, r)
	}
	return string(out)
}
