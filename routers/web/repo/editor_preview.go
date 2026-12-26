// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repo

import (
	"net/http"

	"gitea.dev/modules/markup"
	"gitea.dev/modules/setting"
	"gitea.dev/services/context"
	files_service "gitea.dev/services/repository/files"
)

func DiffPreviewPost(ctx *context.Context) {
	treePath := files_service.CleanGitTreePath(ctx.Repo.TreePath)
	if treePath == "" {
		ctx.HTTPError(http.StatusBadRequest, "file name to diff is invalid")
		return
	}

	entry, err := ctx.Repo.Commit.GetTreeEntryByPath(ctx, ctx.Repo.GitRepo, treePath)
	if err != nil {
		ctx.ServerErrorAuto(err)
		return
	} else if entry.IsDir() {
		ctx.HTTPError(http.StatusUnprocessableEntity)
		return
	}

	oldContent, err := entry.Blob(ctx.Repo.GitRepo).GetBlobContent(ctx, setting.UI.MaxDisplayFileSize)
	if err != nil {
		ctx.ServerErrorAuto(err)
		return
	}
	newContent := editorContentWithDominantLineEnding(ctx.FormString("content"), oldContent)
	canRichDiff := markup.IsInlineRenderedFile(treePath)
	if canRichDiff && ctx.FormString("display") == "rendered" {
		diffHTML, err := diffRichDiffEditorContent(ctx, treePath, newContent)
		respondRichDiff(ctx, diffHTML, err)
		return
	}

	diff, err := files_service.GetDiffPreview(ctx, ctx.Repo.Repository, ctx.Repo.BranchName, treePath, oldContent, newContent)
	if err != nil {
		ctx.ServerErrorAuto(err)
		return
	}

	if len(diff.Files) != 0 {
		if canRichDiff {
			diff.Files[0].RichDiffLink = ctx.Link + "?display=rendered"
		}
		ctx.Data["File"] = diff.Files[0]
	}

	ctx.HTML(http.StatusOK, tplEditDiffPreview)
}
