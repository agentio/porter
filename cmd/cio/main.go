package main

import (
	"encoding/json"
	"fmt"
	"io"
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
	var dryrun bool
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
			if dryrun {
				fmt.Fprintf(cmd.OutOrStdout(), "%s", JSONValue(service))
				return nil
			}
			// perform the call
			client := porter.NewClient(service, porter.ClientOptions{})
			client.AddHeaders(headers)
			response, err := client.PerformRequest(cmd.Context(), path)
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
	cmd.Flags().BoolVarP(&dryrun, "dryrun", "d", false, "dry run")
	return cmd
}

func JSONValue(v any) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err.Error()
	}
	return string(b)
}
