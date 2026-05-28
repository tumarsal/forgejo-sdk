// Copyright 2026 Marat Tukhbatullin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newUserCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "user",
		Short: "Authenticated user operations",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "whoami",
		Short: "Show the current authenticated user",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient(cmd)
			if err != nil {
				return err
			}

			user, _, err := client.GetMyUserInfo()
			if err != nil {
				return fmt.Errorf("api: %w", err)
			}

			if jsonOutput {
				return printJSON(user)
			}

			printLine("Login:    %s", user.UserName)
			printLine("Full name: %s", user.FullName)
			printLine("Email:    %s", user.Email)
			printLine("Admin:    %t", user.IsAdmin)
			return nil
		},
	})

	return cmd
}
