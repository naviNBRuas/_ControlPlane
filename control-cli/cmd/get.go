package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newGetCmd(client *http.Client, parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get [kind] [name]",
		Short: "Get or list resources",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			kind := args[0]
			name := ""
			if len(args) == 2 {
				name = args[1]
			}

			base := viper.GetString("base-url")
			bearer := viper.GetString("bearer")
			timeout := viper.GetDuration("timeout")

			path := fmt.Sprintf("%s/api/v1/resources/%s", base, kind)
			if name != "" {
				path += "/" + name
			}

			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()

			req, err := http.NewRequestWithContext(ctx, http.MethodGet, path, nil)
			if err != nil {
				return err
			}
			if bearer != "" {
				req.Header.Set("Authorization", "Bearer "+bearer)
			}

			resp, err := client.Do(req)
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)

			var out bytes.Buffer
			if err := json.Indent(&out, body, "", "  "); err == nil {
				fmt.Fprintln(cmd.OutOrStdout(), out.String())
			} else {
				fmt.Fprintln(cmd.OutOrStdout(), string(body))
			}

			if resp.StatusCode >= 400 {
				return fmt.Errorf("get failed: %s", resp.Status)
			}
			return nil
		},
	}
	return cmd
}
