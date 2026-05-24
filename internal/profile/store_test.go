package profile

import "testing"

func TestStoreUpdateAndDelete(t *testing.T) {
	store := NewStore()
	item, err := store.Create(CreateRequest{Name: "Anna", Phone: "100"})
	if err != nil {
		t.Fatalf("create profile: %v", err)
	}

	phone := "200"
	updated, err := store.Update(item.ID, UpdateRequest{Phone: &phone})
	if err != nil {
		t.Fatalf("update profile: %v", err)
	}
	if updated.Phone != phone {
		t.Fatalf("expected updated phone %q, got %q", phone, updated.Phone)
	}

	if err := store.Delete(item.ID); err != nil {
		t.Fatalf("delete profile: %v", err)
	}
	if _, err := store.Get(item.ID); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
