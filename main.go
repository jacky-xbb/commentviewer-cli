// Package main provides a lightweight CLI helper for working with exported
// social comment CSV files from https://commentviewer.net/ and
// https://commentviewer.net/youtube-comment-viewer workflows.
//
// Homepage: https://commentviewer.net/
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	url := flag.String("url", "", "Public TikTok, Instagram, or YouTube post URL")
	flag.Parse()
	if *url == "" {
		fmt.Fprintln(os.Stderr, "Usage: commentviewer-cli -url <post-url>")
		os.Exit(1)
	}
	fmt.Printf("Open https://commentviewer.net/ to inspect and export comments for: %s\n", *url)
}
