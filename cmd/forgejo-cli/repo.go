// Copyright 2026 Marat Tukhbatullin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package main

import (
	"strings"

	forgejo "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3"
	"github.com/spf13/cobra"
)

func newRepoCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "repo",
		Short: "Repository operations",
	}

	cmd.AddCommand(newRepoListCmd())
	cmd.AddCommand(newRepoGetCmd())
	cmd.AddCommand(newRepoCreateCmd())

	return cmd
}

func newRepoListCmd() *cobra.Command {
	var filter string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List repositories for the authenticated user",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient(cmd)
			if err != nil {
				return err
			}

			repos, resp, err := client.ListMyRepos(forgejo.ListReposOptions{})
			if err != nil {
				return reportAPIError(err, resp)
			}

			if filter != "" {
				filter = strings.ToLower(filter)
				filtered := make([]*forgejo.Repository, 0, len(repos))
				for _, repo := range repos {
					if strings.Contains(strings.ToLower(repo.FullName), filter) ||
						strings.Contains(strings.ToLower(repo.Name), filter) {
						filtered = append(filtered, repo)
					}
				}
				repos = filtered
			}

			if jsonOutput {
				return printJSON(repos)
			}

			rows := make([][]string, 0, len(repos))
			for _, repo := range repos {
				private := "no"
				if repo.Private {
					private = "yes"
				}
				rows = append(rows, []string{
					repo.FullName,
					repo.DefaultBranch,
					private,
					repo.Description,
				})
			}
			return printTable([]string{"FULL NAME", "DEFAULT BRANCH", "PRIVATE", "DESCRIPTION"}, rows)
		},
	}

	cmd.Flags().StringVar(&filter, "filter", "", "Filter repositories by name (case-insensitive substring)")

	return cmd
}

func newRepoGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <owner>/<repo>",
		Short: "Get repository details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			owner, name, ok := strings.Cut(args[0], "/")
			if !ok || owner == "" || name == "" {
				return configErr("repository must be in owner/name format")
			}

			client, err := newClient(cmd)
			if err != nil {
				return err
			}

			repo, resp, err := client.GetRepo(owner, name)
			if err != nil {
				return reportAPIError(err, resp)
			}

			if jsonOutput {
				return printJSON(repo)
			}

			printLine("Full name:       %s", repo.FullName)
			printLine("Description:     %s", repo.Description)
			printLine("Private:         %t", repo.Private)
			printLine("Default branch:  %s", repo.DefaultBranch)
			printLine("Clone URL:       %s", repo.CloneURL)
			printLine("SSH URL:         %s", repo.SSHURL)
			return nil
		},
	}
}

func newRepoCreateCmd() *cobra.Command {
	var (
		owner         string
		description   string
		private       bool
		autoInit      bool
		defaultBranch string
		readme        string
	)

	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "Create a repository (user or organization)",
		Long: `Create a repository for the authenticated user, or for an organization
when --owner is set to an organization name.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient(cmd)
			if err != nil {
				return err
			}

			opt := forgejo.CreateRepoOption{
				Name:          args[0],
				Description:   description,
				Private:       private,
				AutoInit:      autoInit,
				DefaultBranch: defaultBranch,
				Readme:        readme,
			}

			var (
				repo *forgejo.Repository
				resp *forgejo.Response
			)
			if owner != "" {
				repo, resp, err = client.CreateOrgRepo(owner, opt)
			} else {
				repo, resp, err = client.CreateRepo(opt)
			}
			if err != nil {
				return reportAPIError(err, resp)
			}

			if jsonOutput {
				return printJSON(repo)
			}

			printLine("Created repository: %s", repo.FullName)
			printLine("Clone URL: %s", repo.CloneURL)
			printLine("SSH URL:   %s", repo.SSHURL)
			return nil
		},
	}

	cmd.Flags().StringVar(&owner, "owner", "", "Organization owner (creates org repo; omit for user repo)")
	cmd.Flags().StringVar(&description, "description", "", "Repository description")
	cmd.Flags().BoolVar(&private, "private", false, "Create a private repository")
	cmd.Flags().BoolVar(&autoInit, "auto-init", true, "Initialize repository with default files")
	cmd.Flags().StringVar(&defaultBranch, "default-branch", "", "Default branch name")
	cmd.Flags().StringVar(&readme, "readme", "", "Readme template to use when auto-init is enabled")

	return cmd
}
