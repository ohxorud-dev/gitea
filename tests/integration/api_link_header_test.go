// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"net/http"
	"testing"

	activities_model "gitea.dev/models/activities"
	asymkey_model "gitea.dev/models/asymkey"
	auth_model "gitea.dev/models/auth"
	"gitea.dev/models/db"
	deploykey_model "gitea.dev/models/deploykey"
	issues_model "gitea.dev/models/issues"
	repo_model "gitea.dev/models/repo"
	webhook_model "gitea.dev/models/webhook"
	"gitea.dev/modules/setting"
	api "gitea.dev/modules/structs"
	"gitea.dev/modules/test"
	"gitea.dev/tests"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPIListLinkHeader(t *testing.T) {
	defer tests.PrepareTestEnv(t)()
	defer test.MockVariableValue(&setting.Git.CommitsRangeSize, 1)() // page size of the wiki revisions

	require.NoError(t, db.Insert(t.Context(),
		[]*activities_model.Action{{UserID: 1, ActUserID: 1, RepoID: 1}, {UserID: 1, ActUserID: 1, RepoID: 1}, {UserID: 3, ActUserID: 1, RepoID: 1}, {UserID: 3, ActUserID: 1, RepoID: 1}},
		[]*asymkey_model.GPGKey{{OwnerID: 1, KeyID: "A"}, {OwnerID: 1, KeyID: "B"}},
		[]*auth_model.OAuth2Application{{UID: 1, ClientID: "a"}, {UID: 1, ClientID: "b"}},
		[]*deploykey_model.DeployKey{{RepoID: 1, Name: "a", KeyType: deploykey_model.KeyTypeToken}, {RepoID: 1, Name: "b", KeyType: deploykey_model.KeyTypeToken}},
		[]*issues_model.IssueWatch{{IssueID: 1, UserID: 1, IsWatching: true}, {IssueID: 1, UserID: 2, IsWatching: true}},
		[]*issues_model.Reaction{{IssueID: 1, UserID: 1, Type: "heart"}, {IssueID: 1, UserID: 2, Type: "heart"}},
		[]*repo_model.Collaboration{{RepoID: 1, UserID: 4}, {RepoID: 1, UserID: 5}},
		[]*repo_model.PushMirror{{RepoID: 1}, {RepoID: 1}},
		[]*repo_model.Star{{RepoID: 1, UID: 1}, {RepoID: 1, UID: 2}},
		[]*webhook_model.Webhook{{RepoID: 1, Events: "{}"}, {RepoID: 1, Events: "{}"}},
	))
	req := NewRequestWithJSON(t, "PATCH", "/api/v1/repos/user2/repo1/wiki/page/Home", &api.CreateWikiPageOptions{ContentBase64: "bmV3"}).AddBasicAuth("user1")
	MakeRequest(t, req, http.StatusOK)

	for _, path := range []string{
		"/admin/cron",
		"/orgs/org3/activities/feeds",
		"/orgs/org3/labels",
		"/repos/user2/repo1/activities/feeds",
		"/repos/user2/repo1/collaborators",
		"/repos/user2/repo1/hooks",
		"/repos/user2/repo1/issues/1/reactions",
		"/repos/user2/repo1/issues/1/subscriptions",
		"/repos/user2/repo1/issues/1/timeline",
		"/repos/user2/repo1/issues/2/times",
		"/repos/user2/repo1/issues/comments",
		"/repos/user2/repo1/keys",
		"/repos/user2/repo1/labels",
		"/repos/user2/repo1/milestones",
		"/repos/user2/repo1/pulls/2/reviews",
		"/repos/user2/repo1/push_mirrors",
		"/repos/user2/repo1/stargazers",
		"/repos/user2/repo1/subscribers",
		"/repos/user2/repo1/times",
		"/repos/user2/repo1/topics",
		"/repos/user2/repo1/wiki/revisions/Home",
		"/repos/user2/repo-release/tags",
		"/topics/search",
		"/user/applications/oauth2",
		"/user/gpg_keys",
		"/users/user1/activities/feeds",
		"/users/user1/tokens",
	} {
		resp := MakeRequest(t, NewRequest(t, "GET", "/api/v1"+path+"?limit=1").AddBasicAuth("user1"), http.StatusOK)
		assert.Contains(t, resp.Header().Get("Link"), `page=2>; rel="next"`, path)
		assert.Contains(t, resp.Header().Get("Link"), "page="+resp.Header().Get("X-Total-Count")+`>; rel="last"`, path)
	}
}
