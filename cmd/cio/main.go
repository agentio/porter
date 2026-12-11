package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/agentio/porter"
	"github.com/agentio/slink/pkg/pretty"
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
	var debug bool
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
			if debug {
				service, err := porter.ResolveService(serviceName)
				if err != nil {
					return err
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s", JSONValue(service))
				return nil
			}
			// perform the call
			client, err := porter.ClientForServiceWithName(serviceName)
			if err != nil {
				return err
			}
			req, err := http.NewRequest(method, "http://porter"+path, nil)
			for _, h := range headers {
				parts := strings.Split(h, ":")
				if len(parts) == 2 {
					req.Header.Add(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
				}
			}
			response, err := client.Do(req)
			if err != nil {
				return err
			}
			if response.StatusCode == 200 {
				if _, err = io.Copy(cmd.OutOrStdout(), response.Body); err != nil {
					return err
				}
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\n", pretty.JSONValue(response))
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&method, "method", "X", "GET", "request method")
	cmd.Flags().StringArrayVarP(&headers, "header", "H", []string{}, "request headers")
	cmd.Flags().BoolVarP(&debug, "debug", "d", false, "print service and exit")
	return cmd
}

func JSONValue(v any) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err.Error()
	}
	return string(b)
}
