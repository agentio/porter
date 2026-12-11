package porter

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

type Service struct {
	Socket  string `json:"socket,omitempty"`
	Address string `json:"address,omitempty"`
	Port    uint32 `json:"port,omitempty"`
}

var porter string

func init() {
	porter = os.Getenv("IO_PORTER")
	if porter == "" {
		porter = "unix:@io-porter"
	}
}

func SetPorter(p string) {
	porter = p
}

// Call the Porter API to get the calling address for a service
func ResolveService(name string) (*Service, error) {
	var path string
	if strings.HasPrefix(porter, "unix:") {
		path = "http://porter/backends/" + name
	} else {
		path = porter + "/backends/" + name
	}
	req, err := http.NewRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var client *http.Client
	if strings.HasPrefix(porter, "unix:") {
		client = newClient(clientOptions{Address: porter})
	} else {
		client = newClient(clientOptions{Address: strings.TrimPrefix(porter, "http://")})
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%d %s", resp.StatusCode, string(b))
	}
	var response Service
	if err = json.Unmarshal(b, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func ClientForServiceWithName(serviceName string) (*http.Client, error) {
	service, err := ResolveService(serviceName)
	if err != nil {
		return nil, err
	}
	return ClientForService(service), nil
}

type clientOptions struct {
	Address string
}

func ClientForService(service *Service) *http.Client {
	var address string
	if service.Socket != "" {
		address = "unix:" + service.Socket
	} else {
		address = fmt.Sprintf("%s:%d", service.Address, service.Port)
	}
	return newClient(clientOptions{
		Address: address,
	})
}

// NewClient creates a client representation from an address.
// Addresses must be in the format "HOSTNAME:PORT" or "unix:@SOCKET".
// Connections to port 443 use TLS. All others are cleartext (h2c).
func newClient(options clientOptions) *http.Client {
	// Expect TLS on port 443 and use the default HTTP client.
	if strings.HasSuffix(options.Address, ":443") {
		return &http.Client{
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{},
			},
		}
	}
	// If required, create a client that can call unix sockets.
	if strings.HasPrefix(options.Address, "unix:") {
		address := strings.TrimPrefix(options.Address, "unix:")
		return &http.Client{
			Transport: &http.Transport{
				DialContext: func(ctx context.Context, _ string, _ string) (net.Conn, error) {
					return net.DialTimeout("unix", address, 5*time.Second)
				},
			},
		}
	}
	// The default client calls a TCP socket.
	return &http.Client{
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _ string, _ string) (net.Conn, error) {
				return net.DialTimeout("tcp", options.Address, 5*time.Second)
			},
		},
	}
}
