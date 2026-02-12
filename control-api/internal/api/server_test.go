package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

type fakeValidator struct {
	rejectColor string
}

func (v *fakeValidator) Validate(kind string, spec map[string]any) error {
	if spec["color"] == v.rejectColor {
		return errors.New("forbidden color")
	}
	return nil
}

func TestValidation(t *testing.T) {
	backend := NewMemoryBackend()
	validator := &fakeValidator{rejectColor: "black"}
	srv := NewServer(backend, log.Default(), WithValidator(validator))

	// Test Create failure
	body := map[string]any{"name": "w1", "spec": map[string]any{"color": "black"}}
	data, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/resources/Widget", bytes.NewReader(data))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}

	// Test Create success
	body["spec"] = map[string]any{"color": "blue"}
	data, _ = json.Marshal(body)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/resources/Widget", bytes.NewReader(data))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}

	// Test Update failure
	body["spec"] = map[string]any{"color": "black"}
	data, _ = json.Marshal(body)
	req = httptest.NewRequest(http.MethodPut, "/api/v1/resources/Widget/w1", bytes.NewReader(data))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHealthEndpoint(t *testing.T) {
	backend := NewMemoryBackend()
	srv := NewServer(backend, log.Default())

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestCreateResource(t *testing.T) {
	backend := NewMemoryBackend()
	srv := NewServer(backend, log.Default())

	body := map[string]any{"name": "widget1", "spec": map[string]any{"color": "blue"}}
	data, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/resources/Widget", bytes.NewReader(data))
	rec := httptest.NewRecorder()

	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var res map[string]any
	json.Unmarshal(rec.Body.Bytes(), &res)
	if res["name"] != "widget1" {
		t.Fatalf("expected widget1, got %v", res["name"])
	}
}

func TestGetResource(t *testing.T) {
	backend := NewMemoryBackend()
	backend.Create(context.Background(), "Widget", map[string]any{"name": "w1", "spec": map[string]any{"color": "red"}})
	srv := NewServer(backend, log.Default())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/resources/Widget/w1", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var res map[string]any
	json.Unmarshal(rec.Body.Bytes(), &res)
	if res["name"] != "w1" {
		t.Fatalf("expected w1, got %v", res["name"])
	}
}

func TestListResources(t *testing.T) {
	backend := NewMemoryBackend()
	backend.Create(context.Background(), "Widget", map[string]any{"name": "w1", "spec": map[string]any{}})
	backend.Create(context.Background(), "Widget", map[string]any{"name": "w2", "spec": map[string]any{}})
	srv := NewServer(backend, log.Default())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/resources/Widget", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body map[string]any
	json.Unmarshal(rec.Body.Bytes(), &body)
	items := body["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
}

func TestUpdateResource(t *testing.T) {
	backend := NewMemoryBackend()
	backend.Create(context.Background(), "Widget", map[string]any{"name": "w1", "spec": map[string]any{"color": "blue"}})
	srv := NewServer(backend, log.Default())

	body := map[string]any{"spec": map[string]any{"color": "green"}}
	data, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/resources/Widget/w1", bytes.NewReader(data))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var res map[string]any
	json.Unmarshal(rec.Body.Bytes(), &res)
	spec := res["spec"].(map[string]any)
	if spec["color"] != "green" {
		t.Fatalf("expected green, got %v", spec["color"])
	}
}

func TestDeleteResource(t *testing.T) {
	backend := NewMemoryBackend()
	backend.Create(context.Background(), "Widget", map[string]any{"name": "w1", "spec": map[string]any{}})
	srv := NewServer(backend, log.Default())

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/resources/Widget/w1", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}

	// Verify deletion
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/resources/Widget/w1", nil)
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %d", rec2.Code)
	}
}

func TestGetNonExistentResource(t *testing.T) {
	backend := NewMemoryBackend()
	srv := NewServer(backend, log.Default())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/resources/Widget/missing", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestCreateResourceMissingName(t *testing.T) {
	backend := NewMemoryBackend()
	srv := NewServer(backend, log.Default())

	body := map[string]any{"spec": map[string]any{"color": "blue"}}
	data, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/resources/Widget", bytes.NewReader(data))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestCreateResourceInvalidJSON(t *testing.T) {
	backend := NewMemoryBackend()
	srv := NewServer(backend, log.Default())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/resources/Widget", io.NopCloser(bytes.NewReader([]byte("not json"))))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

type fakeAuth struct {
	token string
}

func (f *fakeAuth) Authenticate(r *http.Request) error {
	if r.Header.Get("Authorization") != f.token {
		return errors.New("unauthorized")
	}
	return nil
}

type fakeAuditor struct {
	mu     sync.Mutex
	events []AuditEvent
}

func (f *fakeAuditor) Record(ev AuditEvent) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append(f.events, ev)
}

func TestAuthAndAudit(t *testing.T) {
	backend := NewMemoryBackend()
	auth := &fakeAuth{token: "secret"}
	aud := &fakeAuditor{}
	srv := NewServer(backend, log.Default(), WithAuthenticator(auth), WithAuditor(aud))

	body := map[string]any{"name": "w1", "spec": map[string]any{"color": "blue"}}
	data, _ := json.Marshal(body)

	// Unauthorized
	req := httptest.NewRequest(http.MethodPost, "/api/v1/resources/Widget", bytes.NewReader(data))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	// Authorized
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/resources/Widget", bytes.NewReader(data))
	req2.Header.Set("Authorization", "secret")
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec2.Code, rec2.Body.String())
	}

	aud.mu.Lock()
	defer aud.mu.Unlock()
	if len(aud.events) != 2 {
		t.Fatalf("expected 2 audit events, got %d", len(aud.events))
	}
	if aud.events[1].Status != http.StatusCreated {
		t.Fatalf("expected audit status 201, got %d", aud.events[1].Status)
	}
}
