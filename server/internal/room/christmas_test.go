package room

import (
	"context"
	"testing"

	"youbejam/internal/store"
)

func TestChristmasHostOnly(t *testing.T) {
	r, _ := auditRoom()
	if err := r.handle("g", cmd("christmas.set", map[string]bool{"on": true})); err == nil {
		t.Error("guest could switch the Christmas theme")
	}
	if r.st.Christmas {
		t.Fatal("guest command changed the theme")
	}
	if err := r.handle("h", cmd("christmas.set", map[string]bool{"on": true})); err != nil {
		t.Fatal(err)
	}
	if !r.st.Christmas {
		t.Fatal("host command did not turn the theme on")
	}
	e := r.auditLog[len(r.auditLog)-1]
	if e.Action != "christmas.set" || e.Detail != "on" || e.ActorName != "Host" {
		t.Errorf("audit entry = %+v", e)
	}
}

func TestChristmasPersisted(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := New(context.Background(), Config{Store: st})
	a.st.Christmas = true
	a.save()

	b := New(context.Background(), Config{Store: st})
	b.restore()
	if !b.st.Christmas {
		t.Error("Christmas theme not restored")
	}
}
