package cmd

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

// NewRootCmd builds the root command with injected HTTP client.
func NewRootCmd(client *http.Client) *cobra.Command {
	if client == nil {
		client = http.DefaultClient
	}

	root := &cobra.Command{
		Use:   "controlctl",
		Short: "Control plane CLI",
	}

	root.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.controlctl.yaml)")
	root.PersistentFlags().String("base-url", "http://localhost:8080", "control API base URL")
	root.PersistentFlags().String("bearer", "", "bearer token for Authorization header")
	root.PersistentFlags().Duration("timeout", 10*time.Second, "per-command timeout")

	cobra.OnInitialize(initConfig)

	viper.BindPFlag("base-url", root.PersistentFlags().Lookup("base-url"))
	viper.BindPFlag("bearer", root.PersistentFlags().Lookup("bearer"))
	viper.BindPFlag("timeout", root.PersistentFlags().Lookup("timeout"))

	root.AddCommand(newHealthCmd(client, root))
	root.AddCommand(newApplyCmd(client, root))
	root.AddCommand(newGetCmd(client, root))
	root.AddCommand(newDeleteCmd(client, root))

	return root
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		viper.AddConfigPath(home)
		viper.SetConfigName(".controlctl")
		viper.SetConfigType("yaml")
	}

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))

	if err := viper.ReadInConfig(); err == nil {
		// fmt.Println("Using config file:", viper.ConfigFileUsed())
	}
}