package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	port := getEnv("PORT", "8080")
	allowedOrigin := getEnv("ALLOWED_ORIGIN", "http://localhost:5173")
	dataFile := getEnv("DATA_FILE", "data/tasks.json")

	store, err := NewTaskStore(dataFile)
	if err != nil {
		log.Fatalf("erro ao carregar %s: %v", dataFile, err)
	}

	mux := newRouter(store)
	handler := withCORS(allowedOrigin, mux)

	log.Printf("API rodando em http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

// newRouter registra todas as rotas da API.
func newRouter(store *TaskStore) *http.ServeMux {
	h := &TaskHandler{store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /tasks", h.List)
	mux.HandleFunc("POST /tasks", h.Create)
	mux.HandleFunc("PUT /tasks/{id}", h.Update)
	mux.HandleFunc("DELETE /tasks/{id}", h.Delete)
	return mux
}

// withCORS libera o acesso do frontend à API.
func withCORS(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}