package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1272"`) ||
		!strings.Contains(rec.Body.String(), `"porta":12720`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndPanel(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Data Analyst") ||
		!strings.Contains(rec.Body.String(), `"fill_rate_pct":60.61`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"roles":[{"title":"Nurse","department":"Care","openings":5,"filled":5,"target_days":30,"avg_days":25,"candidates":80}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/panel", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"complete"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/panel", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/panel", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET on POST route should 405")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1272") {
		t.Fatal("page")
	}
}
