// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repo

import (
	"errors"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"path"
	"strings"

	"gitea.dev/models/renderhelper"
	"gitea.dev/modules/charset"
	"gitea.dev/modules/git"
	"gitea.dev/modules/htmldiff"
	"gitea.dev/modules/markup"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/templates"
	"gitea.dev/modules/util"
	"gitea.dev/services/context"
)

const tplRichDiff templates.TplName = "repo/diff/rich_diff"

// RichDiff renders the changes between two versions of a markup file
func RichDiff(ctx *context.Context) {
	oldPath, newPath := ctx.FormString("old_path"), ctx.FormString("path")
	canRichDiff := func(treePath string) bool { return treePath == "" || markup.IsInlineRenderedFile(treePath) }
	if oldPath+newPath == "" || !canRichDiff(oldPath) || !canRichDiff(newPath) {
		ctx.JSONErrorNotFound()
		return
	}
	diffHTML, err := diffRichDiffFiles(ctx, oldPath, newPath)
	respondRichDiff(ctx, diffHTML, err)
}

func respondRichDiff(ctx *context.Context, diffHTML template.HTML, err error) {
	if errors.Is(err, util.ErrContentTooLarge) {
		err = util.ErrorWrapTranslatable(err, "repo.diff.file_suppressed")
	}
	if err != nil {
		ctx.JSONErrorAuto(err)
		return
	}
	ctx.Data["RichDiffHTML"] = diffHTML
	ctx.HTML(http.StatusOK, tplRichDiff)
}

func diffRichDiffFiles(ctx *context.Context, oldPath, newPath string) (template.HTML, error) {
	oldCommitID, oldHTML, err := renderRichDiffFile(ctx, ctx.FormString("before"), oldPath)
	if err != nil {
		return "", err
	}
	newCommitID, newHTML, err := renderRichDiffFile(ctx, ctx.FormString("after"), newPath)
	if err != nil {
		return "", err
	}
	return diffRichDiffHTML(ctx, oldHTML, newHTML, oldCommitID, newCommitID)
}

// diffRichDiffEditorContent compares a file of the current commit with its edited content
func diffRichDiffEditorContent(ctx *context.Context, treePath, content string) (template.HTML, error) {
	if int64(len(content)) >= setting.UI.MaxDisplayFileSize {
		return "", util.ErrContentTooLarge
	}
	commitID, oldHTML, err := renderRichDiffFile(ctx, ctx.Repo.CommitID, treePath)
	if err != nil {
		return "", err
	}
	newHTML, err := renderRichDiffContent(ctx, commitID, treePath, strings.NewReader(content))
	if err != nil {
		return "", err
	}
	return diffRichDiffHTML(ctx, oldHTML, newHTML, commitID)
}

func diffRichDiffHTML(ctx *context.Context, oldHTML, newHTML string, commitIDs ...string) (template.HTML, error) {
	diffHTML, err := htmldiff.Diff(oldHTML, newHTML, commitIDRemover(commitIDs...))
	if err != nil {
		return "", err
	}
	_, escaped := charset.EscapeControlHTML(diffHTML, ctx.Locale, charset.EscapeOptionsForView())
	return escaped, nil
}

func renderRichDiffFile(ctx *context.Context, commitRef, treePath string) (commitID, rendered string, _ error) {
	if commitRef == "" || treePath == "" {
		return "", "", nil
	}
	commit, err := ctx.Repo.GitRepo.GetCommit(ctx, commitRef)
	if err != nil {
		return "", "", err
	}
	blob, err := commit.GetBlobByPath(ctx, ctx.Repo.GitRepo, treePath)
	if err != nil {
		return "", "", err
	}
	if blob.Size(ctx) >= setting.UI.MaxDisplayFileSize {
		return "", "", util.ErrContentTooLarge
	}
	reader, err := blob.DataAsync(ctx)
	if err != nil {
		return "", "", err
	}
	defer reader.Close()

	commitID = commit.ID.String()
	rendered, err = renderRichDiffContent(ctx, commitID, treePath, reader)
	return commitID, rendered, err
}

func renderRichDiffContent(ctx *context.Context, commitID, treePath string, content io.Reader) (string, error) {
	rctx := renderhelper.NewRenderContextRepoFile(ctx, ctx.Repo.Repository, renderhelper.RepoFileOptions{
		CurrentRefSubURL: git.RefNameFromCommit(commitID).RefWebLinkPath(),
		CurrentTreePath:  path.Dir(treePath),
	}).WithRelativePath(treePath)

	var sb strings.Builder
	if err := markup.RenderWithRenderer(rctx, markup.DetectRendererTypeByFilename(treePath), charset.ToUTF8WithFallbackReader(content, charset.ConvertOpts{}), &sb); err != nil {
		return "", fmt.Errorf("renderRichDiffContent: %w", err)
	}
	return sb.String(), nil
}

// commitIDRemover makes links comparable, each version links to its own commit
func commitIDRemover(commitIDs ...string) func(string) string {
	var pairs []string
	for _, id := range commitIDs {
		if id != "" {
			pairs = append(pairs, id, "")
		}
	}
	return strings.NewReplacer(pairs...).Replace
}
