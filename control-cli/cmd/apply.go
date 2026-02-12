package cmd

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newApplyCmd(client *http.Client, parent *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "apply [kind]",
		Short: "Apply a resource from file/stdin",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			kind := args[0]
			file, _ := cmd.Flags().GetString("file")
			var data []byte
			var err error
			if file == "-" || file == "" {
				data, err = io.ReadAll(cmd.InOrStdin())
			} else {
				data, err = os.ReadFile(file)
			}
			if err != nil {
				return err
			}

			base := viper.GetString("base-url")
			bearer := viper.GetString("bearer")
			timeout := viper.GetDuration("timeout")

			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()

			url := fmt.Sprintf("%s/api/v1/resources/%s", base, kind)
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
			if err != nil {
				return err
			}
			req.Header.Set("Content-Type", "application/json")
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
				return fmt.Errorf("apply failed: %s", resp.Status)
			}
			return nil
		},
	}

	cmd.Flags().String("file", "-", "Path to resource manifest (json). Use '-' for stdin.")
	return cmd
}
