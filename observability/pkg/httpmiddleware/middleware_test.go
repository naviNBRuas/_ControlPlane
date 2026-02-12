package httpmiddleware

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type stubMetrics struct {
	calls int
	last  struct {
		method   string
		path     string
		status   int
		size     int64
		duration time.Duration
	}
}

func (s *stubMetrics) ObserveRequest(ctx context.Context, method, path string, status int, size int64, duration time.Duration) {
	s.calls++
	s.last.method = method
	s.last.path = path
	s.last.status = status
	s.last.size = size
	s.last.duration = duration
}

type stubID struct{ v string }

func (s stubID) NewID() string { return s.v }

func TestMiddlewareAddsRequestIDAndMetrics(t *testing.T) {
	metrics := &stubMetrics{}
	rid := "req-123"

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Context().Value(RequestIDKey{}); got != rid {
			t.Fatalf("expected request id %s in context, got %v", rid, got)
		}
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte("ok"))
	})

	mw := New(handler, Options{Metrics: metrics, RequestIDs: stubID{v: rid}})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)

	if rec.Header().Get("X-Request-ID") != rid {
		t.Fatalf("expected request id header to be set")
	}
	if metrics.calls != 1 {
		t.Fatalf("expected metrics to be called once, got %d", metrics.calls)
	}
	if metrics.last.status != http.StatusCreated {
		t.Fatalf("expected status 201 recorded, got %d", metrics.last.status)
	}
	if metrics.last.size != 2 {
		t.Fatalf("expected size 2 recorded, got %d", metrics.last.size)
	}
}

func TestMiddlewareImplicitStatusOK(t *testing.T) {
	metrics := &stubMetrics{}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	mw := New(handler, Options{Metrics: metrics})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)

	if metrics.last.status != http.StatusOK {
		t.Fatalf("expected status 200 (implicit) recorded, got %d", metrics.last.status)
	}
	if metrics.last.size != 2 {
		t.Fatalf("expected size 2 recorded, got %d", metrics.last.size)
	}
}

func TestTraceIDExtractionAndHeader(t *testing.T) {
	rid := "req-456"
	trace := "abcd1234abcd1234"
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Context().Value(TraceIDKey{}); got != trace {
			t.Fatalf("expected trace id %s, got %v", trace, got)
		}
		w.WriteHeader(http.StatusOK)
	})

	mw := New(handler, Options{RequestIDs: stubID{v: rid}})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("traceparent", "00-"+trace+"-0123456789abcdef-01")
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)

	if rec.Header().Get("X-Trace-ID") != trace {
		t.Fatalf("expected X-Trace-ID header to be set")
	}
}

func TestRedactsUserAgentInLogs(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := log.New(buf, "", 0)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })

	mw := New(handler, Options{
		Logger:           logger,
		RedactHeaders:    map[string]struct{}{ "user-agent": {}},
		IncludeUserAgent: true,
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("User-Agent", "secret-client")
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)

	line := buf.String()
	if !strings.Contains(line, "user_agent=[redacted]") {
		t.Fatalf("expected user agent redacted in logs, got: %s", line)
	}
}

func TestPanicRecovery(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := log.New(buf, "", 0)
	metrics := &stubMetrics{}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("something went wrong")
	})

	mw := New(handler, Options{
		Logger:  logger,
		Metrics: metrics,
	})

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	rec := httptest.NewRecorder()
	
	// Should not panic
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("middleware did not recover from panic")
			}
		}()
		mw.ServeHTTP(rec, req)
	}()

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 status code, got %d", rec.Code)
	}

	// Check logs for panic info
	logs := buf.String()
	if !strings.Contains(logs, "PANIC: something went wrong") {
		t.Errorf("expected panic log, got:\n%s", logs)
	}

	// Check metrics recorded 500
	if metrics.last.status != http.StatusInternalServerError {
		t.Errorf("expected metrics to record 500 status, got %d", metrics.last.status)
	}
}

func TestUUIDGeneration(t *testing.T) {
	p := UUIDProvider{}
	id1 := p.NewID()
	id2 := p.NewID()
	
	if len(id1) < 16 {
		t.Errorf("expected reasonable ID length, got %s", id1)
	}
	if id1 == id2 {
		t.Error("expected different IDs")
	}
}

func TestConcurrentUsage(t *testing.T) {
	// Simple race detector test
	mw := New(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), Options{})

	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func() {
			req := httptest.NewRequest("GET", "/", nil)
			rec := httptest.NewRecorder()
			mw.ServeHTTP(rec, req)
			done <- true
		}()
	}
	for i := 0; i < 10; i++ {
		<-done
	}
}