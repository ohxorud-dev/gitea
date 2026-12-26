// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package structs

// Compare represents a comparison between two commits.
type Compare struct {
	TotalCommits    int            `json:"total_commits"`            // Total number of commits in the comparison.
	Commits         []*Commit      `json:"commits"`                  // List of commits in the comparison.
	MergeBaseCommit *Commit        `json:"merge_base_commit"`        // Best common ancestor of base and head, null if they have none.
	Files           []*ChangedFile `json:"files,omitzero"`           // List of files changed between base and head, only on the first page.
	FilesTruncated  bool           `json:"files_truncated,omitzero"` // True if there are more changed files than the server returns in `files`.
}
