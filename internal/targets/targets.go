package targets

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/4nshumaan/modelmap/internal/model"
)

var DefaultPorts = []int{5000, 6333, 6334, 8000, 8001, 8002, 8080, 8081, 8082, 8265, 8888, 9000, 9001, 11434, 19530}

func Parse(values []string, ports []int) ([]model.Target, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf("at least one target is required")
	}
	seen := map[string]bool{}
	var result []model.Target
	for _, value := range values {
		info, err := os.Stat(value)
		if err == nil && !info.IsDir() {
			fileTargets, fileErr := parseFile(value, ports, seen)
			if fileErr != nil {
				return nil, fileErr
			}
			result = append(result, fileTargets...)
			continue
		}
		parsed, err := parseValue(value, ports)
		if err != nil {
			return nil, err
		}
		for _, target := range parsed {
			key := fmt.Sprintf("%s:%d", target.Host, target.Port)
			if !seen[key] {
				seen[key] = true
				result = append(result, target)
			}
		}
	}
	return result, nil
}

func parseFile(path string, ports []int, seen map[string]bool) ([]model.Target, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open target file: %w", err)
	}
	defer file.Close()
	var result []model.Target
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(strings.SplitN(scanner.Text(), "#", 2)[0])
		if line == "" {
			continue
		}
		parsed, err := parseValue(line, ports)
		if err != nil {
			return nil, err
		}
		for _, target := range parsed {
			key := fmt.Sprintf("%s:%d", target.Host, target.Port)
			if !seen[key] {
				seen[key] = true
				result = append(result, target)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read target file: %w", err)
	}
	return result, nil
}

func parseValue(value string, ports []int) ([]model.Target, error) {
	if strings.Contains(value, "/") {
		_, network, err := net.ParseCIDR(value)
		if err != nil {
			return nil, fmt.Errorf("invalid CIDR %q: %w", value, err)
		}
		var result []model.Target
		for ip := network.IP.Mask(network.Mask); network.Contains(ip); increment(ip) {
			for _, port := range ports {
				result = append(result, model.Target{Host: ip.String(), Port: port})
			}
		}
		return result, nil
	}
	host, portText, err := net.SplitHostPort(value)
	if err != nil {
		if strings.Contains(value, ":") && net.ParseIP(value) == nil {
			return nil, fmt.Errorf("invalid target %q: use host:port", value)
		}
		host, portText = value, ""
	}
	if net.ParseIP(host) == nil && strings.TrimSpace(host) == "" {
		return nil, fmt.Errorf("invalid host %q", host)
	}
	if portText != "" {
		port, err := strconv.Atoi(portText)
		if err != nil || port < 1 || port > 65535 {
			return nil, fmt.Errorf("invalid port in %q", value)
		}
		return []model.Target{{Host: host, Port: port}}, nil
	}
	var result []model.Target
	for _, port := range ports {
		result = append(result, model.Target{Host: host, Port: port})
	}
	return result, nil
}

func increment(ip net.IP) {
	for index := len(ip) - 1; index >= 0; index-- {
		ip[index]++
		if ip[index] > 0 {
			break
		}
	}
}
