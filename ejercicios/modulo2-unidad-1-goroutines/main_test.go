package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func TestAggregateHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/aggregate", nil)
	rec := httptest.NewRecorder()

	inicio := time.Now()
	AggregateHandler(rec, req)
	duracion := time.Since(inicio)

	if rec.Code != http.StatusOK {
		t.Fatalf("código = %d, se esperaba 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}

	var cuerpo struct {
		Status string   `json:"status"`
		Items  []string `json:"items"`
		Took   string   `json:"took"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cuerpo); err != nil {
		t.Fatalf("la respuesta no es JSON válido: %v", err)
	}
	if cuerpo.Status != "success" {
		t.Errorf("status = %q", cuerpo.Status)
	}
	esperado := []string{"Datos de Servicio A", "Datos de Servicio B"}
	if !reflect.DeepEqual(cuerpo.Items, esperado) {
		t.Errorf("items = %v, se esperaba %v", cuerpo.Items, esperado)
	}
	if cuerpo.Took == "" {
		t.Error("falta el campo took")
	}

	// Cada servicio tarda 1 s. En paralelo el total ronda 1 s;
	// en secuencial serían 2 s.
	if duracion < time.Second {
		t.Errorf("tardó %v, menos que el retraso simulado", duracion)
	}
	if duracion >= 1800*time.Millisecond {
		t.Errorf("tardó %v: las consultas no se ejecutaron en paralelo", duracion)
	}
}
