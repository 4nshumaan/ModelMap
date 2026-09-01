package probe

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/4nshumaan/modelmap/internal/model"
)

func Run(ctx context.Context, target model.Target, rule model.Rule) (model.Finding, bool, error) {
	request, err := http.NewRequestWithContext(ctx, rule.Probe.Method, fmt.Sprintf("http://%s:%d%s", target.Host, target.Port, rule.Probe.Path), nil)
	if err != nil {
		return model.Finding{}, false, err
	}
	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return model.Finding{}, false, nil
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return model.Finding{}, false, err
	}
	for _, matcher := range rule.Matchers {
		if matcher.Status != nil && response.StatusCode != *matcher.Status {
			return model.Finding{}, false, nil
		}
		if matcher.BodyJSON != nil && !jsonMatches(body, matcher.BodyJSON) {
			return model.Finding{}, false, nil
		}
	}
	evidence := map[string]string{"status": response.Status, "url": request.URL.String()}
	if server := response.Header.Get("Server"); server != "" {
		evidence["server"] = server
	}
	return model.Finding{RuleID: rule.ID, Service: rule.Service, Host: target.Host, Port: target.Port, Severity: strings.ToUpper(rule.Severity), ATLAS: rule.ATLAS, CVE: rule.CVE, Evidence: evidence, Remediation: rule.Remediation}, true, nil
}

func jsonMatches(body []byte, matcher map[string]interface{}) bool {
	path, pathOK := matcher["path"].(string)
	exists, existsOK := matcher["exists"].(bool)
	if !pathOK || !existsOK {
		return false
	}
	var value interface{}
	if json.Unmarshal(body, &value) != nil {
		return false
	}
	for _, part := range strings.Split(strings.TrimPrefix(path, "$."), ".") {
		object, ok := value.(map[string]interface{})
		if !ok {
			return false
		}
		value, ok = object[part]
		if !ok {
			return false
		}
	}
	return exists == (value != nil)
}
