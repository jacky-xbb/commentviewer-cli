// Package viewer provides helpers for reading exported social comment CSVs
// from https://commentviewer.net/ and https://commentviewer.net/tiktok-comment-viewer
// workflows.
//
// Homepage: https://commentviewer.net/
package viewer

// Comment represents a single exported social comment row.
type Comment struct {
	Author string
	Text   string
}
