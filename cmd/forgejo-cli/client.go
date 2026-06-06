// Copyright 2026 Marat Tukhbatullin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package main

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	forgejo "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var errConfig = errors.New("configuration error")

type configError struct {
	msg string
}

func (e *configError) Error() string {
	return e.msg
}

func (e *configError) Unwrap() error {
	return errConfig
}

func configErr(format string, args ...any) error {
	return &configError{msg: fmt.Sprintf(format, args...)}
}

func isConfigError(err error) bool {
	return errors.Is(err, errConfig)
}

func getConfigString(cmd *cobra.Command, flagName, viperKey string) string {
	if f := cmd.Flags().Lookup(flagName); f != nil && f.Changed {
		val, _ := cmd.Flags().GetString(flagName)
		return val
	}
	return viper.GetString(viperKey)
}

func getConfigDuration(cmd *cobra.Command, flagName, viperKey string) time.Duration {
	if f := cmd.Flags().Lookup(flagName); f != nil && f.Changed {
		val, _ := cmd.Flags().GetDuration(flagName)
		return val
	}
	return viper.GetDuration(viperKey)
}

func newClient(cmd *cobra.Command) (*forgejo.Client, error) {
	url := getConfigString(cmd, "url", "url")
	if url == "" {
		return nil, configErr("missing Forgejo URL: set --url, FORGEJO_URL, or url in .env")
	}

	token := getConfigString(cmd, "token", "token")
	username := getConfigString(cmd, "username", "username")
	password := getConfigString(cmd, "password", "password")

	if token == "" && (username == "" || password == "") {
		return nil, configErr("missing credentials: set --token or both --username and --password (or FORGEJO_TOKEN / FORGEJO_USERNAME+FORGEJO_PASSWORD in .env)")
	}

	opts := []forgejo.ClientOption{
		forgejo.SetUserAgent(getConfigString(cmd, "user-agent", "user-agent")),
	}

	if token != "" {
		opts = append(opts, forgejo.SetToken(token))
	} else {
		opts = append(opts, forgejo.SetBasicAuth(username, password))
	}

	if otp := getConfigString(cmd, "otp", "otp"); otp != "" {
		opts = append(opts, forgejo.SetOTP(otp))
	}
	if sudo := getConfigString(cmd, "sudo", "sudo"); sudo != "" {
		opts = append(opts, forgejo.SetSudo(sudo))
	}

	timeout := getConfigDuration(cmd, "timeout", "timeout")
	if timeout > 0 {
		opts = append(opts, forgejo.SetHTTPClient(&http.Client{Timeout: timeout}))
	}
	if verboseOutput {
		opts = append(opts, forgejo.SetDebugMode())
	}

	client, err := forgejo.NewClient(url, opts...)
	if err != nil {
		return nil, fmt.Errorf("create client: %w", err)
	}

	return client, nil
}
