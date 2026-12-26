// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repo

import (
	"net/http"

	user_model "gitea.dev/models/user"
	"gitea.dev/modules/git"
	"gitea.dev/modules/setting"
	api "gitea.dev/modules/structs"
	"gitea.dev/modules/util"
	"gitea.dev/routers/api/v1/utils"
	"gitea.dev/services/context"
	"gitea.dev/services/convert"
	git_service "gitea.dev/services/git"
	"gitea.dev/services/gitdiff"
)

// CompareDiff compare two branches or commits
func CompareDiff(ctx *context.APIContext) {
	// swagger:operation GET /repos/{owner}/{repo}/compare/{basehead} repository repoCompareDiff
	// ---
	// summary: Get commit comparison information
	// description: |
	//   By default returns JSON commit comparison information. The raw diff or patch can be
	//   requested with the `output` query parameter set to `diff` or `patch` respectively.
	// produces:
	// - application/json
	// - text/plain
	// parameters:
	// - name: owner
	//   in: path
	//   description: owner of the repo
	//   type: string
	//   required: true
	// - name: repo
	//   in: path
	//   description: name of the repo
	//   type: string
	//   required: true
	// - name: basehead
	//   in: path
	//   description: compare two refs as `base...head` (or `base..head`); refs may be branches, tags, full or short SHAs (including branch names that contain slashes), optionally with a `^` or `~N` revision suffix.
	//   type: string
	//   required: true
	// - name: output
	//   in: query
	//   description: return the raw comparison as `diff` or `patch` instead of JSON
	//   type: string
	//   enum:
	//   - diff
	//   - patch
	// - name: verification
	//   in: query
	//   description: include verification for every commit (disable for speedup, default 'true')
	//   type: boolean
	// - name: files
	//   in: query
	//   description: include a list of affected files for every commit in `commits` and, on the first page, the files changed between base and head in `files` (disable for speedup, default 'true')
	//   type: boolean
	// - name: page
	//   in: query
	//   description: page number of commits to return (1-based); all commits are returned if both `page` and `limit` are omitted
	//   type: integer
	// - name: limit
	//   in: query
	//   description: page size of commits
	//   type: integer
	// responses:
	//   "200":
	//     "$ref": "#/responses/Compare"
	//   default:
	//     "$ref": "#/responses/error"

	if ctx.Repo.GitRepo == nil {
		var err error
		ctx.Repo.GitRepo, err = git.RepositoryFromRequestContext(ctx, ctx.Repo.Repository)
		if err != nil {
			ctx.APIErrorInternal(err)
			return
		}
	}

	compareInfo, closer := parseCompareInfo(ctx, ctx.PathParam("*"))
	if ctx.Written() {
		return
	}
	defer closer()

	// ?output=diff|patch returns the raw output, otherwise the JSON comparison is returned.
	switch ctx.FormString("output") {
	case "diff":
		downloadCompareDiffOrPatch(ctx, compareInfo, false)
		return
	case "patch":
		downloadCompareDiffOrPatch(ctx, compareInfo, true)
		return
	}

	verification := ctx.FormString("verification") == "" || ctx.FormBool("verification")
	files := ctx.FormString("files") == "" || ctx.FormBool("files")

	commits := compareInfo.Commits
	totalCommits := len(commits)
	if ctx.FormString("page") != "" || ctx.FormString("limit") != "" { // unpaginated by default for existing clients
		listOptions := utils.GetListOptions(ctx)
		commits = util.PaginateSlice(commits, listOptions.Page, listOptions.PageSize)
		ctx.SetLinkHeader(int64(totalCommits), listOptions.PageSize)
	}
	ctx.SetTotalCountHeader(int64(totalCommits))

	apiCommits := make([]*api.Commit, 0, len(commits))
	userCache := make(map[string]*user_model.User)

	var mergeBaseCommit *api.Commit
	if compareInfo.MergeBase != "" {
		commit, err := compareInfo.HeadGitRepo.GetCommit(ctx, compareInfo.MergeBase)
		if err != nil {
			ctx.APIErrorInternal(err)
			return
		}
		mergeBaseCommit, err = convert.ToCommit(ctx, compareInfo.BaseRepo, compareInfo.BaseGitRepo, commit, userCache, convert.ToCommitOptions{Verification: verification})
		if err != nil {
			ctx.APIErrorInternal(err)
			return
		}
	}

	for _, commit := range commits {
		apiCommit, err := convert.ToCommit(
			ctx,
			compareInfo.HeadRepo,
			compareInfo.HeadGitRepo,
			commit,
			userCache,
			convert.ToCommitOptions{
				Stat:         true,
				Verification: verification,
				Files:        files,
			},
		)
		if err != nil {
			ctx.APIErrorInternal(err)
			return
		}
		apiCommits = append(apiCommits, apiCommit)
	}

	result := &api.Compare{
		TotalCommits:    totalCommits,
		Commits:         apiCommits,
		MergeBaseCommit: mergeBaseCommit,
	}
	if files && ctx.FormInt("page") <= 1 && compareInfo.CompareBase != "" { // only on the first page, like GitHub
		diff, err := gitdiff.GetDiffForAPI(ctx, compareInfo.HeadGitRepo, &gitdiff.DiffOptions{
			DiffCommonOptions: gitdiff.DiffCommonOptions{
				BeforeCommitID: compareInfo.CompareBase,
				AfterCommitID:  compareInfo.HeadCommitID,
			},
			MaxLines: 0, // the line contents are not needed, additions and deletions are counted anyway
			MaxFiles: setting.Git.MaxGitDiffFiles,
		})
		if err != nil {
			ctx.APIErrorInternal(err)
			return
		}
		result.FilesTruncated = diff.IsIncomplete
		result.Files = make([]*api.ChangedFile, 0, len(diff.Files))
		for _, file := range diff.Files {
			result.Files = append(result.Files, convert.ToChangedFile(file, compareInfo.HeadRepo, compareInfo.HeadCommitID))
		}
	}
	ctx.JSON(http.StatusOK, result)
}

// downloadCompareDiffOrPatch writes a comparison's raw diff or patch to the response.
func downloadCompareDiffOrPatch(ctx *context.APIContext, compareInfo *git_service.CompareInfo, patch bool) {
	ctx.Resp.Header().Set("Content-Type", "text/plain; charset=utf-8")
	compareArg := compareInfo.BaseCommitID + compareInfo.CompareSeparator + compareInfo.HeadCommitID

	var err error
	if patch {
		err = compareInfo.HeadGitRepo.GetPatch(ctx, compareArg, ctx.Resp)
	} else {
		err = compareInfo.HeadGitRepo.GetDiff(ctx, compareArg, ctx.Resp)
	}
	if err != nil {
		ctx.APIErrorInternal(err)
		return
	}
}
