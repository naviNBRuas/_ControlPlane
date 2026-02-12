package api

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// ResourceBackend abstracts resource CRUD for the API.
type ResourceBackend interface {
	Get(ctx context.Context, kind, name string) (map[string]any, error)
	Create(ctx context.Context, kind string, spec map[string]any) (map[string]any, error)
	Update(ctx context.Context, kind, name string, spec map[string]any) (map[string]any, error)
	Delete(ctx context.Context, kind, name string) error
	List(ctx context.Context, kind string) ([]map[string]any, error)
}

// Server is the control API HTTP server.
type Server struct {
	backend       ResourceBackend
	logger        *log.Logger
	router        chi.Router
	authenticator Authenticator
	auditor       Auditor
	validator     Validator
}

// NewServer constructs the control API server.
func NewServer(backend ResourceBackend, logger *log.Logger, opts ...Option) *Server {
	s := &Server{
		backend: backend,
		logger:  logger,
		router:  chi.NewRouter(),
	}
	for _, opt := range opts {
		opt(s)
	}
	s.setupRoutes()
	return s
}

func (s *Server) setupRoutes() {
	s.router.Use(middleware.RequestID)
	s.router.Use(middleware.RealIP)
	s.router.Use(middleware.Logger)
	s.router.Use(middleware.Recoverer)
	s.router.Use(middleware.Timeout(30 * time.Second))

	if s.authenticator != nil {
		s.router.Use(s.authMiddleware())
	}

	s.router.Route("/api/v1", func(r chi.Router) {
		r.Get("/resources/{kind}", s.handleListResources)
		r.Post("/resources/{kind}", s.handleCreateResource)
		r.Get("/resources/{kind}/{name}", s.handleGetResource)
		r.Put("/resources/{kind}/{name}", s.handleUpdateResource)
		r.Delete("/resources/{kind}/{name}", s.handleDeleteResource)
	})

	s.router.Get("/health", s.handleHealth)
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleListResources(w http.ResponseWriter, r *http.Request) {
	kind := chi.URLParam(r, "kind")
	resources, err := s.backend.List(r.Context(), kind)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"items": resources})
}

func (s *Server) handleGetResource(w http.ResponseWriter, r *http.Request) {
	kind := chi.URLParam(r, "kind")
	name := chi.URLParam(r, "name")
	res, err := s.backend.Get(r.Context(), kind, name)
	if err != nil {
		if err.Error() == "resource not found" {
			WriteError(w, http.StatusNotFound, err.Error())
		} else {
			WriteError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	WriteJSON(w, http.StatusOK, res)
}

func (s *Server) handleCreateResource(w http.ResponseWriter, r *http.Request) {
	kind := chi.URLParam(r, "kind")
	var body struct {
		Name string         `json:"name"`
		Spec map[string]any `json:"spec"`
	}
	if err := ReadJSON(r, &body); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if body.Name == "" {
		WriteError(w, http.StatusBadRequest, "name required")
		return
	}

	if s.validator != nil {
		if err := s.validator.Validate(kind, body.Spec); err != nil {
			WriteError(w, http.StatusBadRequest, err.Error())
			s.audit(r, kind, body.Name, http.StatusBadRequest, err)
			return
		}
	}

	res, err := s.backend.Create(r.Context(), kind, map[string]any{"name": body.Name, "spec": body.Spec})
	if err != nil {
		WriteError(w, http.StatusInternalServerError, err.Error())
		s.audit(r, kind, body.Name, http.StatusInternalServerError, err)
		return
	}

	WriteJSON(w, http.StatusCreated, res)
	s.audit(r, kind, body.Name, http.StatusCreated, nil)
}

func (s *Server) handleUpdateResource(w http.ResponseWriter, r *http.Request) {
	kind := chi.URLParam(r, "kind")
	name := chi.URLParam(r, "name")
	var body struct {
		Spec map[string]any `json:"spec"`
	}
	if err := ReadJSON(r, &body); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if s.validator != nil {
		if err := s.validator.Validate(kind, body.Spec); err != nil {
			WriteError(w, http.StatusBadRequest, err.Error())
			s.audit(r, kind, name, http.StatusBadRequest, err)
			return
		}
	}

	res, err := s.backend.Update(r.Context(), kind, name, body.Spec)
	if err != nil {
		if err.Error() == "resource not found" {
			WriteError(w, http.StatusNotFound, err.Error())
			s.audit(r, kind, name, http.StatusNotFound, err)
		} else if err.Error() == "resource conflict" {
			WriteError(w, http.StatusConflict, err.Error())
			s.audit(r, kind, name, http.StatusConflict, err)
		} else {
			WriteError(w, http.StatusInternalServerError, err.Error())
			s.audit(r, kind, name, http.StatusInternalServerError, err)
		}
		return
	}

	WriteJSON(w, http.StatusOK, res)
	s.audit(r, kind, name, http.StatusOK, nil)
}

func (s *Server) handleDeleteResource(w http.ResponseWriter, r *http.Request) {
	kind := chi.URLParam(r, "kind")
	name := chi.URLParam(r, "name")
	if err := s.backend.Delete(r.Context(), kind, name); err != nil {
		if err.Error() == "resource not found" {
			WriteError(w, http.StatusNotFound, err.Error())
			s.audit(r, kind, name, http.StatusNotFound, err)
		} else {
			WriteError(w, http.StatusInternalServerError, err.Error())
			s.audit(r, kind, name, http.StatusInternalServerError, err)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
	s.audit(r, kind, name, http.StatusNoContent, nil)
}

func (s *Server) authMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if s.authenticator == nil {
				next.ServeHTTP(w, r)
				return
			}
			if err := s.authenticator.Authenticate(r); err != nil {
				WriteError(w, http.StatusUnauthorized, "unauthorized")
				s.audit(r, chi.URLParam(r, "kind"), chi.URLParam(r, "name"), http.StatusUnauthorized, err)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (s *Server) audit(r *http.Request, kind, name string, status int, err error) {
	if s.auditor == nil {
		return
	}
	actor := r.Header.Get("Authorization")
	ev := AuditEvent{
		Method: r.Method,
		Path:   r.URL.Path,
		Kind:   kind,
		Name:   name,
		Actor:  actor,
		Status: status,
	}
	if err != nil {
		ev.Error = err.Error()
	}
	s.auditor.Record(ev)
}
