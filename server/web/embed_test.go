package web

import (
	"testing"
	"testing/fstest"
)

func TestBuildID(t *testing.T) {
	a := fstest.MapFS{"index.html": {Data: []byte(`<script src="/assets/index-aaa.js">`)}}
	b := fstest.MapFS{"index.html": {Data: []byte(`<script src="/assets/index-bbb.js">`)}}

	id := buildID(a)
	if len(id) != 12 {
		t.Fatalf("buildID = %q, want 12 hex chars", id)
	}
	if again := buildID(a); again != id {
		t.Errorf("same build gave %q then %q", id, again)
	}
	if other := buildID(b); other == id {
		t.Errorf("different bundles share the id %q", id)
	}
	if got := buildID(fstest.MapFS{}); got != "" {
		t.Errorf("no index.html: buildID = %q, want empty", got)
	}
}
