package targets

import "testing"

func TestParseExplicitPort(t *testing.T) {
	result, err := Parse([]string{"127.0.0.1:5000"}, DefaultPorts)
	if err != nil || len(result) != 1 || result[0].Host != "127.0.0.1" || result[0].Port != 5000 {
		t.Fatalf("unexpected targets: %#v, %v", result, err)
	}
}

func TestParseCIDRUsesConfiguredPorts(t *testing.T) {
	result, err := Parse([]string{"192.0.2.0/30"}, []int{5000})
	if err != nil || len(result) != 4 {
		t.Fatalf("unexpected CIDR result length: %d, %v", len(result), err)
	}
}
