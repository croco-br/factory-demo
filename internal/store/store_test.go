package store

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

var ignoreTimestamp = cmpopts.IgnoreFields(Task{}, "CreatedAt")

func TestCreateAndGet(t *testing.T) {
	s := New()
	a := s.Create("first")
	b := s.Create("second")
	if a.ID != 1 || b.ID != 2 {
		t.Fatalf("want sequential IDs 1,2; got %d,%d", a.ID, b.ID)
	}
	got, err := s.Get(b.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if diff := cmp.Diff(b, got, ignoreTimestamp); diff != "" {
		t.Errorf("Get mismatch (-want +got):\n%s", diff)
	}
}

func TestGetUnknownID(t *testing.T) {
	s := New()
	if _, err := s.Get(42); !errors.Is(err, ErrNotFound) {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}

func TestListOrdersByID(t *testing.T) {
	s := New()
	later := s.Create("later")     // ID 1
	earlier := s.Create("earlier") // smaller ID created later
	got := s.List()
	want := []Task{later, earlier}
	if diff := cmp.Diff(want, got, ignoreTimestamp); diff != "" {
		t.Errorf("List mismatch (-want +got):\n%s", diff)
	}
}

func TestListEmpty(t *testing.T) {
	if got := New().List(); len(got) != 0 {
		t.Errorf("want empty list, got %v", got)
	}
}

func TestUpdate(t *testing.T) {
	s := New()
	t1 := s.Create("before")
	got, err := s.Update(t1.ID, "after", true)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	want := Task{ID: t1.ID, Title: "after", Done: true}
	if diff := cmp.Diff(want, got, ignoreTimestamp); diff != "" {
		t.Errorf("Update mismatch (-want +got):\n%s", diff)
	}
}

func TestUpdateUnknownID(t *testing.T) {
	if _, err := New().Update(9, "x", true); !errors.Is(err, ErrNotFound) {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}

func TestDelete(t *testing.T) {
	s := New()
	t1 := s.Create("gone")
	if err := s.Delete(t1.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.Get(t1.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("want ErrNotFound after delete, got %v", err)
	}
}

func TestDeleteUnknownID(t *testing.T) {
	if err := New().Delete(7); !errors.Is(err, ErrNotFound) {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}
