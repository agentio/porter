package porter

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

type Service struct {
	Socket  string `json:"socket,omitempty"`
	Address string `json:"address,omitempty"`
	Port    uint32 `json:"port,omitempty"`
}

func ResolveService(ctx context.Context, name string) (*Service, error) {
	client := newClient(clientOptions{Address: "unix:@io-porter"})
	b, err := client.performRequest(ctx, "/backends/"+name)
	if err != nil {
		return nil, err
	}
	var response Service
	if err = json.Unmarshal(b, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

type client struct {
	Host       string
	Header     http.Header
	HttpClient *http.Client
}

type clientOptions struct {
	Address  string
	Insecure bool
	Headers  []string
}

// NewClient creates a client representation from an address.
// Addresses must be in the format "HOSTNAME:PORT" or "unix:@SOCKET".
// Connections to port 443 use TLS. All others are cleartext (h2c).
func newClient(options clientOptions) *client {
	// Expect TLS on port 443 and use the default HTTP client.
	if strings.HasSuffix(options.Address, ":443") {
		return (&client{
			Host:   "https://" + options.Address,
			Header: defaultHeader(),
			HttpClient: &http.Client{
				Transport: &http.Transport{
					TLSClientConfig: &tls.Config{},
				},
			},
		}).addHeaders(options.Headers)
	}
	// If required, create a client that can call unix sockets.
	if strings.HasPrefix(options.Address, "unix:") {
		address := strings.TrimPrefix(options.Address, "unix:")
		return (&client{
			Host:   "http://socket", // The name "socket" is arbitrary.
			Header: defaultHeader(),
			HttpClient: &http.Client{
				Transport: &http.Transport{
					DialContext: func(ctx context.Context, _ string, _ string) (net.Conn, error) {
						return net.DialTimeout("unix", address, 5*time.Second)
					},
				},
			},
		}).addHeaders(options.Headers)
	}
	return (&client{
		Host:       "http://" + options.Address,
		Header:     defaultHeader(),
		HttpClient: &http.Client{},
	}).addHeaders(options.Headers)
}

func (c *client) Close() {
	c.HttpClient.Transport.(*http.Transport).CloseIdleConnections()
}

func defaultHeader() http.Header {
	var header http.Header
	header = make(map[string][]string)
	return header
}

func (client *client) addHeaders(headers []string) *client {
	for _, h := range headers {
		parts := strings.Split(h, ":")
		if len(parts) == 2 {
			client.Header.Add(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
		}
	}
	return client
}

func (client *client) performRequest(ctx context.Context, method string) ([]byte, error) {
	url := client.Host + method
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header = client.Header.Clone()
	resp, err := client.HttpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%d %s", resp.StatusCode, string(b))
	}
	return b, err
}
