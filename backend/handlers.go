package main

import (
	"encoding/json"
	"errors"
	"net/http"
)

// TaskHandler concentra os endpoints de /tasks.
type TaskHandler struct {
	store *TaskStore
}

// List — GET /tasks
func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.store.List())
}

// Create — POST /tasks
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeInput(w, r)
	if !ok {
		return
	}
	task, err := h.store.Create(in)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro ao salvar a tarefa")
		return
	}
	writeJSON(w, http.StatusCreated, task)
}

// Update — PUT /tasks/{id}
func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeInput(w, r)
	if !ok {
		return
	}
	task, err := h.store.Update(r.PathValue("id"), in)
	if errors.Is(err, ErrTaskNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro ao salvar a tarefa")
		return
	}
	writeJSON(w, http.StatusOK, task)
}

// Delete — DELETE /tasks/{id}
func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	err := h.store.Delete(r.PathValue("id"))
	if errors.Is(err, ErrTaskNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro ao excluir a tarefa")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// decodeInput lê o JSON do corpo, normaliza e valida.
// Em caso de erro, já responde 400 e retorna ok = false.
func decodeInput(w http.ResponseWriter, r *http.Request) (TaskInput, bool) {
	var in TaskInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return in, false
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return in, false
	}
	return in, true
}

// writeJSON envia uma resposta JSON com o status HTTP informado.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// writeError padroniza as respostas de erro: {"error": "mensagem"}.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// healthHandler permite verificar se a API está no ar.
func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}