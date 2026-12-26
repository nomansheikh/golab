package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHome(t *testing.T) {
	rec := httptest.NewRecorder()
	routes().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Contact us") {
		t.Fatalf("got %d: %s", rec.Code, rec.Body)
	}
}

func TestMessages(t *testing.T) {
	tests := []struct {
		name, body string
		want       int
	}{
		{"valid", `{"name":"Ana","email":"ana@example.org","message":"Hello there, team"}`, 200},
		{"no name", `{"email":"ana@example.org","message":"Hello there, team"}`, 400},
		{"bad email", `{"name":"Ana","email":"nope","message":"Hello there, team"}`, 400},
		{"short message", `{"name":"Ana","email":"ana@example.org","message":"hi"}`, 400},
		{"unknown field", `{"name":"Ana","admin":true}`, 400},
		{"broken json", `{`, 400},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest("POST", "/api/messages", strings.NewReader(tc.body))
			routes().ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("got %d, want %d: %s", rec.Code, tc.want, rec.Body)
			}
		})
	}
}
