// Copyright 2026 Marat Tukhbatullin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package forgejo

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseCreatedOrganization(t *testing.T) {
	t.Parallel()

	t.Run("201 object with username", func(t *testing.T) {
		t.Parallel()
		org, err := parseCreatedOrganization(http.StatusCreated, []byte(`{"id":1,"username":"acme","full_name":"ACME"}`))
		require.NoError(t, err)
		assert.Equal(t, int64(1), org.ID)
		assert.Equal(t, "acme", org.UserName)
	})

	t.Run("201 object with name alias", func(t *testing.T) {
		t.Parallel()
		org, err := parseCreatedOrganization(http.StatusCreated, []byte(`{"id":2,"name":"acme","full_name":"ACME"}`))
		require.NoError(t, err)
		assert.Equal(t, "acme", org.UserName)
	})

	t.Run("422 validation errors", func(t *testing.T) {
		t.Parallel()
		_, err := parseCreatedOrganization(http.StatusUnprocessableEntity, []byte(`[{"field":"username","message":"already exists"}]`))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "username: already exists")
	})

	t.Run("200 empty array redirect hint", func(t *testing.T) {
		t.Parallel()
		_, err := parseCreatedOrganization(http.StatusOK, []byte(`[]`))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "organization list")
	})

	t.Run("200 object requires 201", func(t *testing.T) {
		t.Parallel()
		_, err := parseCreatedOrganization(http.StatusOK, []byte(`{"id":1,"username":"acme"}`))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "expected status 201")
	})
}
