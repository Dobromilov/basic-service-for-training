package task

import "testing"

func TestStoreCreateUpdateDelete(t *testing.T) {
	store := NewStore()

	created, err := store.Create(CreateRequest{Title: "Write CI", Due: "2026-05-20"})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	if created.ID != 1 {
		t.Fatalf("expected first id to be 1, got %d", created.ID)
	}
	if created.Title != "Write CI" || created.Due != "2026-05-20" || created.Done {
		t.Fatalf("unexpected created task: %+v", created)
	}

	done := true
	title := "Write CI pipeline"
	updated, err := store.Update(created.ID, UpdateRequest{
		Title: &title,
		Done:  &done,
	})
	if err != nil {
		t.Fatalf("update task: %v", err)
	}

	if updated.Title != title || !updated.Done {
		t.Fatalf("unexpected updated task: %+v", updated)
	}

	if err := store.Delete(created.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}

	if _, err := store.Get(created.ID); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestStoreRejectsEmptyTitle(t *testing.T) {
	store := NewStore()

	if _, err := store.Create(CreateRequest{Title: "   "}); err != ErrNoTitle {
		t.Fatalf("expected ErrNoTitle, got %v", err)
	}
}
