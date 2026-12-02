package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"
)

// client runs one model on Replicate's HTTP API: create a prediction, wait for it, and
// download what it made.
type client struct {
	api, token, model string
	poll, timeout     time.Duration
	http              http.Client
}

// prediction is the part of a Replicate prediction the client reads.
type prediction struct {
	ID     string          `json:"id"`
	Status string          `json:"status"`
	Output json.RawMessage `json:"output"`
	Error  any             `json:"error"`
}

// needed are the inputs the client sets. The model's schema is checked for them first, so
// a renamed field fails once, with the fields the model has, instead of 216 times.
var needed = []string{"prompt", "aspect_ratio", "output_format"}

// checkSchema reads the model's input schema and makes sure it takes what the client sends.
func (c *client) checkSchema(ctx context.Context) error {
	var model struct {
		LatestVersion struct {
			OpenAPISchema struct {
				Components struct {
					Schemas struct {
						Input struct {
							Properties map[string]json.RawMessage `json:"properties"`
						} `json:"Input"`
					} `json:"schemas"`
				} `json:"components"`
			} `json:"openapi_schema"`
		} `json:"latest_version"`
	}

	if err := c.do(ctx, http.MethodGet, c.api+"/v1/models/"+c.model, nil, &model); err != nil {
		return fmt.Errorf("read the schema of %s: %w", c.model, err)
	}

	props := model.LatestVersion.OpenAPISchema.Components.Schemas.Input.Properties

	var missing []string
	for _, name := range needed {
		if _, ok := props[name]; !ok {
			missing = append(missing, name)
		}
	}

	if len(missing) > 0 {
		have := make([]string, 0, len(props))
		for name := range props {
			have = append(have, name)
		}

		slices.Sort(have)

		return fmt.Errorf("%s takes no %v; its inputs are %v (adjust the input in replicate.go)", c.model, missing, have)
	}

	return nil
}

// generate makes one photo from prompt and writes it to path.
func (c *client) generate(ctx context.Context, prompt, path string) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	input := map[string]any{"input": map[string]any{
		"prompt":        prompt,
		"aspect_ratio":  "3:4",
		"output_format": "jpg",
	}}

	var p prediction
	if err := c.do(ctx, http.MethodPost, c.api+"/v1/models/"+c.model+"/predictions", input, &p); err != nil {
		return err
	}

	for !final(p.Status) {
		select {
		case <-ctx.Done():
			return fmt.Errorf("prediction %s still %s: %w", p.ID, p.Status, ctx.Err())
		case <-time.After(c.poll):
		}

		if err := c.do(ctx, http.MethodGet, c.api+"/v1/predictions/"+p.ID, nil, &p); err != nil {
			return err
		}
	}

	if p.Status != "succeeded" {
		return fmt.Errorf("prediction %s %s: %v", p.ID, p.Status, p.Error)
	}

	url, err := firstURL(p.Output)
	if err != nil {
		return fmt.Errorf("prediction %s: %w", p.ID, err)
	}

	return c.download(ctx, url, path)
}

func final(status string) bool {
	return status == "succeeded" || status == "failed" || status == "canceled"
}

// firstURL reads a prediction's output: one URL, or a list of them.
func firstURL(output json.RawMessage) (string, error) {
	var one string
	if err := json.Unmarshal(output, &one); err == nil && one != "" {
		return one, nil
	}

	var many []string
	if err := json.Unmarshal(output, &many); err == nil && len(many) > 0 {
		return many[0], nil
	}

	return "", fmt.Errorf("no file in the output %s", output)
}

// download writes the file at url to path, through a temporary file, so an interrupted run
// never leaves half a photo that the next run would take for done.
func (c *client) download(ctx context.Context, url, path string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+c.token)

	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: %s", url, res.Status)
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".photo-*")
	if err != nil {
		return err
	}

	if _, err := io.Copy(tmp, res.Body); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())

		return err
	}

	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmp.Name())

		return err
	}

	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		_ = os.Remove(tmp.Name())

		return err
	}

	return os.Rename(tmp.Name(), path)
}

// do sends one API request and decodes the answer into out. A throttled request (429) is
// retried after the time Replicate asks for, or with a growing backoff.
func (c *client) do(ctx context.Context, method, url string, body, out any) error {
	var payload []byte

	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return err
		}
	}

	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(payload))
		if err != nil {
			return err
		}

		req.Header.Set("Authorization", "Bearer "+c.token)

		if body != nil {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Prefer", "wait=60")
		}

		res, err := c.http.Do(req)
		if err != nil {
			return err
		}

		text, err := io.ReadAll(res.Body)
		_ = res.Body.Close()

		if err != nil {
			return err
		}

		switch {
		case res.StatusCode == http.StatusTooManyRequests && attempt < 6:
			wait := time.Duration(1<<attempt) * time.Second
			if s, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil {
				wait = time.Duration(s) * time.Second
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
			}

			continue
		case res.StatusCode >= 300:
			return fmt.Errorf("%s %s: %s: %s", method, url, res.Status, bytes.TrimSpace(text))
		}

		if err := json.Unmarshal(text, out); err != nil {
			return errors.Join(fmt.Errorf("%s %s: unexpected answer", method, url), err)
		}

		return nil
	}
}
