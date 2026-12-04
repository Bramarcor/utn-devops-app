package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetenv(t *testing.T) {
	t.Setenv("UTN_DEVOPS_TEST_SET", "valor")

	if got := getenv("UTN_DEVOPS_TEST_SET", "default"); got != "valor" {
		t.Fatalf("getenv con variable definida = %q, se esperaba %q", got, "valor")
	}
	if got := getenv("UTN_DEVOPS_TEST_UNSET", "default"); got != "default" {
		t.Fatalf("getenv sin variable = %q, se esperaba %q", got, "default")
	}
}

func TestEscaparLike(t *testing.T) {
	casos := []struct {
		entrada  string
		esperado string
	}{
		{"", ""},
		{"texto normal", "texto normal"},
		{"%", `\%`},
		{"_", `\_`},
		{`\`, `\\`},
		{"50%_off", `50\%\_off`},
	}

	for _, c := range casos {
		if got := escaparLike(c.entrada); got != c.esperado {
			t.Errorf("escaparLike(%q) = %q, se esperaba %q", c.entrada, got, c.esperado)
		}
	}
}

func TestGuardarHandlerRechazaMetodoIncorrecto(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/guardar", nil)
	rec := httptest.NewRecorder()

	guardarHandler(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("codigo = %d, se esperaba %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestGuardarHandlerRechazaDatoVacio(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/guardar", strings.NewReader("dato="))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	guardarHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("codigo = %d, se esperaba %d", rec.Code, http.StatusBadRequest)
	}
}

func TestGuardarHandlerRechazaDatoMuyLargo(t *testing.T) {
	dato := strings.Repeat("a", maxDatoLen+1)
	req := httptest.NewRequest(http.MethodPost, "/guardar", strings.NewReader("dato="+dato))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	guardarHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("codigo = %d, se esperaba %d", rec.Code, http.StatusBadRequest)
	}
}

func TestIndexHandlerRutaDesconocida(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/no-existe", nil)
	rec := httptest.NewRecorder()

	indexHandler(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("codigo = %d, se esperaba %d", rec.Code, http.StatusNotFound)
	}
}
