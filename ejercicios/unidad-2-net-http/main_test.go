package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func llamar(t *testing.T, h http.HandlerFunc, ruta string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, ruta, nil)
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec
}

func TestSimpleHandler(t *testing.T) {
	rec := llamar(t, SimpleHandler, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d, se esperaba 200", rec.Code)
	}
	if got, want := rec.Body.String(), "¡Bienvenido a mi API en Go!"; got != want {
		t.Errorf("cuerpo = %q, se esperaba %q", got, want)
	}
}

func TestHealthHandler(t *testing.T) {
	rec := llamar(t, HealthHandler, "/health")
	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d, se esperaba 200", rec.Code)
	}
	if got := rec.Body.String(); got != "OK" {
		t.Errorf("cuerpo = %q, se esperaba %q", got, "OK")
	}
}
