package helper

import (
	"fmt"
	"io"
	"net/http"
)

func Connect_and_read_http_data(client *http.Client, addr string, port int, suffix string) (*http.Response, []byte, int, error) {
	var body []byte
	resp, err := client.Get("http://" + addr + suffix)

	if err != nil {
		fmt.Printf("HTTP port %d: %v\n", port, err)
	} else {
		body, err = io.ReadAll(resp.Body)
		//	resp.Body.Close()

		if err != nil {
			fmt.Printf("Error reading HTTP body on port %d: %v\n", port, err)
		} else {
			fmt.Printf("HTTP port %d: %s\n", port, resp.Status) //, body, resp.Header)
		}
	}
	if resp != nil && resp.Request != nil {
		fmt.Println("Protocol:", resp.Request.Proto)
	}

	return resp, body, port, err
}

func Connect_and_read_https_data(client *http.Client, addr string, port int) (*http.Response, error) {
	resp, err := client.Get("https://" + addr)
	if err != nil {
		fmt.Printf("Got an error on HTTPS port %d: %v\n", port, err)
	} else {
		body, err := io.ReadAll(resp.Body)
		//defer resp.Body.Close()

		if err != nil {
			fmt.Printf("Error reading HTTPS body on port %d: %v\n", port, err)
		} else {
			fmt.Printf("HTTPS port %d: %s\n%s\n %s", port, resp.Status, body, resp.Header)
		}
	}

	return resp, err
}

func Connect_and_read_http2_data(client *http.Client, addr string, port int, suffix string) (*http.Response, []byte, int, error) {
	var body []byte
	resp, err := client.Get("http://" + addr + suffix)

	if err != nil {
		fmt.Printf("HTTP port %d: %v\n", port, err)
	} else {
		body, err = io.ReadAll(resp.Body)
		//	resp.Body.Close()

		if err != nil {
			fmt.Printf("Error reading HTTP body on port %d: %v\n", port, err)
		} else {
			fmt.Printf("HTTP port %d: %s\n", port, resp.Status) //, body, resp.Header)
		}
	}
	if resp != nil && resp.Request != nil {
		fmt.Println("Protocol:", resp.Request.Proto)
	}

	return resp, body, port, err
}
