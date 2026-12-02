package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeReplicate stands in for Replicate: the model's schema, predictions that start, are
// polled and succeed (or fail, for prompts that say so), and the files they made.
type fakeReplicate struct {
	*httptest.Server

	inputs      []string // the schema's input properties
	mu          sync.Mutex
	prompts     []string
	inFlight    atomic.Int32
	maxInFlight atomic.Int32
	polls       map[string]int
}

func newFake(t *testing.T) *fakeReplicate {
	t.Helper()

	f := &fakeReplicate{inputs: []string{"aspect_ratio", "image_input", "output_format", "prompt"}, polls: map[string]int{}}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /v1/models/google/nano-banana-2.1", func(w http.ResponseWriter, r *http.Request) {
		props := map[string]any{}
		for _, in := range f.inputs {
			props[in] = map[string]any{}
		}

		writeJSON(w, map[string]any{"latest_version": map[string]any{"openapi_schema": map[string]any{
			"components": map[string]any{"schemas": map[string]any{"Input": map[string]any{"properties": props}}},
		}}})
	})

	mux.HandleFunc("POST /v1/models/google/nano-banana-2.1/predictions", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer token", r.Header.Get("Authorization"))
		assert.Equal(t, "wait=60", r.Header.Get("Prefer"))

		var body struct {
			Input map[string]string `json:"input"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "3:4", body.Input["aspect_ratio"])
		assert.Equal(t, "jpg", body.Input["output_format"])

		n := f.inFlight.Add(1)
		for {
			m := f.maxInFlight.Load()
			if n <= m || f.maxInFlight.CompareAndSwap(m, n) {
				break
			}
		}

		f.mu.Lock()
		f.prompts = append(f.prompts, body.Input["prompt"])
		id := fmt.Sprintf("p%d", len(f.prompts))
		f.mu.Unlock()

		if strings.Contains(body.Input["prompt"], "FAIL") {
			id += "-fails"
		}

		time.Sleep(20 * time.Millisecond) // a moment in flight, so concurrency shows
		writeJSON(w, map[string]any{"id": id, "status": "starting"})
	})

	mux.HandleFunc("GET /v1/predictions/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		f.mu.Lock()
		f.polls[id]++
		polls := f.polls[id]
		f.mu.Unlock()

		switch {
		case polls < 2:
			writeJSON(w, map[string]any{"id": id, "status": "processing"})
		case strings.HasSuffix(id, "-fails"):
			f.inFlight.Add(-1)
			writeJSON(w, map[string]any{"id": id, "status": "failed", "error": "the model refused"})
		default:
			f.inFlight.Add(-1)
			writeJSON(w, map[string]any{"id": id, "status": "succeeded", "output": []string{f.URL + "/files/" + id + ".jpg"}})
		}
	})

	mux.HandleFunc("GET /files/{name}", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer token", r.Header.Get("Authorization"))
		_, _ = w.Write([]byte("JPEG " + r.PathValue("name")))
	})

	f.Server = httptest.NewServer(mux)
	t.Cleanup(f.Close)

	return f
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// images is a directory with fragments for the given image names.
func images(t *testing.T, names ...string) string {
	t.Helper()

	dir := t.TempDir()
	for _, name := range names {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name+FragmentSuffix), []byte("A plain test product, "+name+".\n"), 0o644))
	}

	return dir
}

func testConfig(f *fakeReplicate, dir string) (config, *bytes.Buffer) {
	var out bytes.Buffer

	return config{
		dir: dir, model: "google/nano-banana-2.1", concurrency: 8,
		api: f.URL, token: "token", out: &out, poll: time.Millisecond, timeout: 5 * time.Second,
	}, &out
}

// TestGeneratesWhatIsMissing: a photo is generated for every fragment without one, polled
// until it succeeds and written next to its fragment; what is there is left alone.
func TestGeneratesWhatIsMissing(t *testing.T) {
	t.Parallel()

	f := newFake(t)
	dir := images(t, "dress_01", "trousers_02", "home_06")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "trousers_02.jpg"), []byte("mine"), 0o644))

	cfg, out := testConfig(f, dir)
	s, err := run(context.Background(), cfg)
	require.NoError(t, err)

	assert.Equal(t, summary{generated: 2, skipped: 1}, s, out.String())

	for _, name := range []string{"dress_01", "home_06"} {
		got, err := os.ReadFile(filepath.Join(dir, name+".jpg"))
		require.NoError(t, err)
		assert.True(t, strings.HasPrefix(string(got), "JPEG p"), name)
	}

	kept, _ := os.ReadFile(filepath.Join(dir, "trousers_02.jpg"))
	assert.Equal(t, "mine", string(kept))

	leftovers, _ := filepath.Glob(filepath.Join(dir, ".photo-*"))
	assert.Empty(t, leftovers, "no temporary files left behind")
}

// TestPromptsWrapTheFragment: the system prompt puts a model in fashion photos and none in
// home photos, and every prompt carries the product's own fragment.
func TestPromptsWrapTheFragment(t *testing.T) {
	t.Parallel()

	f := newFake(t)
	cfg, _ := testConfig(f, images(t, "dress_01", "home_06"))
	cfg.concurrency = 1

	_, err := run(context.Background(), cfg)
	require.NoError(t, err)
	require.Len(t, f.prompts, 2)

	dress, home := f.prompts[0], f.prompts[1]
	assert.Contains(t, dress, "A plain test product, dress_01.")
	assert.Contains(t, dress, "model wearing the dress")
	assert.Contains(t, dress, "no hanger")
	assert.Contains(t, dress, "Whitehall Sheath Dress")

	assert.Contains(t, home, "A plain test product, home_06.")
	assert.Contains(t, home, "single lamp")
	assert.NotContains(t, home, "model")
}

// TestLimitAndOnly: --only narrows the products, --limit caps how many are generated.
func TestLimitAndOnly(t *testing.T) {
	t.Parallel()

	f := newFake(t)
	dir := images(t, "dress_01", "dress_02", "dress_03", "home_01")

	cfg, _ := testConfig(f, dir)
	cfg.only, cfg.limit = "dress_*", 2

	s, err := run(context.Background(), cfg)
	require.NoError(t, err)
	assert.Equal(t, 2, s.generated)
	assert.FileExists(t, filepath.Join(dir, "dress_01.jpg"))
	assert.FileExists(t, filepath.Join(dir, "dress_02.jpg"))
	assert.NoFileExists(t, filepath.Join(dir, "dress_03.jpg"))
	assert.NoFileExists(t, filepath.Join(dir, "home_01.jpg"))
}

// TestDryRunCallsNothing: a dry run prints the prompts and needs neither a token nor the API.
func TestDryRunCallsNothing(t *testing.T) {
	t.Parallel()

	f := newFake(t)
	cfg, out := testConfig(f, images(t, "dress_01", "trousers_10"))
	cfg.dryRun, cfg.token = true, ""

	s, err := run(context.Background(), cfg)
	require.NoError(t, err)
	assert.Equal(t, summary{}, s)
	assert.Empty(t, f.prompts)
	assert.Contains(t, out.String(), "== trousers_10 (Haven Joggers)")
	assert.Contains(t, out.String(), "plain, fitted, untextured top")
	assert.Contains(t, out.String(), "dry run: 2 to generate")
}

// TestConcurrencyIsCapped: never more predictions in flight than --concurrency.
func TestConcurrencyIsCapped(t *testing.T) {
	t.Parallel()

	f := newFake(t)

	var names []string
	for i := 1; i <= 20; i++ {
		names = append(names, fmt.Sprintf("dress_%02d", i))
	}

	cfg, _ := testConfig(f, images(t, names...))
	cfg.concurrency = 3

	s, err := run(context.Background(), cfg)
	require.NoError(t, err)
	assert.Equal(t, 20, s.generated)
	assert.LessOrEqual(t, f.maxInFlight.Load(), int32(3))
	assert.Greater(t, f.maxInFlight.Load(), int32(1), "it does run several at once")
}

// TestFailureLeavesNoFile: a failed prediction is reported, writes nothing, and the run
// goes on with the others.
func TestFailureLeavesNoFile(t *testing.T) {
	t.Parallel()

	f := newFake(t)
	dir := images(t, "dress_01", "dress_02")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "dress_02"+FragmentSuffix), []byte("FAIL on purpose.\n"), 0o644))

	cfg, out := testConfig(f, dir)
	s, err := run(context.Background(), cfg)
	require.NoError(t, err)

	assert.Equal(t, summary{generated: 1, failed: 1}, s)
	assert.NoFileExists(t, filepath.Join(dir, "dress_02.jpg"))
	assert.Contains(t, out.String(), "the model refused")
}

// TestSchemaIsChecked: a model that takes no prompt stops the run before anything is
// generated, naming the inputs it does take.
func TestSchemaIsChecked(t *testing.T) {
	t.Parallel()

	f := newFake(t)
	f.inputs = []string{"aspect_ratio", "output_format", "text"}

	cfg, _ := testConfig(f, images(t, "dress_01"))
	_, err := run(context.Background(), cfg)
	require.ErrorContains(t, err, "takes no [prompt]")
	require.ErrorContains(t, err, "[aspect_ratio output_format text]")
	assert.Empty(t, f.prompts)
}

// TestTokenIsRequired: without a token, and not a dry run, it says where the token goes.
func TestTokenIsRequired(t *testing.T) {
	t.Parallel()

	f := newFake(t)
	cfg, _ := testConfig(f, images(t, "dress_01"))
	cfg.token = ""

	_, err := run(context.Background(), cfg)
	require.ErrorContains(t, err, "REPLICATE_API_TOKEN")
}

// TestUnknownFragmentFails: a fragment for a product the catalog does not have is an error,
// not a photo of nothing.
func TestUnknownFragmentFails(t *testing.T) {
	t.Parallel()

	f := newFake(t)
	cfg, _ := testConfig(f, images(t, "dress_99"))
	cfg.dryRun = true

	_, err := run(context.Background(), cfg)
	require.ErrorContains(t, err, "no product or persona dress_99")
}

// TestPersonaPrompts: a persona is photographed whole, at home in her own room, not as a
// product on a backdrop.
func TestPersonaPrompts(t *testing.T) {
	t.Parallel()

	f := newFake(t)
	cfg, out := testConfig(f, images(t, "persona_kate"))
	cfg.dryRun = true

	_, err := run(context.Background(), cfg)
	require.NoError(t, err)
	assert.Contains(t, out.String(), "== persona_kate (Kate)")
	assert.Contains(t, out.String(), "full-body portrait photograph of Kate, a 50 year old conservative lawyer")
	assert.Contains(t, out.String(), "her own home")
	assert.Contains(t, out.String(), "Kate: A plain test product, persona_kate.")
	assert.NotContains(t, out.String(), "product photograph")
}
