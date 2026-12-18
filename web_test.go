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
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara2052"`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
}

func TestDemoAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"count":6`) {
		t.Fatalf("demo api %d", rec.Code)
	}
}

func TestPostAPI(t *testing.T) {
	body := `{"items":[{"name":"x","vibration_mm_s":1,"temperature_c":2,"trend_mm_s_month":3}]}`
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/assess", strings.NewReader(body)))
	if rec.Code != 200 {
		t.Fatalf("post %d %s", rec.Code, rec.Body.String())
	}
	_ = http.MethodPost
}
