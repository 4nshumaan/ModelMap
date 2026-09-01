package rules

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/4nshumaan/modelmap/internal/model"
	"gopkg.in/yaml.v3"
)

func LoadDir(directory string) ([]model.Rule, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, fmt.Errorf("read rules directory: %w", err)
	}
	var result []model.Rule
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".yaml" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(directory, entry.Name()))
		if err != nil {
			return nil, err
		}
		var rule model.Rule
		if err := yaml.Unmarshal(data, &rule); err != nil {
			return nil, fmt.Errorf("load %s: %w", entry.Name(), err)
		}
		if err := validate(rule); err != nil {
			return nil, fmt.Errorf("validate %s: %w", entry.Name(), err)
		}
		result = append(result, rule)
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("no YAML rules found in %s", directory)
	}
	return result, nil
}

func validate(rule model.Rule) error {
	if rule.ID == "" || rule.Service == "" || rule.Severity == "" || rule.ATLAS == "" {
		return fmt.Errorf("id, service, severity, and atlas are required")
	}
	if rule.Probe.Type != "http" || rule.Probe.Method == "" || rule.Probe.Path == "" {
		return fmt.Errorf("only complete HTTP probes are supported")
	}
	if len(rule.Matchers) == 0 {
		return fmt.Errorf("at least one matcher is required")
	}
	for _, extractor := range rule.Extractors {
		if pattern := extractor.Version["regex"]; pattern != "" {
			if _, err := regexp.Compile(pattern); err != nil {
				return fmt.Errorf("invalid extractor regex: %w", err)
			}
		}
	}
	return nil
}
