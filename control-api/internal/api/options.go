package api

import "net/http"

// Authenticator validates incoming requests (e.g., bearer token, mTLS info).
type Authenticator interface {
	Authenticate(r *http.Request) error
}

// Auditor records control-plane events.
type Auditor interface {
	Record(event AuditEvent)
}

// Validator validates resource specifications.
type Validator interface {
	Validate(kind string, spec map[string]any) error
}

// AuditEvent captures a single auditable action.
type AuditEvent struct {
	Method string
	Path   string
	Kind   string
	Name   string
	Actor  string
	Status int
	Error  string
}

// Option configures Server.
type Option func(*Server)

// WithAuthenticator sets an authenticator middleware.
func WithAuthenticator(a Authenticator) Option {
	return func(s *Server) {
		s.authenticator = a
	}
}

// WithAuditor sets an auditor sink.
func WithAuditor(a Auditor) Option {
	return func(s *Server) {
		s.auditor = a
	}
}

// WithValidator sets a resource validator.
func WithValidator(v Validator) Option {
	return func(s *Server) {
		s.validator = v
	}
}
