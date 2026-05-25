package task

import "testing"

func TestStoreUpdateAndDelete(t *testing.T) {
	store := NewStore()
	item, err := store.Create(CreateRequest{Title: "Review", Due: "2026-05-31"})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	due := "2026-06-01"
	updated, err := store.Update(item.ID, UpdateRequest{Due: &due})
	if err != nil {
		t.Fatalf("update task: %v", err)
	}
	if updated.Due != due {
		t.Fatalf("expected updated due %q, got %q", due, updated.Due)
	}

	if err := store.Delete(item.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	if _, err := store.Get(item.ID); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
