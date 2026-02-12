package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"controlplane/control-api/internal/api"
)

func main() {
	backend := api.NewMemoryBackend()
	srv := api.NewServer(backend, log.Default())

	// Create
	body := map[string]any{"name": "w1", "spec": map[string]any{"color": "blue"}}
	runReq(srv, http.MethodPost, "/api/v1/resources/Widget", body)

	// Get
	runReq(srv, http.MethodGet, "/api/v1/resources/Widget/w1", nil)

	// Update
	runReq(srv, http.MethodPut, "/api/v1/resources/Widget/w1", map[string]any{"spec": map[string]any{"color": "green"}})

	// List
	runReq(srv, http.MethodGet, "/api/v1/resources/Widget", nil)

	// Delete
	runReq(srv, http.MethodDelete, "/api/v1/resources/Widget/w1", nil)
}

func runReq(handler http.Handler, method, path string, body any) {
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	fmt.Printf("%s %s -> %d %s\n", method, path, rec.Code, rec.Body.String())
}
