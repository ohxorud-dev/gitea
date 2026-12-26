// Copyright 2019 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"net/http"
	"net/url"
	"testing"

	repo_model "gitea.dev/models/repo"
	"gitea.dev/models/unittest"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"
	"gitea.dev/tests"

	"github.com/stretchr/testify/assert"
)

func TestRepoWatch(t *testing.T) {
	onGiteaRun(t, func(t *testing.T, giteaURL *url.URL) {
		// Test round-trip auto-watch
		defer test.MockVariableValue(&setting.Service.AutoWatchOnChanges, true)()
		session := loginUser(t, "user2")
		unittest.AssertNotExistsBean(t, &repo_model.Watch{UserID: 2, RepoID: 3})
		testEditFile(t, session, "org3", "repo3", "master", "README.md", "Hello, World (Edited for watch)\n")
		unittest.AssertExistsAndLoadBean(t, &repo_model.Watch{UserID: 2, RepoID: 3, Mode: repo_model.WatchModeAuto})
	})
}

func TestSubscriptionsPageUnsubscribe(t *testing.T) {
	defer tests.PrepareTestEnv(t)()

	const unsubscribeURL = "/user2/repo1/issues/1/watch?watch=false"
	assertPage := func(session *TestSession, url string, hasIssue, hasButton bool) {
		doc := NewHTMLParser(t, session.MakeRequest(t, NewRequest(t, "GET", url), http.StatusOK).Body)
		assert.Equal(t, hasIssue, doc.Find(`#issue-list a.list-item-large-title[href="/user2/repo1/issues/1"]`).Length() == 1, url)
		assert.Equal(t, hasButton, doc.Find(`[data-fetch-url="`+unsubscribeURL+`"]`).Length() == 1, url)
	}
	const subscriptions = "/notifications/subscriptions?sort=oldest"
	author, owner := loginUser(t, "user1"), loginUser(t, "user2")
	assertPage(author, "/user2/repo1/issues", true, false)
	assertPage(author, subscriptions, true, true)

	author.MakeRequest(t, NewRequest(t, "POST", unsubscribeURL), http.StatusOK)
	assertPage(author, subscriptions, false, false)
	assertPage(owner, subscriptions, true, true)
}
