// Command photos generates photorealistic product photos for the test shop on
// replicate.com, as an alternative to the SVGs the catalog draws.
//
// Every product has a prompt fragment, testdata/images/<id>.prompt-fragment.md, that
// describes only the product. prompt.tmpl, next to this file, is the system prompt: it
// wraps each fragment into the full prompt and is the one place that says how every photo
// looks (fashion worn by a model, home pieces on their own). For every fragment without a
// <id>.jpg next to it, photos generates one, a few at a time, and writes it there. Run it
// again and it picks up where it left off: what exists is never generated twice.
//
// Replicate's token is read from REPLICATE_API_TOKEN, the name Replicate's own clients
// use:
//
//	REPLICATE_API_TOKEN=r8_… mise run photos -- --limit 3
//	REPLICATE_API_TOKEN=r8_… go run ./pkg/internal/mock/photos --only 'dress_0*'
//
// or, to keep it out of the shell history, in the git-ignored .mise.local.toml:
//
//	[env]
//	REPLICATE_API_TOKEN = "r8_…"
//
// Flags:
//
//	--dry-run        list what would be generated and print each full prompt; calls nothing
//	--limit n        generate at most n photos (0: all that are missing)
//	--only glob      only products whose image name matches, e.g. 'dress_0*' or 'home_1?'
//	--concurrency n  predictions in flight at once (default 8)
//	--model name     the Replicate model (default google/nano-banana-2.1)
//	--dir path       where the fragments and photos are (default the mock's testdata/images)
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"time"
)

func main() {
	cfg := config{
		api:     "https://api.replicate.com",
		token:   os.Getenv("REPLICATE_API_TOKEN"),
		out:     os.Stdout,
		poll:    2 * time.Second,
		timeout: 5 * time.Minute,
	}

	flag.BoolVar(&cfg.dryRun, "dry-run", false, "list what would be generated and print each prompt; calls nothing")
	flag.IntVar(&cfg.limit, "limit", 0, "generate at most n photos (0: all that are missing)")
	flag.StringVar(&cfg.only, "only", "", "only products whose image name matches this glob, e.g. 'dress_0*'")
	flag.IntVar(&cfg.concurrency, "concurrency", 8, "predictions in flight at once")
	flag.StringVar(&cfg.model, "model", "google/nano-banana-2.1", "the Replicate model")
	flag.StringVar(&cfg.dir, "dir", "", "where the prompt fragments and photos are (default the mock's testdata/images)")
	flag.Parse()

	if cfg.dir == "" {
		root, err := moduleRoot()
		if err != nil {
			fail(err)
		}

		cfg.dir = filepath.Join(root, "pkg", "internal", "mock", "testdata", "images")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	s, err := run(ctx, cfg)
	if err != nil {
		fail(err)
	}

	if s.failed > 0 {
		os.Exit(1)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "photos:", err)
	os.Exit(1)
}

// moduleRoot is the directory of the go.mod above the working directory.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod above the working directory: run it from the repository, or pass --dir")
		}

		dir = parent
	}
}
