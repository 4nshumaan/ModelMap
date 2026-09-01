package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/4nshumaan/modelmap/internal/model"
)

func Human(writer io.Writer, findings []model.Finding) {
	for _, finding := range findings {
		fmt.Fprintf(writer, "%s | unauthenticated | %s | %s | %s:%d\n", finding.Service, finding.Severity, finding.ATLAS, finding.Host, finding.Port)
	}
	if len(findings) == 0 {
		fmt.Fprintln(writer, "No findings.")
	}
}

func JSON(writer io.Writer, findings []model.Finding) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(findings)
}
