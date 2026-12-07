package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNoteSurvivesNewApplicationAndRejectsOversize(t *testing.T) {
	cfg := config{Name: "practice", DataDir: t.TempDir()}
	app, err := newApplication(cfg)
	if err != nil {
		t.Fatal(err)
	}
	put := func(text string) int {
		response := httptest.NewRecorder()
		app.ServeHTTP(response, httptest.NewRequest(http.MethodPut, "/note", strings.NewReader(text)))
		return response.Code
	}
	if code := put("remember the volume"); code != 204 {
		t.Fatal(code)
	}
	if code := put(strings.Repeat("x", 1025)); code != 413 {
		t.Fatal(code)
	}
	app, err = newApplication(cfg)
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	app.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/note", nil))
	if response.Code != 200 || response.Body.String() != "remember the volume" {
		t.Fatal(response.Code, response.Body.String())
	}
	if err := os.WriteFile(filepath.Join(cfg.DataDir, "blocked"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := newApplication(config{DataDir: filepath.Join(cfg.DataDir, "blocked", "child")}); err == nil {
		t.Fatal("accepted file as parent directory")
	}
}

func TestNoteIsEmptyWhenFileMissing(t *testing.T) {
	app, err := newApplication(config{Name: "practice", DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	app.ServeHTTP(response, httptest.NewRequest("GET", "/note", nil))
	data, err := io.ReadAll(response.Result().Body)
	if err != nil || len(data) != 0 || response.Code != 200 {
		t.Fatal(string(data), err)
	}
}
