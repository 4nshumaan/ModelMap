package model

type Target struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

type Probe struct {
	Type   string `yaml:"type" json:"type"`
	Method string `yaml:"method" json:"method"`
	Path   string `yaml:"path" json:"path"`
}

type Matcher struct {
	Status   *int                   `yaml:"status,omitempty" json:"status,omitempty"`
	BodyJSON map[string]interface{} `yaml:"body-json,omitempty" json:"body_json,omitempty"`
}

type Extractor struct {
	Version map[string]string `yaml:"version,omitempty" json:"version,omitempty"`
}

type Rule struct {
	ID          string      `yaml:"id" json:"rule_id"`
	Service     string      `yaml:"service"`
	Severity    string      `yaml:"severity"`
	ATLAS       string      `yaml:"atlas"`
	Probe       Probe       `yaml:"probe"`
	Matchers    []Matcher   `yaml:"matchers"`
	Extractors  []Extractor `yaml:"extractors,omitempty"`
	Evidence    string      `yaml:"evidence,omitempty"`
	Remediation string      `yaml:"remediation,omitempty"`
	CVE         []string    `yaml:"cve,omitempty" json:"cve,omitempty"`
}

type Identification struct {
	RuleID  string
	Service string
	Target  Target
	Fields  map[string]string
}

type Finding struct {
	RuleID      string            `json:"rule_id"`
	Service     string            `json:"service"`
	Host        string            `json:"host"`
	Port        int               `json:"port"`
	Severity    string            `json:"severity"`
	ATLAS       string            `json:"atlas"`
	CVE         []string          `json:"cve,omitempty"`
	Evidence    map[string]string `json:"evidence,omitempty"`
	Remediation string            `json:"remediation,omitempty"`
}
