// Copyright 2026 Marat Tukhbatullin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	forgejo "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3"
	"github.com/spf13/cobra"
)

var defaultSSHKeyPaths = []string{
	"id_ed25519.pub",
	"id_rsa.pub",
	"id_ecdsa.pub",
}

func newKeyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "key",
		Short: "SSH public key operations",
	}

	cmd.AddCommand(newKeyListCmd())
	cmd.AddCommand(newKeyAddCmd())

	return cmd
}

func newKeyListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List SSH public keys for the authenticated user",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient(cmd)
			if err != nil {
				return err
			}

			keys, resp, err := client.ListMyPublicKeys(forgejo.ListPublicKeysOptions{})
			if err != nil {
				return reportAPIError(err, resp)
			}

			if jsonOutput {
				return printJSON(keys)
			}

			rows := make([][]string, 0, len(keys))
			for _, key := range keys {
				readOnly := "no"
				if key.ReadOnly {
					readOnly = "yes"
				}
				rows = append(rows, []string{
					fmt.Sprintf("%d", key.ID),
					key.Title,
					key.Fingerprint,
					readOnly,
				})
			}
			return printTable([]string{"ID", "TITLE", "FINGERPRINT", "READ ONLY"}, rows)
		},
	}
}

func newKeyAddCmd() *cobra.Command {
	var (
		keyFile  string
		fromLocal bool
		title    string
		readOnly bool
	)

	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add an SSH public key to the authenticated user",
		Long: `Add an SSH public key from a file or from the local machine.

Use --from-local to read the first available public key from ~/.ssh/
(id_ed25519.pub, id_rsa.pub, id_ecdsa.pub). Use --key-file to specify a path.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			keyContent, source, err := resolveSSHPublicKey(keyFile, fromLocal)
			if err != nil {
				return err
			}

			if title == "" {
				host, _ := os.Hostname()
				title = fmt.Sprintf("%s (%s)", host, filepath.Base(source))
			}

			client, err := newClient(cmd)
			if err != nil {
				return err
			}

			key, resp, err := client.CreatePublicKey(forgejo.CreateKeyOption{
				Title:    title,
				Key:      keyContent,
				ReadOnly: readOnly,
			})
			if err != nil {
				return reportAPIError(err, resp)
			}

			if jsonOutput {
				return printJSON(key)
			}

			printLine("Added SSH key: %s", key.Title)
			printLine("Fingerprint:   %s", key.Fingerprint)
			printLine("Source file:   %s", source)
			return nil
		},
	}

	cmd.Flags().StringVar(&keyFile, "key-file", "", "Path to a public key file")
	cmd.Flags().BoolVar(&fromLocal, "from-local", true, "Use the first available public key from ~/.ssh")
	cmd.Flags().StringVar(&title, "title", "", "Key title (default: hostname + filename)")
	cmd.Flags().BoolVar(&readOnly, "read-only", false, "Grant read-only access")

	return cmd
}

func resolveSSHPublicKey(keyFile string, fromLocal bool) (content, source string, err error) {
	if keyFile != "" {
		data, readErr := os.ReadFile(keyFile)
		if readErr != nil {
			return "", "", configErr("read key file %q: %v", keyFile, readErr)
		}
		return strings.TrimSpace(string(data)), keyFile, nil
	}

	if !fromLocal {
		return "", "", configErr("specify --key-file or use --from-local (default)")
	}

	home, homeErr := os.UserHomeDir()
	if homeErr != nil {
		return "", "", configErr("home directory: %v", homeErr)
	}

	for _, name := range defaultSSHKeyPaths {
		path := filepath.Join(home, ".ssh", name)
		data, readErr := os.ReadFile(path)
		if readErr == nil {
			return strings.TrimSpace(string(data)), path, nil
		}
	}

	return "", "", configErr("no SSH public key found in ~/.ssh (tried: %s)", strings.Join(defaultSSHKeyPaths, ", "))
}
