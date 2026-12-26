// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package org

import (
	"testing"

	actions_model "gitea.dev/models/actions"
	activities_model "gitea.dev/models/activities"
	auth_model "gitea.dev/models/auth"
	"gitea.dev/models/db"
	issues_model "gitea.dev/models/issues"
	"gitea.dev/models/organization"
	packages_model "gitea.dev/models/packages"
	access_model "gitea.dev/models/perm/access"
	project_model "gitea.dev/models/project"
	repo_model "gitea.dev/models/repo"
	"gitea.dev/models/unittest"
	user_model "gitea.dev/models/user"
	"gitea.dev/models/webhook"
	"gitea.dev/modules/structs"
	"gitea.dev/modules/util"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	unittest.MainTest(m)
}

func TestOrg(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())

	t.Run("UpdateOrgEmailAddress", func(t *testing.T) {
		org := unittest.AssertExistsAndLoadBean(t, &organization.Organization{ID: 3})
		originalEmail := org.Email

		require.NoError(t, UpdateOrgEmailAddress(t.Context(), org, nil))
		unittest.AssertExistsAndLoadBean(t, &organization.Organization{ID: 3, Email: originalEmail})

		newEmail := "contact@org3.example.com"
		require.NoError(t, UpdateOrgEmailAddress(t.Context(), org, &newEmail))
		unittest.AssertExistsAndLoadBean(t, &organization.Organization{ID: 3, Email: newEmail})

		invalidEmail := "invalid email"
		err := UpdateOrgEmailAddress(t.Context(), org, &invalidEmail)
		require.ErrorIs(t, err, util.ErrInvalidArgument)
		unittest.AssertExistsAndLoadBean(t, &organization.Organization{ID: 3, Email: newEmail})

		require.NoError(t, UpdateOrgEmailAddress(t.Context(), org, new("")))
		org = unittest.AssertExistsAndLoadBean(t, &organization.Organization{ID: 3, Email: ""})
		assert.Empty(t, org.Email)
	})

	t.Run("DeleteOrganization", func(t *testing.T) {
		require.NoError(t, db.Insert(t.Context(), &issues_model.Review{Type: issues_model.ReviewTypeRequest, IssueID: 20, ReviewerTeamID: 3}))

		org := unittest.AssertExistsAndLoadBean(t, &organization.Organization{ID: 6})
		group, err := actions_model.CreateRunnerGroup(t.Context(), org.ID, "gpu")
		require.NoError(t, err)
		require.NoError(t, db.Insert(t.Context(), &actions_model.ActionRunnerAccess{GroupID: group.ID, RepoID: 1}))

		app, err := auth_model.CreateOAuth2Application(t.Context(), auth_model.CreateOAuth2ApplicationOptions{Name: "org-app", UserID: org.ID})
		require.NoError(t, err)
		grant, err := app.CreateGrant(t.Context(), 4, "")
		require.NoError(t, err)

		hook := &webhook.Webhook{OwnerID: org.ID, URL: "http://localhost/hook", Events: "{}"}
		require.NoError(t, webhook.CreateWebhook(t.Context(), hook))
		project := &project_model.Project{OwnerID: org.ID, Title: "org-project", Type: project_model.TypeOrganization, TemplateType: project_model.TemplateTypeBasicKanban}
		require.NoError(t, project_model.NewProject(t.Context(), project))
		ownedBeans := []any{
			&webhook.HookTask{HookID: hook.ID},
			&project_model.ProjectIssue{ProjectID: project.ID, IssueID: 1},
			&actions_model.ActionTasksVersion{OwnerID: org.ID},
			&actions_model.ActionVariable{OwnerID: org.ID, Name: "VAR"},
			&activities_model.Action{UserID: org.ID},
			&issues_model.Label{OrgID: org.ID, Name: "org-label"},
			&packages_model.PackageCleanupRule{OwnerID: org.ID},
			&repo_model.Redirect{OwnerID: org.ID, LowerName: "old-repo"},
			&repo_model.Collaboration{UserID: org.ID, RepoID: 1},
			&access_model.Access{UserID: org.ID, RepoID: 1},
			&user_model.Redirect{RedirectUserID: org.ID, LowerName: "old-org"},
		}
		require.NoError(t, db.Insert(t.Context(), ownedBeans...))
		follower := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 4})
		require.NoError(t, user_model.FollowUser(t.Context(), follower, org.AsUser()))
		require.NoError(t, repo_model.CreatePendingRepositoryTransfer(t.Context(), follower, org.AsUser(), 1, nil, true))

		assert.NoError(t, DeleteOrganization(t.Context(), org, false))
		for _, bean := range append(ownedBeans, hook, project, &project_model.Column{ProjectID: project.ID}, &user_model.Follow{FollowID: org.ID}, &repo_model.RepoTransfer{RepoID: 1}) {
			unittest.AssertNotExistsBean(t, bean)
		}
		assert.Equal(t, follower.NumFollowing, unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: follower.ID}).NumFollowing)
		assert.Equal(t, repo_model.RepositoryReady, unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1}).Status)
		unittest.AssertNotExistsBean(t, &actions_model.ActionRunnerGroup{ID: group.ID})
		unittest.AssertNotExistsBean(t, &actions_model.ActionRunnerAccess{GroupID: group.ID})
		unittest.AssertNotExistsBean(t, &organization.Organization{ID: 6})
		unittest.AssertNotExistsBean(t, &organization.OrgUser{OrgID: 6})
		unittest.AssertNotExistsBean(t, &organization.Team{OrgID: 6})
		unittest.AssertNotExistsBean(t, &auth_model.OAuth2Grant{ID: grant.ID})
		unittest.AssertNotExistsBean(t, &issues_model.Review{Type: issues_model.ReviewTypeRequest, ReviewerTeamID: 3})
		unittest.AssertExistsAndLoadBean(t, &issues_model.Review{Type: issues_model.ReviewTypeRequest, IssueID: 20, ReviewerTeamID: 5})

		org = unittest.AssertExistsAndLoadBean(t, &organization.Organization{ID: 3})
		err = DeleteOrganization(t.Context(), org, false)
		assert.Error(t, err)
		assert.True(t, repo_model.IsErrUserOwnRepos(err))

		user := unittest.AssertExistsAndLoadBean(t, &organization.Organization{ID: 5})
		assert.Error(t, DeleteOrganization(t.Context(), user, false))
		unittest.CheckConsistencyFor(t, &user_model.User{}, &organization.Team{})
	})

	t.Run("ChangeVisibilityWithUserFork", func(t *testing.T) {
		// org 19 has a repository 27 which has a forked repository 29 by user 20
		org := unittest.AssertExistsAndLoadBean(t, &organization.Organization{ID: 19})
		require.NoError(t, ChangeOrganizationVisibility(t.Context(), org, structs.VisibleTypePrivate))
		unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: org.ID, Visibility: structs.VisibleTypePrivate})
	})

	t.Run("ChangeVisibilityClearsWatchesAndStars", func(t *testing.T) {
		// org3 is a public organization owning the public repo32
		org := unittest.AssertExistsAndLoadBean(t, &organization.Organization{ID: 3})
		require.Equal(t, structs.VisibleTypePublic, org.Visibility)
		repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 32, OwnerID: org.ID})

		// an outside user watches and stars the repo while the org is still visible
		watcher := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 4})
		require.NoError(t, repo_model.WatchRepoAuto(t.Context(), watcher, repo, true))
		require.NoError(t, repo_model.StarRepo(t.Context(), watcher, repo, true))
		unittest.AssertExistsAndLoadBean(t, &repo_model.Watch{UserID: watcher.ID, RepoID: repo.ID})

		require.NoError(t, ChangeOrganizationVisibility(t.Context(), org, structs.VisibleTypePrivate))

		// making the org private must drop watches, not only stars, from users who can no longer see it
		unittest.AssertNotExistsBean(t, &repo_model.Watch{UserID: watcher.ID, RepoID: repo.ID})
		unittest.AssertNotExistsBean(t, &repo_model.Star{UID: watcher.ID, RepoID: repo.ID})
	})
}
