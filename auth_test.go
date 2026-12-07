package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTokenFileValidation(t *testing.T) {
	t.Setenv("APP_ADDR", "127.0.0.1:0")
	path := filepath.Join(t.TempDir(), "token.txt")
	t.Setenv("APP_TOKEN_FILE", path)
	if _, err := loadConfig(); err == nil {
		t.Fatal("missing token file accepted")
	}
	for _, text := range []string{"", "too-short", strings.Repeat("x", 129), strings.Repeat("x", 32) + "!"} {
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := loadConfig(); err == nil {
			t.Fatal("invalid token accepted")
		}
	}
	want := strings.Repeat("a1", 24)
	if err := os.WriteFile(path, []byte(want+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig()
	if err != nil || cfg.Token != want {
		t.Fatal("valid token rejected", err)
	}
}

func TestProtectedNoteRejectsBeforeChangingData(t *testing.T) {
	cfg := config{Name: "practice", DataDir: t.TempDir(), Token: strings.Repeat("ab", 24)}
	app, err := newApplication(cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, header := range []string{"", "Bearer wrong", "Bearer " + cfg.Token} {
		request := httptest.NewRequest("PUT", "/note", strings.NewReader("private note"))
		request.Header.Set("Authorization", header)
		response := httptest.NewRecorder()
		app.ServeHTTP(response, request)
		want := 401
		if header == "Bearer "+cfg.Token {
			want = 204
		}
		if response.Code != want {
			t.Fatal(response.Code, want)
		}
		if want == 401 {
			if _, err := os.Stat(filepath.Join(cfg.DataDir, "note.txt")); !os.IsNotExist(err) {
				t.Fatal("unauthorized request reached data")
			}
		}
	}
	for _, path := range []string{"/health", "/note"} {
		response := httptest.NewRecorder()
		app.ServeHTTP(response, httptest.NewRequest("GET", path, nil))
		want := 401
		if path == "/health" {
			want = 200
		}
		if response.Code != want || strings.Contains(response.Body.String(), cfg.Token) {
			t.Fatal(response.Code, "credential leaked or wrong status")
		}
	}
}
