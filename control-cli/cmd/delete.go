package cmd

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newDeleteCmd(client *http.Client, parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete [kind] [name]",
		Short: "Delete a resource",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			kind := args[0]
			name := args[1]

			base := viper.GetString("base-url")
			bearer := viper.GetString("bearer")
			timeout := viper.GetDuration("timeout")

			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()

			url := fmt.Sprintf("%s/api/v1/resources/%s/%s", base, kind, name)
			req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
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
			fmt.Fprintln(cmd.OutOrStdout(), string(body))
			if resp.StatusCode >= 400 {
				return fmt.Errorf("delete failed: %s", resp.Status)
			}
			return nil
		},
	}
	return cmd
}
