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
	"github.com/foomo/schaumamoi/pkg/internal/mock/persona"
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

// job is one photo to generate: its image name, what it shows, and its full prompt.
type job struct {
	name   string // the image name, e.g. dress_01 or persona_kate
	title  string // the product or persona, for the log
	prompt string
}

// subject is what a photo shows, a product or a persona: its name for the log, and what
// the system prompt is told about it.
type subject struct {
	title string
	data  map[string]string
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
			fmt.Fprintf(cfg.out, "== %s (%s)\n%s\n", j.name, j.title, j.prompt)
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
					fmt.Fprintf(cfg.out, "failed    %s (%s): %v\n", j.name, j.title, err)
				} else {
					s.generated++
					fmt.Fprintf(cfg.out, "generated %s (%s) in %s\n", j.name, j.title, time.Since(start).Round(time.Second))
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

	byName := subjects()

	var (
		jobs    []job
		skipped int
	)

	for _, path := range paths {
		name := strings.TrimSuffix(filepath.Base(path), FragmentSuffix)

		sub, ok := byName[name]
		if !ok {
			return nil, 0, fmt.Errorf("%s: no product or persona %s", path, name)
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

		prompt, err := render(sub, strings.TrimSpace(string(fragment)))
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", name, err)
		}

		jobs = append(jobs, job{name: name, title: sub.title, prompt: prompt})
	}

	return jobs, skipped, nil
}

// subjects is everything that can have a photo, by image name: every product, with its
// kind, department, category and occasion, and every persona, with her description.
func subjects() map[string]subject {
	out := map[string]subject{}

	for _, item := range catalog.All() {
		out[imageName(item.ImagePath())] = subject{title: item.ItemName, data: map[string]string{
			"Name":       item.ItemName,
			"Kind":       kinds[item.Category()],
			"Department": item.ItemCategory,
			"Category":   item.Category(),
			"Occasion":   item.Occasion(),
		}}
	}

	for _, p := range persona.All() {
		out[imageName(p.ImagePath())] = subject{title: p.Name, data: map[string]string{
			"Name":        p.Name,
			"Kind":        "persona",
			"Description": p.Description,
		}}
	}

	return out
}

// imageName is an image's name without its directory and extension: images/dress_01.svg
// is dress_01.
func imageName(path string) string {
	return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
}

// render is the full prompt for one photo: the system prompt around its fragment.
func render(sub subject, fragment string) (string, error) {
	if fragment == "" {
		return "", errors.New("empty prompt fragment")
	}

	data := map[string]string{"Fragment": fragment}
	for k, v := range sub.data {
		data[k] = v
	}

	var b strings.Builder
	err := system.Execute(&b, data)

	return strings.TrimSpace(b.String()), err
}
