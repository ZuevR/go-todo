package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// useTestStore подменяет глобальное хранилище на пустое во временной папке.
func useTestStore(t *testing.T) {
	t.Helper()
	s, _ := newTestStore(t)
	old := store
	store = s
	t.Cleanup(func() { store = old })
}

func postForm(h http.HandlerFunc, path string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec
}

func TestHomeShowsTodos(t *testing.T) {
	useTestStore(t)
	if err := store.Add("<b>buy milk</b>"); err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	homeHandler(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "&lt;b&gt;buy milk&lt;/b&gt;") {
		t.Errorf("body does not contain escaped todo text:\n%s", body)
	}
}

func TestHomeUnknownPath(t *testing.T) {
	useTestStore(t)
	rec := httptest.NewRecorder()
	homeHandler(rec, httptest.NewRequest(http.MethodGet, "/nope", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestAdd(t *testing.T) {
	useTestStore(t)

	rec := postForm(addHandler, "/add", url.Values{"text": {"  learn Go  "}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", rec.Code)
	}
	todos := store.All()
	if len(todos) != 1 || todos[0].Text != "learn Go" {
		t.Fatalf("todos = %v, want one trimmed todo", todos)
	}

	// Пустой текст не добавляет задачу.
	postForm(addHandler, "/add", url.Values{"text": {"   "}})
	if n := len(store.All()); n != 1 {
		t.Fatalf("len = %d after empty text, want 1", n)
	}
}

func TestAddRejectsGet(t *testing.T) {
	useTestStore(t)
	rec := httptest.NewRecorder()
	addHandler(rec, httptest.NewRequest(http.MethodGet, "/add", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

func TestToggleAndDelete(t *testing.T) {
	useTestStore(t)
	if err := store.Add("a"); err != nil {
		t.Fatal(err)
	}

	if rec := postForm(toggleHandler, "/toggle", url.Values{"id": {"1"}}); rec.Code != http.StatusSeeOther {
		t.Fatalf("toggle status = %d, want 303", rec.Code)
	}
	if !store.All()[0].Done {
		t.Fatal("todo is not done after toggle")
	}

	if rec := postForm(deleteHandler, "/delete", url.Values{"id": {"1"}}); rec.Code != http.StatusSeeOther {
		t.Fatalf("delete status = %d, want 303", rec.Code)
	}
	if n := len(store.All()); n != 0 {
		t.Fatalf("len = %d after delete, want 0", n)
	}
}

func TestBadID(t *testing.T) {
	useTestStore(t)
	for name, h := range map[string]http.HandlerFunc{"toggle": toggleHandler, "delete": deleteHandler} {
		rec := postForm(h, "/"+name, url.Values{"id": {"abc"}})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", name, rec.Code)
		}
	}
}

func TestExport(t *testing.T) {
	useTestStore(t)
	if err := store.Add("a"); err != nil {
		t.Fatal(err)
	}
	if err := store.Toggle(1); err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	exportHandler(rec, httptest.NewRequest(http.MethodGet, "/export", nil))

	if got := rec.Header().Get("Content-Disposition"); !strings.Contains(got, "todos.txt") {
		t.Errorf("Content-Disposition = %q", got)
	}
	if !strings.Contains(rec.Body.String(), "[x] #1 a") {
		t.Errorf("body = %q, want line \"[x] #1 a\"", rec.Body.String())
	}
}
