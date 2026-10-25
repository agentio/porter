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
	client := newClient(ClientOptions{Address: "unix:@io-porter"})
	resp, err := client.PerformRequest(ctx, "/backends/"+name)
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

type Client struct {
	Host       string
	Header     http.Header
	HttpClient *http.Client
}

type ClientOptions struct {
	Address  string
	Insecure bool
	Headers  []string
}

func ClientForService(ctx context.Context, serviceName string) (*Client, error) {
	service, err := ResolveService(ctx, serviceName)
	if err != nil {
		return nil, err
	}
	return NewClient(service, ClientOptions{}), nil
}

func NewClient(service *Service, options ClientOptions) *Client {
	var address string
	if service.Socket != "" {
		address = "unix:" + service.Socket
	} else {
		address = fmt.Sprintf("%s:%d", service.Address, service.Port)
	}
	return newClient(ClientOptions{
		Address:  address,
		Insecure: options.Insecure,
		Headers:  options.Headers,
	})
}

// NewClient creates a client representation from an address.
// Addresses must be in the format "HOSTNAME:PORT" or "unix:@SOCKET".
// Connections to port 443 use TLS. All others are cleartext (h2c).
func newClient(options ClientOptions) *Client {
	// Expect TLS on port 443 and use the default HTTP client.
	if strings.HasSuffix(options.Address, ":443") {
		return (&Client{
			Host:   "https://" + options.Address,
			Header: defaultHeader(),
			HttpClient: &http.Client{
				Transport: &http.Transport{
					TLSClientConfig: &tls.Config{},
				},
			},
		}).AddHeaders(options.Headers)
	}
	// If required, create a client that can call unix sockets.
	if strings.HasPrefix(options.Address, "unix:") {
		address := strings.TrimPrefix(options.Address, "unix:")
		return (&Client{
			Host:   "http://socket", // The name "socket" is arbitrary.
			Header: defaultHeader(),
			HttpClient: &http.Client{
				Transport: &http.Transport{
					DialContext: func(ctx context.Context, _ string, _ string) (net.Conn, error) {
						return net.DialTimeout("unix", address, 5*time.Second)
					},
				},
			},
		}).AddHeaders(options.Headers)
	}
	return (&Client{
		Host:       "http://" + options.Address,
		Header:     defaultHeader(),
		HttpClient: &http.Client{},
	}).AddHeaders(options.Headers)
}

func (c *Client) Close() {
	c.HttpClient.Transport.(*http.Transport).CloseIdleConnections()
}

func defaultHeader() http.Header {
	var header http.Header
	header = make(map[string][]string)
	return header
}

func (client *Client) AddHeaders(headers []string) *Client {
	for _, h := range headers {
		parts := strings.Split(h, ":")
		if len(parts) == 2 {
			client.Header.Add(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
		}
	}
	return client
}

func (client *Client) PerformRequest(ctx context.Context, method string) (*http.Response, error) {
	url := client.Host + method
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header = client.Header.Clone()
	return client.HttpClient.Do(req)
}
