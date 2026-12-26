// Package paritytest replays the results that were recorded from the original
// TypeScript, while it was there, against the port.
package paritytest

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"os"
	"reflect"
	"strconv"
	"testing"
)

// Case is one recorded call.
type Case struct {
	Fn  string            `json:"fn"`
	In  []json.RawMessage `json:"in"`
	Out json.RawMessage   `json:"out"`
}

// Arg decodes the i-th argument.
func Arg[T any](t testing.TB, c Case, i int) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(c.In[i], &v); err != nil {
		t.Fatalf("%s: argument %d: %v", c.Fn, i, err)
	}
	return v
}

// Run compares fn's result for every case of the package's fixture, after both
// went through JSON. Numbers must be equal to the last bit unless
// lastPlace names the function, whose numbers may then differ by that many
// units in the last place.
func Run(t *testing.T, lastPlace map[string]int, fn func(testing.TB, Case) any) {
	t.Helper()
	data, err := os.ReadFile("testdata/parity.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []Case
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	const shards = 8
	for shard := range shards {
		t.Run(strconv.Itoa(shard), func(t *testing.T) {
			t.Parallel()
			run(t, cases, shard, shards, lastPlace, fn)
		})
	}
}

func run(t *testing.T, cases []Case, shard, shards int, lastPlace map[string]int, fn func(testing.TB, Case) any) {
	failed := map[string]int{}
	total := map[string]int{}
	for i := shard; i < len(cases); i += shards {
		c := cases[i]
		total[c.Fn]++
		encoded, err := json.Marshal(fn(t, c))
		if err != nil {
			t.Fatalf("%s: %v", c.Fn, err)
		}
		var got, want any
		if err := json.Unmarshal(encoded, &got); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(c.Out, &want); err != nil {
			t.Fatal(err)
		}
		if equal(got, want, lastPlace[c.Fn]) {
			continue
		}
		if failed[c.Fn]++; failed[c.Fn] == 1 {
			t.Errorf("case %d: %s(%.300s)\n got %.600s\nwant %.600s", i, c.Fn, c.In, encoded, c.Out)
		}
	}
	for name, n := range failed {
		t.Errorf("%s: %d of %d cases differ", name, n, total[name])
	}
}

func equal(got, want any, units int) bool {
	switch w := want.(type) {
	case float64:
		g, ok := got.(float64)
		return ok && (g == w || units > 0 && math.Abs(g-w) <= float64(units)*unit(w))
	case []any:
		g, ok := got.([]any)
		if !ok || len(g) != len(w) {
			return got == nil && len(w) == 0
		}
		for i := range w {
			if !equal(g[i], w[i], units) {
				return false
			}
		}
		return true
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok || len(g) != len(w) {
			return false
		}
		for k := range w {
			if !equal(g[k], w[k], units) {
				return false
			}
		}
		return true
	}
	return reflect.DeepEqual(got, want)
}

func unit(x float64) float64 {
	x = math.Abs(x)
	return math.Nextafter(x, math.Inf(1)) - x
}

// Digest shortens long output the way the recorded results are.
func Digest(s string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return fmt.Sprintf("%d:%x", len(s), h.Sum32())
}
