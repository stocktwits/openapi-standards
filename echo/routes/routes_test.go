package standardechoroutes

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func pathsWith(keys ...string) *openapi3.Paths {
	p := &openapi3.Paths{}
	for _, k := range keys {
		p.Set(k, &openapi3.PathItem{Description: k})
	}
	return p
}

func TestCombineOpenAPISpecs_AddsMissingAndKeepsMainPrecedence(t *testing.T) {
	main := &openapi3.T{
		Paths: pathsWith("/shared", "/main-only"),
		Tags:  openapi3.Tags{{Name: "main"}},
	}
	// Give the main /shared a distinctive description so we can assert it is kept.
	main.Paths.Set("/shared", &openapi3.PathItem{Description: "from-main"})

	supplement := &openapi3.T{
		Paths: pathsWith("/shared", "/supplement-only"),
		Tags:  openapi3.Tags{{Name: "supplement"}},
	}
	supplement.Paths.Set("/shared", &openapi3.PathItem{Description: "from-supplement"})

	got := CombineOpenAPISpecs(main, supplement)

	// All three distinct paths present.
	for _, k := range []string{"/shared", "/main-only", "/supplement-only"} {
		if got.Paths.Value(k) == nil {
			t.Fatalf("expected path %q in combined spec", k)
		}
	}
	// Main wins on conflict.
	if d := got.Paths.Value("/shared").Description; d != "from-main" {
		t.Fatalf("expected /shared to keep main value %q, got %q", "from-main", d)
	}
	// Tags are concatenated.
	if len(got.Tags) != 2 {
		t.Fatalf("expected 2 tags, got %d", len(got.Tags))
	}
}

func TestCombineOpenAPISpecs_NilMainPaths(t *testing.T) {
	main := &openapi3.T{} // Paths is nil
	supplement := &openapi3.T{Paths: pathsWith("/a")}

	got := CombineOpenAPISpecs(main, supplement)

	if got.Paths.Value("/a") == nil {
		t.Fatal("expected supplement path /a to be copied into a spec with nil Paths")
	}
}
