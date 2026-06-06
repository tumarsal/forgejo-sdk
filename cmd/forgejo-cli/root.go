// Copyright 2026 Marat Tukhbatullin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const (
	envPrefix   = "FORGEJO"
	defaultUser = "forgejo-cli"
)

var (
	jsonOutput    bool
	verboseOutput bool
)

func newRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "forgejo-cli",
		Short: "CLI for the Forgejo API",
		Long: `forgejo-cli is a command-line interface for the Forgejo SDK.

Configure the instance URL and credentials via flags, environment variables,
or a .env file in the current directory.`,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return initConfig(cmd)
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	pf := rootCmd.PersistentFlags()
	pf.String("config", "", "Path to config file (.env format)")
	pf.String("url", "", "Forgejo instance URL (e.g. https://codeberg.org)")
	pf.String("token", "", "API access token")
	pf.String("username", "", "Username for basic authentication")
	pf.String("password", "", "Password for basic authentication")
	pf.String("otp", "", "One-time password for 2FA")
	pf.String("sudo", "", "Sudo header: act as another user")
	pf.String("user-agent", defaultUser, "User-Agent header")
	pf.Duration("timeout", 0, "HTTP client timeout (e.g. 30s)")
	pf.BoolVar(&jsonOutput, "json", false, "Output JSON instead of a table")
	pf.BoolVarP(&verboseOutput, "verbose", "v", false, "Log all HTTP requests and responses to stderr")

	_ = viper.BindPFlag("config", pf.Lookup("config"))
	_ = viper.BindPFlag("url", pf.Lookup("url"))
	_ = viper.BindPFlag("token", pf.Lookup("token"))
	_ = viper.BindPFlag("username", pf.Lookup("username"))
	_ = viper.BindPFlag("password", pf.Lookup("password"))
	_ = viper.BindPFlag("otp", pf.Lookup("otp"))
	_ = viper.BindPFlag("sudo", pf.Lookup("sudo"))
	_ = viper.BindPFlag("user-agent", pf.Lookup("user-agent"))
	_ = viper.BindPFlag("timeout", pf.Lookup("timeout"))

	rootCmd.AddCommand(newVersionCmd())
	rootCmd.AddCommand(newUserCmd())
	rootCmd.AddCommand(newOrgCmd())
	rootCmd.AddCommand(newRepoCmd())
	rootCmd.AddCommand(newKeyCmd())

	return rootCmd
}

func initConfig(cmd *cobra.Command) error {
	viper.SetEnvPrefix(envPrefix)
	viper.AutomaticEnv()

	configFile, err := cmd.Flags().GetString("config")
	if err != nil {
		return fmt.Errorf("read config flag: %w", err)
	}
	if configFile != "" {
		viper.SetConfigFile(configFile)
	} else {
		viper.SetConfigName(".env")
		viper.SetConfigType("env")
		viper.AddConfigPath(".")
	}

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok && !os.IsNotExist(err) {
			return fmt.Errorf("read config: %w", err)
		}
	}

	return nil
}
