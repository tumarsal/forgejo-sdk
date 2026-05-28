// Copyright 2026 Marat Tukhbatullin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"strings"

	forgejo "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3"
	"github.com/spf13/cobra"
)

func newOrgCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "org",
		Short: "Organization operations",
	}

	cmd.AddCommand(newOrgListCmd())
	cmd.AddCommand(newOrgGetCmd())
	cmd.AddCommand(newOrgCreateCmd())

	return cmd
}

func newOrgListCmd() *cobra.Command {
	var filter string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List organizations for the authenticated user",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient(cmd)
			if err != nil {
				return err
			}

			orgs, _, err := client.ListMyOrgs(forgejo.ListOrgsOptions{})
			if err != nil {
				return fmt.Errorf("api: %w", err)
			}

			if filter != "" {
				filter = strings.ToLower(filter)
				filtered := make([]*forgejo.Organization, 0, len(orgs))
				for _, org := range orgs {
					if strings.Contains(strings.ToLower(org.UserName), filter) ||
						strings.Contains(strings.ToLower(org.FullName), filter) {
						filtered = append(filtered, org)
					}
				}
				orgs = filtered
			}

			if jsonOutput {
				return printJSON(orgs)
			}

			rows := make([][]string, 0, len(orgs))
			for _, org := range orgs {
				rows = append(rows, []string{
					org.UserName,
					org.FullName,
					org.Visibility,
					org.Description,
				})
			}
			return printTable([]string{"NAME", "FULL NAME", "VISIBILITY", "DESCRIPTION"}, rows)
		},
	}

	cmd.Flags().StringVar(&filter, "filter", "", "Filter organizations by name or full name (case-insensitive substring)")

	return cmd
}

func newOrgGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <name>",
		Short: "Get organization details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient(cmd)
			if err != nil {
				return err
			}

			org, _, err := client.GetOrg(args[0])
			if err != nil {
				return fmt.Errorf("api: %w", err)
			}

			if jsonOutput {
				return printJSON(org)
			}

			printLine("Name:        %s", org.UserName)
			printLine("Full name:   %s", org.FullName)
			printLine("Visibility:  %s", org.Visibility)
			printLine("Description: %s", org.Description)
			printLine("Website:     %s", org.Website)
			printLine("Location:    %s", org.Location)
			return nil
		},
	}
}

func newOrgCreateCmd() *cobra.Command {
	var (
		fullName    string
		description string
		website     string
		location    string
		visibility  string
	)

	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "Create a new organization",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient(cmd)
			if err != nil {
				return err
			}

			opt := forgejo.CreateOrgOption{
				Name:        args[0],
				FullName:    fullName,
				Description: description,
				Website:     website,
				Location:    location,
			}
			if visibility != "" {
				opt.Visibility = forgejo.VisibleType(visibility)
			}

			org, _, err := client.CreateOrg(opt)
			if err != nil {
				return fmt.Errorf("api: %w", err)
			}

			if jsonOutput {
				return printJSON(org)
			}

			printLine("Created organization: %s", org.UserName)
			printLine("Visibility: %s", org.Visibility)
			return nil
		},
	}

	cmd.Flags().StringVar(&fullName, "full-name", "", "Full display name")
	cmd.Flags().StringVar(&description, "description", "", "Organization description")
	cmd.Flags().StringVar(&website, "website", "", "Organization website")
	cmd.Flags().StringVar(&location, "location", "", "Organization location")
	cmd.Flags().StringVar(&visibility, "visibility", "public", "Visibility: public, limited, or private")

	return cmd
}
