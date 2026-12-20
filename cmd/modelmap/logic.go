package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"

	detection "github.com/4nshumaan/modelmap/cmd/modelmap/detection"
	"github.com/4nshumaan/modelmap/cmd/modelmap/helper"
)

// check_if_tcp_is_allowd checks which of the given ports are open on addr.
// It uses `workers` goroutines so many ports are checked at the same time,
// which makes a scan much faster (a full 1-65535 sweep especially).
//
// How the concurrency works, step by step:
//   - `jobs` is a channel: think of it as a conveyor belt of ports to check.
//   - We start `workers` goroutines. Each one keeps taking a port off the
//     belt and checking it, until the belt is empty.
//   - When a worker finds an open port it appends to openPorts. Because many
//     workers write to that slice at once, a mutex (mu) lets only one write
//     at a time so the slice doesn't get corrupted.
//   - A WaitGroup (wg) lets us wait until every worker has finished.
func check_if_tcp_is_allowd(addr string, workers int, timeout time.Duration, ports ...int) []int {
	// If no ports were given, check every port from 1 to 65535.
	if len(ports) == 0 {
		for port := 1; port <= 65535; port++ {
			ports = append(ports, port)
		}
	}

	jobs := make(chan int) // the conveyor belt of ports still to check
	var openPorts []int    // the ports we found open
	var mu sync.Mutex      // guards openPorts (many workers append to it)
	var wg sync.WaitGroup  // lets us wait for all workers to finish

	// Start the workers.
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done() // tell the WaitGroup this worker is done

			// Keep taking ports off the belt until it is empty and closed.
			for port := range jobs {
				fullAddr := net.JoinHostPort(addr, strconv.Itoa(port))
				conn, err := net.DialTimeout("tcp", fullAddr, timeout)
				if err != nil {
					continue // port is closed or filtered
				}
				conn.Close()

				mu.Lock()
				openPorts = append(openPorts, port) // port is open
				mu.Unlock()
			}
		}()
	}

	// Put every port on the belt, then close it so the workers know to stop.
	for _, port := range ports {
		jobs <- port
	}
	close(jobs)

	wg.Wait()            // wait until every worker has finished
	sort.Ints(openPorts) // workers finish in any order, so sort for tidy output
	return openPorts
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

func getPorts(mode string, addr string, workers int, timeout time.Duration) []int {
	switch mode {

	case "quick":
		var port_list = []int{80, 443, 5000, 6333, 6334, 8000, 8001, 8002, 8003, 8080, 8081, 8082, 8180, 8265, 8500, 8501, 8888, 9000, 9001, 9091, 11434, 19530}
		return check_if_tcp_is_allowd(addr, workers, timeout, port_list...)

	case "full":
		// No port list given -> check_if_tcp_is_allowd scans 1-65535.
		return check_if_tcp_is_allowd(addr, workers, timeout)

	default:
		fmt.Printf("Unsupported mode: %s\n use quick or full", mode)
	}

	return nil
}

// printUsage is what `modelmap -h` shows. It also runs when a required flag
// is missing, so the user sees how to fix it.
func printUsage() {
	out := flag.CommandLine.Output()
	fmt.Fprintln(out, "modelmap - scan a host for exposed AI/ML services and enumerate them.")
	fmt.Fprintln(out, "Only scan systems you own or are explicitly authorized to assess.")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Usage:")
	fmt.Fprintln(out, "  modelmap -target <host> [-mode quick|full] [-enumerate] [-workers N] [-timeout D]")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Flags:")
	flag.PrintDefaults()
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Examples:")
	fmt.Fprintln(out, "  # Just identify what is running on the known AI/ML ports")
	fmt.Fprintln(out, "  modelmap -target 3.85.94.250")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "  # Identify AND enumerate (list data, pull secrets, report RCE surface)")
	fmt.Fprintln(out, "  modelmap -target 3.85.94.250 -enumerate")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "  # Scan every port, with more workers so it finishes quickly")
	fmt.Fprintln(out, "  modelmap -target 10.0.0.5 -mode full -workers 300 -enumerate")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Services detected over HTTP: Ollama, Qdrant, Chroma, Weaviate, MLflow,")
	fmt.Fprintln(out, "MinIO, Jupyter, TensorFlow Serving, Ray, TorchServe. Over gRPC: TensorFlow")
	fmt.Fprintln(out, "Serving, Triton, Qdrant, Milvus. Plus generic gRPC and GraphQL endpoints.")
}

func main() {
	flag.Usage = printUsage

	target := flag.String("target", "",
		"Host or IP to scan. REQUIRED. Example: 3.85.94.250 or 10.0.0.5")
	mode := flag.String("mode", "quick",
		"Which ports to scan:\n"+
			"\t  quick - only the known AI/ML ports (fast; the default)\n"+
			"\t  full  - every port from 1 to 65535 (slow; raise -workers)")
	enumerate := flag.Bool("enumerate", false,
		"After identifying a service, enumerate it: list its data (models,\n"+
			"\tcollections, buckets, files), pull out any secrets, and report its\n"+
			"\tcompromise surface. ModelMap only reads - it never runs code or\n"+
			"\tchanges anything on the target.")
	workers := flag.Int("workers", 100,
		"How many ports to check at the same time. Higher is faster but opens\n"+
			"\tmore simultaneous connections; lower is gentler on the target and\n"+
			"\tyour network. Minimum 1.")
	timeout := flag.Duration("timeout", time.Second,
		"How long to wait for each port to answer before calling it closed.\n"+
			"\tRaise it for slow or remote hosts (a value too small makes open\n"+
			"\tports look closed under load). Examples: 500ms, 1s, 2s.")
	flag.Parse()

	if *target == "" {
		fmt.Fprintln(os.Stderr, "error: -target is required")
		fmt.Fprintln(os.Stderr)
		flag.Usage()
		os.Exit(2)
	}

	// We need at least one worker, or nothing would get scanned.
	if *workers < 1 {
		*workers = 1
	}

	openPorts := getPorts(*mode, *target, *workers, *timeout)
	if len(openPorts) == 0 {
		fmt.Println("No open ports found (or unknown -mode; use quick or full).")
		return
	}

	fmt.Printf("Scanning %s (%s mode): %d open port(s) found\n", *target, *mode, len(openPorts))
	protocol_identification(*target, openPorts, *enumerate)
}
