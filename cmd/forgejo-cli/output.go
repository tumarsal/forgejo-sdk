// Copyright 2026 Marat Tukhbatullin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	forgejo "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3"
)

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func newTabWriter() *tabwriter.Writer {
	return tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
}

func printTable(headers []string, rows [][]string) error {
	w := newTabWriter()
	if _, err := fmt.Fprintln(w, strings.Join(headers, "\t")); err != nil {
		return err
	}
	for _, row := range rows {
		if _, err := fmt.Fprintln(w, strings.Join(row, "\t")); err != nil {
			return err
		}
	}
	return w.Flush()
}

func printLine(format string, args ...any) {
	fmt.Fprintf(os.Stdout, format+"\n", args...)
}

func reportAPIError(err error, _ *forgejo.Response) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("api: %w", err)
}
