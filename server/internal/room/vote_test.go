package room

import "testing"

// voteRoom: a host and two guests, vote mode on, a track loaded (no player, so
// seek only moves the clock).
func voteRoom(t *testing.T) *Room {
	t.Helper()
	r, _ := auditRoom()
	r.st.Members = append(r.st.Members, Member{ID: "g2", Name: "Dua"})
	cur := Item{ID: "c", VideoID: "c", Title: "Lagu C", Duration: 200}
	r.st.Current = &cur
	r.st.VoteMode = true
	return r
}

func press(t *testing.T, r *Room, who, typ string, payload any) {
	t.Helper()
	if err := r.handle(who, cmd(typ, payload)); err != nil {
		t.Fatal(err)
	}
	r.flush()
}

func seek(t *testing.T, r *Room, who string, pos float64) {
	t.Helper()
	press(t, r, who, "seek", map[string]any{"pos": pos})
}

func cast(t *testing.T, r *Room, who string, yes bool) {
	t.Helper()
	if r.st.Vote == nil {
		t.Fatal("no vote running")
	}
	press(t, r, who, "vote.cast", map[string]any{"id": r.st.Vote.ID, "yes": yes})
}

func TestVoteOffAndHostRunDirectly(t *testing.T) {
	r := voteRoom(t)
	r.st.VoteMode = false
	seek(t, r, "g", 30)
	if r.st.Vote != nil || r.st.Clock.Pos != 30 {
		t.Fatalf("mode off: vote=%v pos=%v", r.st.Vote, r.st.Clock.Pos)
	}
	r.st.VoteMode = true
	seek(t, r, "h", 40)
	if r.st.Vote != nil || r.st.Clock.Pos != 40 {
		t.Fatalf("host: vote=%v pos=%v", r.st.Vote, r.st.Clock.Pos)
	}
}

func TestVoteMajorityPasses(t *testing.T) {
	r := voteRoom(t)
	seek(t, r, "g", 50)
	if r.st.Vote == nil || r.st.Vote.Needed != 2 || r.st.Clock.Pos != 0 {
		t.Fatalf("vote=%+v pos=%v", r.st.Vote, r.st.Clock.Pos)
	}
	if err := r.handle("g2", cmd("seek", map[string]any{"pos": 90})); err == nil {
		t.Error("a different request was accepted while a vote runs")
	}
	seek(t, r, "g2", 50) // pressing the same thing = yes
	if r.st.Vote != nil || r.st.Clock.Pos != 50 {
		t.Fatalf("not passed: vote=%+v pos=%v", r.st.Vote, r.st.Clock.Pos)
	}
	if e := r.auditLog[len(r.auditLog)-1]; e.Action != "seek" || e.ActorName != "Tamu" {
		t.Errorf("passed action entry = %+v", e)
	}
}

func TestVoteRejectedAndExpired(t *testing.T) {
	r := voteRoom(t)
	seek(t, r, "g", 50)
	cast(t, r, "h", false)
	if r.st.Vote == nil {
		t.Fatal("one no of three must not end the vote")
	}
	cast(t, r, "g2", false)
	if r.st.Vote != nil || r.st.Clock.Pos != 0 {
		t.Fatalf("not rejected: vote=%+v pos=%v", r.st.Vote, r.st.Clock.Pos)
	}
	seek(t, r, "g", 50)
	cast(t, r, "g", false) // proposer withdraws
	if r.st.Vote != nil {
		t.Fatal("withdrawn vote still running")
	}
	seek(t, r, "g", 50)
	r.st.Vote.ExpiresAt = nowMs() - 1
	r.flush()
	if r.st.Vote != nil || r.st.Clock.Pos != 0 {
		t.Fatalf("not expired: vote=%+v pos=%v", r.st.Vote, r.st.Clock.Pos)
	}
}

func TestVoteFollowsMembers(t *testing.T) {
	r := voteRoom(t)
	seek(t, r, "g", 50)
	r.st.Members = r.st.Members[:2] // g2 leaves: 2 members still need 2
	r.flush()
	if r.st.Vote == nil || r.st.Vote.Needed != 2 {
		t.Fatalf("vote=%+v", r.st.Vote)
	}
	r.st.Members = r.st.Members[1:] // host leaves: proposer alone passes
	r.flush()
	if r.st.Vote != nil || r.st.Clock.Pos != 50 {
		t.Fatalf("not passed: vote=%+v pos=%v", r.st.Vote, r.st.Clock.Pos)
	}
}

func TestVoteCancelled(t *testing.T) {
	for name, change := range map[string]func(r *Room){
		"track changed": func(r *Room) { r.st.Current = &Item{ID: "d"} },
		"mode off":      func(r *Room) { r.st.VoteMode = false },
		"locked":        func(r *Room) { r.st.Locks.Playback = true },
	} {
		r := voteRoom(t)
		seek(t, r, "g", 50)
		change(r)
		r.flush()
		if r.st.Vote != nil || r.st.Clock.Pos == 50 {
			t.Errorf("%s: vote=%+v pos=%v", name, r.st.Vote, r.st.Clock.Pos)
		}
	}
}

func TestVoteGuards(t *testing.T) {
	r := voteRoom(t)
	if err := r.handle("g", cmd("voteMode.set", map[string]any{"on": false})); err == nil || !r.st.VoteMode {
		t.Error("guest switched vote mode off")
	}
	press(t, r, "g", "playNow", map[string]string{"id": "nope"})
	if r.st.Vote != nil {
		t.Error("a no-op request opened a vote")
	}
	r.st.Locks.Playback = true
	if err := r.handle("g", cmd("next", nil)); err == nil || r.st.Vote != nil {
		t.Error("locked playback accepted a proposal")
	}
}
