//go:build js && wasm

// The playground's entry point in the browser: it registers globalThis.schaumamoi with two
// functions and keeps the Go runtime alive for them. Values cross as JSON strings, which
// keeps the glue to syscall/js this small.
//
//	schaumamoi.data()                → Shop as JSON
//	schaumamoi.rank(path, vector)    → []Ranked as JSON; vector is a JSON object
//	schaumamoi.blend(weights)        → Vector as JSON; weights is a JSON object, product id → weight
//
// A failed call returns {"error": "..."}.
package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/foomo/schaumamoi/pkg/internal/playground"
	"github.com/foomo/schaumamoi/pkg/personalization"
)

func main() {
	data := mustJSON(playground.Data())

	js.Global().Set("schaumamoi", js.ValueOf(map[string]any{
		"data":  js.FuncOf(func(js.Value, []js.Value) any { return data }),
		"rank":  js.FuncOf(rank),
		"blend": js.FuncOf(blend),
	}))

	select {}
}

// rank is schaumamoi.rank(path, vectorJSON).
func rank(_ js.Value, args []js.Value) any {
	if len(args) != 2 {
		return failure("rank takes a path and a vector")
	}

	var taste personalization.Vector
	if err := json.Unmarshal([]byte(args[1].String()), &taste); err != nil {
		return failure(err.Error())
	}

	ranked, err := playground.Rank(args[0].String(), taste)
	if err != nil {
		return failure(err.Error())
	}

	return mustJSON(ranked)
}

func failure(msg string) string { return mustJSON(map[string]string{"error": msg}) }

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}

	return string(b)
}

// blend is schaumamoi.blend(weightsJSON): a taste made of products.
func blend(_ js.Value, args []js.Value) any {
	if len(args) != 1 {
		return failure("blend takes the products' weights")
	}

	var weights map[string]float64
	if err := json.Unmarshal([]byte(args[0].String()), &weights); err != nil {
		return failure(err.Error())
	}

	taste, err := playground.Blend(weights)
	if err != nil {
		return failure(err.Error())
	}

	return mustJSON(taste)
}
