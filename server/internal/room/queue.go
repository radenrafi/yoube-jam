package room

func indexOf(q []Item, id string) int {
	for i := range q {
		if q[i].ID == id {
			return i
		}
	}
	return -1
}

// removeItem returns the queue without id and the removed item.
func removeItem(q []Item, id string) ([]Item, *Item) {
	i := indexOf(q, id)
	if i < 0 {
		return q, nil
	}
	it := q[i]
	out := make([]Item, 0, len(q)-1)
	out = append(out, q[:i]...)
	out = append(out, q[i+1:]...)
	return out, &it
}

// insertAfter inserts it right after afterID; afterID "" means at the front.
// Unknown afterID appends to the end.
func insertAfter(q []Item, it Item, afterID string) []Item {
	pos := 0
	if afterID != "" {
		j := indexOf(q, afterID)
		if j < 0 {
			pos = len(q)
		} else {
			pos = j + 1
		}
	}
	out := make([]Item, 0, len(q)+1)
	out = append(out, q[:pos]...)
	out = append(out, it)
	out = append(out, q[pos:]...)
	return out
}

// moveItem moves id to right after afterID ("" = front). Ids, not indexes,
// so concurrent edits from different clients never move the wrong item.
func moveItem(q []Item, id, afterID string) ([]Item, bool) {
	if id == afterID {
		return q, false
	}
	rest, it := removeItem(q, id)
	if it == nil {
		return q, false
	}
	return insertAfter(rest, *it, afterID), true
}

// insertBatch adds items in their given order, at the front when next is
// true, otherwise at the end. The input queue is never mutated.
func insertBatch(q, items []Item, next bool) []Item {
	out := make([]Item, 0, len(q)+len(items))
	if next {
		out = append(out, items...)
		return append(out, q...)
	}
	out = append(out, q...)
	return append(out, items...)
}
