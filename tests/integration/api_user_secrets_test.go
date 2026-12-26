// Copyright 2023 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"net/http"
	"testing"

	auth_model "gitea.dev/models/auth"
	api "gitea.dev/modules/structs"
	"gitea.dev/tests"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPIUserSecrets(t *testing.T) {
	defer tests.PrepareTestEnv(t)()

	session := loginUser(t, "user1")
	token := getTokenForLoggedInUser(t, session, auth_model.AccessTokenScopeWriteUser)

	t.Run("Create", func(t *testing.T) {
		cases := []struct {
			Name           string
			ExpectedStatus int
		}{
			{
				Name:           "",
				ExpectedStatus: http.StatusMethodNotAllowed,
			},
			{
				Name:           "-",
				ExpectedStatus: http.StatusBadRequest,
			},
			{
				Name:           "_",
				ExpectedStatus: http.StatusCreated,
			},
			{
				Name:           "secret",
				ExpectedStatus: http.StatusCreated,
			},
			{
				Name:           "2secret",
				ExpectedStatus: http.StatusBadRequest,
			},
			{
				Name:           "GITEA_secret",
				ExpectedStatus: http.StatusBadRequest,
			},
			{
				Name:           "GITHUB_secret",
				ExpectedStatus: http.StatusBadRequest,
			},
		}

		for _, c := range cases {
			req := NewRequestWithJSON(t, "PUT", "/api/v1/user/actions/secrets/"+c.Name, api.CreateOrUpdateSecretOption{
				Data: "data",
			}).AddTokenAuth(token)
			MakeRequest(t, req, c.ExpectedStatus)
		}

		listURL := "/api/v1/user/actions/secrets?limit=1"
		resp := MakeRequest(t, NewRequest(t, "GET", listURL).AddTokenAuth(token), http.StatusOK)
		assert.Equal(t, "2", resp.Header().Get("X-Total-Count"))
		secrets := DecodeJSON(t, resp, []*api.Secret{})
		require.Len(t, secrets, 1)
		assert.Contains(t, []string{"SECRET", "_"}, secrets[0].Name)

		otherToken := getUserToken(t, "user2", auth_model.AccessTokenScopeReadUser)
		resp = MakeRequest(t, NewRequest(t, "GET", listURL).AddTokenAuth(otherToken), http.StatusOK)
		assert.Empty(t, DecodeJSON(t, resp, []*api.Secret{}))

		secretURL := "/api/v1/user/actions/secrets/secret"
		resp = MakeRequest(t, NewRequest(t, "GET", secretURL).AddTokenAuth(token), http.StatusOK)
		assert.Equal(t, "SECRET", DecodeJSON(t, resp, &api.Secret{}).Name)
		MakeRequest(t, NewRequest(t, "GET", secretURL).AddTokenAuth(otherToken), http.StatusNotFound)
	})

	t.Run("Update", func(t *testing.T) {
		name := "update_secret"
		url := "/api/v1/user/actions/secrets/" + name

		req := NewRequestWithJSON(t, "PUT", url, api.CreateOrUpdateSecretOption{
			Data: "initial",
		}).AddTokenAuth(token)
		MakeRequest(t, req, http.StatusCreated)

		req = NewRequestWithJSON(t, "PUT", url, api.CreateOrUpdateSecretOption{
			Data: "changed",
		}).AddTokenAuth(token)
		MakeRequest(t, req, http.StatusNoContent)
	})

	t.Run("Delete", func(t *testing.T) {
		name := "delete_secret"
		url := "/api/v1/user/actions/secrets/" + name

		req := NewRequestWithJSON(t, "PUT", url, api.CreateOrUpdateSecretOption{
			Data: "initial",
		}).AddTokenAuth(token)
		MakeRequest(t, req, http.StatusCreated)

		req = NewRequest(t, "DELETE", url).
			AddTokenAuth(token)
		MakeRequest(t, req, http.StatusNoContent)

		req = NewRequest(t, "DELETE", url).
			AddTokenAuth(token)
		MakeRequest(t, req, http.StatusNotFound)
	})
}
