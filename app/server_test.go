package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGuardRejectsMutationWithoutOrigin(t *testing.T) {
	a := &App{Port: 18432, Token: "test-token"}
	called := false
	h := a.guard(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:18432/api/action", nil)
	req.Host = "127.0.0.1:18432"
	req.AddCookie(&http.Cookie{Name: "snow", Value: a.Token})
	rec := httptest.NewRecorder()
	h(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
	if called {
		t.Fatal("handler mutável foi executado sem Origin")
	}
}

func TestGuardAllowsMutationFromLocalOrigin(t *testing.T) {
	a := &App{Port: 18432, Token: "test-token"}
	called := false
	h := a.guard(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:18432/api/action", nil)
	req.Host = "127.0.0.1:18432"
	req.Header.Set("Origin", "http://127.0.0.1:18432")
	req.AddCookie(&http.Cookie{Name: "snow", Value: a.Token})
	rec := httptest.NewRecorder()
	h(rec, req)

	if rec.Code != http.StatusNoContent || !called {
		t.Fatalf("status = %d, called = %v; want 204 and true", rec.Code, called)
	}
}

func TestGuardRejectsForeignOrigin(t *testing.T) {
	a := &App{Port: 18432, Token: "test-token"}
	called := false
	h := a.guard(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:18432/api/action", nil)
	req.Host = "127.0.0.1:18432"
	req.Header.Set("Origin", "https://attacker.example")
	req.AddCookie(&http.Cookie{Name: "snow", Value: a.Token})
	rec := httptest.NewRecorder()
	h(rec, req)

	if rec.Code != http.StatusForbidden || called {
		t.Fatalf("status = %d, called = %v; want 403 and false", rec.Code, called)
	}
}

func TestGuardAllowsAuthenticatedReadWithoutOrigin(t *testing.T) {
	a := &App{Port: 18432, Token: "test-token"}
	h := a.guard(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:18432/api/about", nil)
	req.Host = "127.0.0.1:18432"
	req.AddCookie(&http.Cookie{Name: "snow", Value: a.Token})
	rec := httptest.NewRecorder()
	h(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
}
