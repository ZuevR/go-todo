package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func newTestStore(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "todos.json")
	s, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	return s, path
}

func TestStoreMissingFileIsEmpty(t *testing.T) {
	s, _ := newTestStore(t)
	if got := s.All(); len(got) != 0 {
		t.Fatalf("All() = %v, want empty", got)
	}
}

func TestStorePersistsAcrossReload(t *testing.T) {
	s, path := newTestStore(t)
	for _, text := range []string{"a", "b", "c"} {
		if err := s.Add(text); err != nil {
			t.Fatalf("Add(%q): %v", text, err)
		}
	}
	if err := s.Toggle(2); err != nil {
		t.Fatalf("Toggle: %v", err)
	}
	if err := s.Delete(1); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	reloaded, err := NewStore(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	want := []Todo{{ID: 2, Text: "b", Done: true}, {ID: 3, Text: "c"}}
	if got := reloaded.All(); !slices.Equal(got, want) {
		t.Fatalf("after reload All() = %v, want %v", got, want)
	}

	// Новый ID продолжает счёт после перезагрузки.
	if err := reloaded.Add("d"); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if got := reloaded.All(); got[len(got)-1].ID != 4 {
		t.Fatalf("new ID = %d, want 4", got[len(got)-1].ID)
	}
}

func TestStoreAllReturnsCopy(t *testing.T) {
	s, _ := newTestStore(t)
	if err := s.Add("a"); err != nil {
		t.Fatal(err)
	}
	got := s.All()
	got[0].Text = "changed"
	if s.All()[0].Text != "a" {
		t.Fatal("All() returned a slice that shares memory with the store")
	}
}

// Если запись на диск не удалась, данные в памяти не должны меняться.
func TestStoreKeepsStateWhenSaveFails(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores file permissions")
	}
	s, path := newTestStore(t)
	if err := s.Add("a"); err != nil {
		t.Fatal(err)
	}

	if err := os.Chmod(path, 0o444); err != nil { // файл только для чтения
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(path, 0o644) })

	if err := s.Add("b"); err == nil {
		t.Error("Add: expected error, got nil")
	}
	if err := s.Toggle(1); err == nil {
		t.Error("Toggle: expected error, got nil")
	}
	if err := s.Delete(1); err == nil {
		t.Error("Delete: expected error, got nil")
	}

	want := []Todo{{ID: 1, Text: "a"}}
	if got := s.All(); !slices.Equal(got, want) {
		t.Fatalf("All() = %v, want %v", got, want)
	}
}

func TestStoreCorruptedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todos.json")
	if err := os.WriteFile(path, []byte("garbage{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewStore(path); err == nil {
		t.Fatal("NewStore: expected error for corrupted file")
	}
}
