package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	detection "github.com/4nshumaan/modelmap/cmd/modelmap/detection"
	"github.com/4nshumaan/modelmap/cmd/modelmap/helper"
)

func check_if_tcp_is_allowd(addr string, ports ...int) []int {
	var open_ports = []int{}
	if len(ports) == 0 {

		for port := 1; port <= 65535; port++ {
			fullAddr := net.JoinHostPort(addr, strconv.Itoa(port))
			conn, err := net.DialTimeout("tcp", fullAddr, 50*time.Millisecond)
			if err != nil {
				continue
			}

			//fmt.Println("Open:", port)
			open_ports = append(open_ports, port)
			conn.Close()
		}
		return open_ports
	} else {

		for i := 0; i <= len(ports)-1; i++ {
			fullAddr := net.JoinHostPort(addr, strconv.Itoa(ports[i]))
			conn, err := net.DialTimeout("tcp", fullAddr, 50*time.Millisecond)
			if err != nil {
				continue
			}

			//fmt.Println("Open:", ports[i])
			open_ports = append(open_ports, ports[i])
			conn.Close()
		}
		return open_ports
	}

}

func protocol_identification(addr string, ports []int, enumerate bool) {
	/*var mappings struct {
		port     int
		protocol string
		reponse  *http.Response
		err      error
	}*/
	var protocols http.Protocols
	protocols.SetUnencryptedHTTP2(true)
	/*
		https_client := &http.Client{
			Transport: &http.Transport{
				ForceAttemptHTTP2: true,
				Protocols:         &protocols,
			},
		}*/
	client := &http.Client{Timeout: 5 * time.Second}
	for _, port := range ports {
		fullAddr := net.JoinHostPort(addr, strconv.Itoa(port))

		// base is the one URL that both steps share. It already contains
		// the host and this port, so identification and enumeration both
		// talk to the exact same service.
		base := "http://" + fullAddr

		// Check this port for every service listed in detection/router.go.
		for _, service := range detection.Scan(client, base) {
			fmt.Println(service, "found on port", port)

			// Same service name, same base (= same port): enumerate it.
			if enumerate {
				if finding, ok := detection.Enumerate(client, base, service); ok {
					printFinding(finding)
				}
			}
		}
		grpcServices := detection.ScanGrpc(fullAddr)
		for _, service := range grpcServices {
			fmt.Println(service, "(gRPC) found on port", port)
		}
		// If it's a gRPC port, try server reflection to list all services.
		if enumerate && len(grpcServices) > 0 {
			printFinding(detection.EnumerateGrpc(client, fullAddr))
		}

		graphqlServices := detection.ScanGraphQL(client, base)
		for _, service := range graphqlServices {
			fmt.Println(service, "found on port", port)
		}
		// If it's a GraphQL port, try introspection to list the schema.
		if enumerate && len(graphqlServices) > 0 {
			printFinding(detection.EnumerateGraphQL(client, base))
		}

		//	detection.identify_service(resp, err, port)
		if detectTLS(fullAddr) {
			_, err := helper.Connect_and_read_https_data(client, fullAddr, port)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
		}
	}
}

// printFinding shows the structured result of enumerating one service.
func printFinding(f detection.Finding) {
	fmt.Printf("  [%s @ %s]\n", f.Service, f.Base)
	for _, item := range f.Items {
		fmt.Printf("    item:       %s  ->  %s\n", item.What, item.URL)
	}
	for _, secret := range f.Secrets {
		fmt.Printf("    SECRET:     %s  ->  %s\n", secret.What, secret.URL)
	}
	for _, c := range f.Compromise {
		fmt.Println("    COMPROMISE:", c)
	}
	for _, note := range f.Notes {
		fmt.Println("    note:      ", note)
	}
}

func detectTLS(host string) bool {
	config := &tls.Config{
		ServerName: host,
	}

	conn, err := tls.DialWithDialer(
		&netDialer,
		"tcp",
		host,
		config,
	)

	if err != nil {
		//fmt.Println(host, "TLS not detected:", err)
		return false
	}
	defer conn.Close()

	state := conn.ConnectionState()

	fmt.Println("TLS detected!")
	//fmt.Println("TLS Version:", tlsVersion(state.Version))
	fmt.Println("Cipher Suite:", tls.CipherSuiteName(state.CipherSuite))
	fmt.Println("Peer Certificates:", len(state.PeerCertificates))
	return true
}

var netDialer = net.Dialer{
	Timeout: 5 * time.Second,
}

func getPorts(mode string, addr string) []int {
	switch mode {

	case "quick":
		var port_list = []int{80, 443, 5000, 6333, 6334, 8000, 8001, 8002, 8003, 8080, 8081, 8082, 8180, 8265, 8500, 8501, 8888, 9000, 9001, 9091, 11434, 19530}
		open_ports := check_if_tcp_is_allowd(addr, port_list...)
		return open_ports
		// Return your predefined port list.

	case "full":
		// Generate ports from 1 to 65535.
		open_ports := check_if_tcp_is_allowd(addr)
		return open_ports
		// Return the generated port list.

	default:
		// Handle unsupported modes.
		fmt.Printf("Unsupported mode: %s\n use quick or full", mode)
	}

	return nil
}

func main() {
	target := flag.String("target", "", "host or IP to scan (required), e.g. 3.85.94.250")
	mode := flag.String("mode", "quick", `which ports to scan: "quick" (known AI/ML ports) or "full" (1-65535)`)
	enumerate := flag.Bool("enumerate", false, "also enumerate each identified service (data, secrets and compromise surface)")
	flag.Parse()

	if *target == "" {
		fmt.Fprintln(os.Stderr, "error: -target is required")
		fmt.Fprintln(os.Stderr, "usage: modelmap -target <host> [-mode quick|full] [-enumerate]")
		os.Exit(2)
	}

	openPorts := getPorts(*mode, *target)
	if len(openPorts) == 0 {
		fmt.Println("No open ports found (or unknown -mode; use quick or full).")
		return
	}

	fmt.Printf("Scanning %s (%s mode): %d open port(s) found\n", *target, *mode, len(openPorts))
	protocol_identification(*target, openPorts, *enumerate)
}
