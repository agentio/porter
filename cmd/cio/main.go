package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/agentio/porter"
	"github.com/spf13/cobra"
)

func main() {
	if err := cmd().Execute(); err != nil {
		os.Exit(1)
	}
}

func cmd() *cobra.Command {
	var method string
	var headers []string

	cmd := &cobra.Command{
		Use:   "cio INTERFACE PATH",
		Short: "Sends HTTP requests through an IO using IO's Porter discovery service",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			serviceName := args[0]
			path := args[1]
			// find the service
			if !strings.Contains(serviceName, ":") {
				serviceName = "calling:" + serviceName
			}
			service, err := porter.ResolveService(cmd.Context(), serviceName)
			if err != nil {
				return err
			}
			// perform the call
			url := fmt.Sprintf("http://%s:%d%s", service.Address, service.Port, path)
			req, err := http.NewRequest(method, url, nil)
			if err != nil {
				return err
			}
			for _, header := range headers {
				parts := strings.Split(header, ":")
				if len(parts) == 2 {
					req.Header.Add(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
				}
			}
			response, err := http.DefaultClient.Do(req)
			if err != nil {
				return err
			}
			b, err := io.ReadAll(response.Body)
			if err != nil {
				return err
			}
			cmd.OutOrStdout().Write(b)
			return nil
		},
	}
	cmd.Flags().StringVarP(&method, "method", "X", "GET", "request method")
	cmd.Flags().StringArrayVarP(&headers, "header", "H", []string{}, "request headers")
	return cmd
}
