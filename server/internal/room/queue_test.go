package room

import (
	"strings"
	"testing"
)

func q(ids ...string) []Item {
	out := make([]Item, len(ids))
	for i, id := range ids {
		out[i] = Item{ID: id}
	}
	return out
}

func ids(q []Item) string {
	s := make([]string, len(q))
	for i, it := range q {
		s[i] = it.ID
	}
	return strings.Join(s, ",")
}

func TestMoveItem(t *testing.T) {
	cases := []struct {
		name, id, after, want string
		ok                    bool
	}{
		{"to front", "c", "", "c,a,b,d", true},
		{"after first", "d", "a", "a,d,b,c", true},
		{"to end", "a", "d", "b,c,d,a", true},
		{"same place", "b", "a", "a,b,c,d", true},
		{"unknown id", "x", "a", "a,b,c,d", false},
		{"self", "b", "b", "a,b,c,d", false},
		{"after removed item appends", "a", "zzz", "b,c,d,a", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := moveItem(q("a", "b", "c", "d"), c.id, c.after)
			if ids(got) != c.want || ok != c.ok {
				t.Fatalf("got %s %v, want %s %v", ids(got), ok, c.want, c.ok)
			}
		})
	}
}

func TestMoveDoesNotMutateInput(t *testing.T) {
	in := q("a", "b", "c")
	_, _ = moveItem(in, "c", "")
	if ids(in) != "a,b,c" {
		t.Fatalf("input mutated: %s", ids(in))
	}
}

func TestConcurrentMovesById(t *testing.T) {
	// Two clients both saw [a b c d]. A moves d to front, B moves a after c.
	// With ids the result is deterministic and both intentions hold.
	s := q("a", "b", "c", "d")
	s, _ = moveItem(s, "d", "")
	s, _ = moveItem(s, "a", "c")
	if ids(s) != "d,b,c,a" {
		t.Fatalf("got %s", ids(s))
	}
}

func TestRemoveItem(t *testing.T) {
	s, it := removeItem(q("a", "b", "c"), "b")
	if it == nil || it.ID != "b" || ids(s) != "a,c" {
		t.Fatalf("got %s %v", ids(s), it)
	}
	s, it = removeItem(s, "nope")
	if it != nil || ids(s) != "a,c" {
		t.Fatalf("got %s %v", ids(s), it)
	}
}

func TestInsertBatch(t *testing.T) {
	base := q("x", "y")
	if got := ids(insertBatch(base, q("a", "b", "c"), true)); got != "a,b,c,x,y" {
		t.Errorf("next: got %s", got)
	}
	if got := ids(insertBatch(base, q("a", "b"), false)); got != "x,y,a,b" {
		t.Errorf("append: got %s", got)
	}
	if got := ids(base); got != "x,y" {
		t.Errorf("input mutated: %s", got)
	}
}
