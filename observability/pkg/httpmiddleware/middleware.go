package httpmiddleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

// MetricsSink records request metrics.
type MetricsSink interface {
	ObserveRequest(ctx context.Context, method, path string, status int, size int64, duration time.Duration)
}

// RequestIDKey is the context key for the request ID.
type RequestIDKey struct{}

// RequestIDProvider generates IDs for requests.
type RequestIDProvider interface {
	NewID() string
}

// TraceIDKey is the context key for a trace identifier.
type TraceIDKey struct{}

// UUIDProvider uses crypto/rand-backed UUIDs.
type UUIDProvider struct{}

func (UUIDProvider) NewID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// Fallback to timestamp if randomness fails (highly unlikely)
		return time.Now().UTC().Format("20060102T150405.000000000")
	}
	return hex.EncodeToString(b)
}

// Options configures the middleware stack.
type Options struct {
	Logger            *log.Logger
	Metrics           MetricsSink
	RequestIDs        RequestIDProvider
	RedactHeaders     map[string]struct{}
	IncludeUserAgent  bool
	IncludeRemoteAddr bool
}

// New creates a middleware that adds request IDs, logging, metrics, and panic recovery.
func New(next http.Handler, opts Options) http.Handler {
	logger := opts.Logger
	if logger == nil {
		logger = log.Default()
	}
	ridp := opts.RequestIDs
	if ridp == nil {
		ridp = UUIDProvider{}
	}

	// Normalize redaction keys to lowercase for case-insensitive matching
	redactions := make(map[string]struct{}, len(opts.RedactHeaders))
	for k := range opts.RedactHeaders {
		redactions[strings.ToLower(k)] = struct{}{}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		// 1. Setup Context & ID
		rid := ridp.NewID()
		traceID := extractTraceID(r, rid)
		r = r.WithContext(context.WithValue(r.Context(), RequestIDKey{}, rid))
		r = r.WithContext(context.WithValue(r.Context(), TraceIDKey{}, traceID))

		// 2. Wrap ResponseWriter
		rw := &responseWriter{ResponseWriter: w}
		
		// 3. Set Response Headers
		w.Header().Set("X-Request-ID", rid)
		w.Header().Set("X-Trace-ID", traceID)

		// 4. Panic Recovery
		defer func() {
			if err := recover(); err != nil {
				// If the header was not written yet, we can send a 500
				if rw.status == 0 {
					http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
					rw.status = http.StatusInternalServerError
				}
			
			// Log the panic with stack trace
			logger.Printf("PANIC: %v\nstack: %s", err, debug.Stack())
			
			// Re-record metrics/logs for the panic case
			duration := time.Since(start)
			recordMetricsAndLogs(r, rw, opts, logger, rid, traceID, duration, redactions)
		}
		}()

		// 5. Serve Request
		next.ServeHTTP(rw, r)

		// 6. Finalize (for non-panic path)
		duration := time.Since(start)
		recordMetricsAndLogs(r, rw, opts, logger, rid, traceID, duration, redactions)
	})
}

func recordMetricsAndLogs(r *http.Request, rw *responseWriter, opts Options, logger *log.Logger, rid, traceID string, duration time.Duration, redactions map[string]struct{}) {
	status := rw.status
	if status == 0 {
		status = http.StatusOK // Default if WriteHeader not called, though rw.Write handles this.
	}

	if opts.Metrics != nil {
		opts.Metrics.ObserveRequest(r.Context(), r.Method, r.URL.Path, status, rw.size, duration)
	}

	// Build log line
	fields := []string{
		"method=" + r.Method,
		"path=" + r.URL.Path,
		"status=" + itoa(status),
		"size=" + strconv.FormatInt(rw.size, 10),
		"duration=" + duration.String(),
		"request_id=" + rid,
		"trace_id=" + traceID,
	}
	
	if opts.IncludeUserAgent {
		ua := maybeRedact("User-Agent", r.UserAgent(), redactions)
		fields = append(fields, "user_agent="+ua)
	}
	if opts.IncludeRemoteAddr && r.RemoteAddr != "" {
		fields = append(fields, "remote_addr="+r.RemoteAddr)
	}

	logger.Print(strings.Join(fields, " "))
}

type responseWriter struct {
	http.ResponseWriter
	status int
	size   int64
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	if rw.status != 0 {
		return
	}
	rw.status = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if rw.status == 0 {
		rw.WriteHeader(http.StatusOK)
	}
	n, err := rw.ResponseWriter.Write(b)
	rw.size += int64(n)
	return n, err
}

// extractTraceID prefers W3C traceparent, then X-Trace-Id, else request id.
func extractTraceID(r *http.Request, fallback string) string {
	if tp := r.Header.Get("traceparent"); tp != "" {
		parts := strings.Split(tp, "-")
		if len(parts) >= 2 && len(parts[1]) >= 16 {
			return parts[1]
		}
	}
	if hdr := r.Header.Get("X-Trace-Id"); hdr != "" {
		return hdr
	}
	return fallback
}

func maybeRedact(headerName, value string, redactions map[string]struct{}) string {
	if value == "" {
		return ""
	}
	if redactions == nil {
		return value
	}
	if _, ok := redactions[strings.ToLower(headerName)]; ok {
		return "[redacted]"
	}
	return value
}

// Small integer to string helper without fmt to keep allocations low.
func itoa(i int) string {
	return strconv.FormatInt(int64(i), 10)
}