package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// newTestServer cria a API com armazenamento só em memória.
func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	store, err := NewTaskStore("")
	if err != nil {
		t.Fatal(err)
	}
	return newRouter(store)
}

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCreateTask(t *testing.T) {
	h := newTestServer(t)
	rec := do(h, "POST", "/tasks", `{"title":"Estudar Go"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("esperado 201, recebido %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"status":"todo"`) {
		t.Errorf("status padrão deveria ser todo: %s", rec.Body.String())
	}
}

func TestCreateTaskWithoutTitle(t *testing.T) {
	h := newTestServer(t)
	rec := do(h, "POST", "/tasks", `{"title":"   "}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperado 400, recebido %d", rec.Code)
	}
}

func TestCreateTaskWithInvalidStatus(t *testing.T) {
	h := newTestServer(t)
	rec := do(h, "POST", "/tasks", `{"title":"Tarefa","status":"arquivada"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperado 400, recebido %d", rec.Code)
	}
}

func TestUpdateAndDeleteUnknownTask(t *testing.T) {
	h := newTestServer(t)
	if rec := do(h, "PUT", "/tasks/naoexiste", `{"title":"X"}`); rec.Code != http.StatusNotFound {
		t.Errorf("PUT: esperado 404, recebido %d", rec.Code)
	}
	if rec := do(h, "DELETE", "/tasks/naoexiste", ""); rec.Code != http.StatusNotFound {
		t.Errorf("DELETE: esperado 404, recebido %d", rec.Code)
	}
}