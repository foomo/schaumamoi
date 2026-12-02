package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/foomo/schaumamoi/pkg/internal/mock/catalog"
)

// FragmentSuffix ends every prompt fragment's file name: <image name>.prompt-fragment.md.
const FragmentSuffix = ".prompt-fragment.md"

//go:embed prompt.tmpl
var promptSource string

// system is the system prompt: prompt.tmpl, parsed once.
var system = template.Must(template.New("prompt").Parse(promptSource))

type config struct {
	dir, model, only string
	dryRun           bool
	limit            int
	concurrency      int

	api, token    string
	out           io.Writer
	poll, timeout time.Duration
}

// job is one photo to generate: the product, its image name, and its full prompt.
type job struct {
	name   string // the image name, e.g. dress_01
	item   catalog.Item
	prompt string
}

type summary struct {
	generated, skipped, failed int
}

// kinds is what one product of each category is called in a prompt.
var kinds = map[string]string{
	catalog.CategoryDresses:  "dress",
	catalog.CategoryTrousers: "trousers",
	catalog.CategoryCushions: "cushion",
	catalog.CategoryLamps:    "lamp",
	catalog.CategoryVases:    "vase",
}

// run generates the missing photos as cfg says, or in a dry run only lists them.
func run(ctx context.Context, cfg config) (summary, error) {
	var s summary

	jobs, skipped, err := plan(cfg)
	if err != nil {
		return s, err
	}

	s.skipped = skipped

	if cfg.dryRun {
		for _, j := range jobs {
			fmt.Fprintf(cfg.out, "== %s (%s)\n%s\n", j.name, j.item.ItemName, j.prompt)
		}

		fmt.Fprintf(cfg.out, "dry run: %d to generate, %d already there\n", len(jobs), skipped)

		return s, nil
	}

	if len(jobs) == 0 {
		fmt.Fprintf(cfg.out, "nothing to generate, %d already there\n", skipped)

		return s, nil
	}

	if cfg.token == "" {
		return s, errors.New("REPLICATE_API_TOKEN is not set: get a token at https://replicate.com/account/api-tokens and export it, or use --dry-run")
	}

	c := &client{api: cfg.api, token: cfg.token, model: cfg.model, poll: cfg.poll, timeout: cfg.timeout}
	if err := c.checkSchema(ctx); err != nil {
		return s, err
	}

	var (
		mu    sync.Mutex
		queue = make(chan job)
		wg    sync.WaitGroup
	)

	for range max(1, cfg.concurrency) {
		wg.Go(func() {
			for j := range queue {
				start := time.Now()
				err := c.generate(ctx, j.prompt, filepath.Join(cfg.dir, j.name+".jpg"))

				mu.Lock()
				if err != nil {
					s.failed++
					fmt.Fprintf(cfg.out, "failed    %s (%s): %v\n", j.name, j.item.ItemName, err)
				} else {
					s.generated++
					fmt.Fprintf(cfg.out, "generated %s (%s) in %s\n", j.name, j.item.ItemName, time.Since(start).Round(time.Second))
				}
				mu.Unlock()
			}
		})
	}

	for _, j := range jobs {
		select {
		case queue <- j:
		case <-ctx.Done():
		}
	}

	close(queue)
	wg.Wait()

	fmt.Fprintf(cfg.out, "%d generated, %d already there, %d failed\n", s.generated, s.skipped, s.failed)

	return s, ctx.Err()
}

// plan is the photos to generate, in image name order: every fragment without a photo,
// matching --only, up to --limit. It also counts the photos already there.
func plan(cfg config) ([]job, int, error) {
	paths, err := filepath.Glob(filepath.Join(cfg.dir, "*"+FragmentSuffix))
	if err != nil {
		return nil, 0, err
	}

	if len(paths) == 0 {
		return nil, 0, fmt.Errorf("no *%s in %s", FragmentSuffix, cfg.dir)
	}

	slices.Sort(paths)

	byName := map[string]catalog.Item{}
	for _, item := range catalog.All() {
		byName[strings.ToLower(item.ItemID)] = item
	}

	var (
		jobs    []job
		skipped int
	)

	for _, path := range paths {
		name := strings.TrimSuffix(filepath.Base(path), FragmentSuffix)

		item, ok := byName[name]
		if !ok {
			return nil, 0, fmt.Errorf("%s: no product %s in the catalog", path, strings.ToUpper(name))
		}

		if cfg.only != "" {
			if match, err := filepath.Match(cfg.only, name); err != nil || !match {
				continue
			}
		}

		if _, err := os.Stat(filepath.Join(cfg.dir, name+".jpg")); err == nil {
			skipped++

			continue
		}

		if cfg.limit > 0 && len(jobs) == cfg.limit {
			continue
		}

		fragment, err := os.ReadFile(path)
		if err != nil {
			return nil, 0, err
		}

		prompt, err := render(item, strings.TrimSpace(string(fragment)))
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", name, err)
		}

		jobs = append(jobs, job{name: name, item: item, prompt: prompt})
	}

	return jobs, skipped, nil
}

// render is the full prompt for one product: the system prompt around its fragment.
func render(item catalog.Item, fragment string) (string, error) {
	if fragment == "" {
		return "", errors.New("empty prompt fragment")
	}

	var b strings.Builder

	err := system.Execute(&b, map[string]string{
		"Name":       item.ItemName,
		"Kind":       kinds[item.Category()],
		"Department": item.ItemCategory,
		"Category":   item.Category(),
		"Occasion":   item.Occasion(),
		"Fragment":   fragment,
	})

	return strings.TrimSpace(b.String()), err
}
