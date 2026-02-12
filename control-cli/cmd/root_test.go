package cmd

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthCommand(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("ok"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	root := NewRootCmd(srv.Client())
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"--base-url", srv.URL, "health"})

	if err := root.Execute(); err != nil {
		t.Fatalf("health command failed: %v", err)
	}
}

func TestApplyCommand(t *testing.T) {
	var received string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		data, _ := io.ReadAll(r.Body)
		received = string(data)
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"status":"ok"}`))
	}))
	defer srv.Close()

	root := NewRootCmd(srv.Client())
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"--base-url", srv.URL, "apply", "Widget"})
	root.SetIn(bytes.NewBufferString(`{"name":"w1"}`))

	if err := root.Execute(); err != nil {
		t.Fatalf("apply command failed: %v", err)
	}
	if received == "" {
		t.Fatalf("expected payload sent to server")
	}
}

func TestGetCommandUsesBearer(t *testing.T) {
	const token = "t0k3n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+token {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"items":[]}`))
	}))
	defer srv.Close()

	root := NewRootCmd(srv.Client())
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetArgs([]string{"--base-url", srv.URL, "--bearer", token, "get", "Widget"})

	if err := root.Execute(); err != nil {
		t.Fatalf("get command failed: %v", err)
	}
}
