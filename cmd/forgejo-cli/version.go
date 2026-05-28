// Copyright 2026 Marat Tukhbatullin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newVersionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Check connectivity and print server version",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient(cmd)
			if err != nil {
				return err
			}

			version, _, err := client.ServerVersion()
			if err != nil {
				return fmt.Errorf("api: %w", err)
			}

			if jsonOutput {
				return printJSON(map[string]string{
					"version": version,
					"url":     getConfigString(cmd, "url", "url"),
				})
			}

			printLine("Server version: %s", version)
			printLine("URL: %s", getConfigString(cmd, "url", "url"))
			return nil
		},
	}

	return cmd
}
