package main

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// init in main.go parses the flags, so the test flags have to be registered
// before it runs. Package variables are initialized before any init function.
var _ = func() bool {
	testing.Init()
	return true
}()

// setConfig sets the flag variables and restores them after the test.
func setConfig(t *testing.T, d, p, c, k string) {
	t.Helper()
	oldDir, oldPort, oldCrt, oldKey := dir, port, crtFile, keyFile
	t.Cleanup(func() { dir, port, crtFile, keyFile = oldDir, oldPort, oldCrt, oldKey })
	dir, port, crtFile, keyFile = d, p, c, k
}

// captureStdout returns everything f prints to stdout.
func captureStdout(t *testing.T, f func()) string {
	t.Helper()
	out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = out.Close() }()
	old := os.Stdout
	os.Stdout = out
	defer func() { os.Stdout = old }()
	f()
	if _, err := out.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(out)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCheckConfig(t *testing.T) {
	d := t.TempDir()
	file := filepath.Join(d, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, dir, crt, key string
		wantErr             bool
	}{
		{"http", d, "", "", false},
		{"https", d, "c.pem", "k.pem", false},
		{"certificate only", d, "c.pem", "", true},
		{"key only", d, "", "k.pem", true},
		{"missing directory", filepath.Join(d, "nope"), "", "", true},
		{"not a directory", file, "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setConfig(t, tt.dir, "", tt.crt, tt.key)
			if err := checkConfig(); (err != nil) != tt.wantErr {
				t.Errorf("checkConfig() = %v, want error: %t", err, tt.wantErr)
			}
		})
	}
}

func TestRunPortInUse(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	setConfig(t, t.TempDir(), l.Addr().String(), "", "")
	if err := run(); err == nil {
		t.Error("run() = nil, want an error")
	}
}

func TestServer(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "hello.txt"), []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	setConfig(t, d, "", "", "")
	srv := newServer()
	if srv.ReadHeaderTimeout <= 0 || srv.IdleTimeout <= 0 {
		t.Error("server timeouts are not set")
	}

	w := httptest.NewRecorder()
	srv.Handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/hello.txt", nil))
	if w.Code != http.StatusOK || w.Body.String() != "hello" {
		t.Errorf("got %d %q, want 200 \"hello\"", w.Code, w.Body)
	}

	log := captureStdout(t, func() {
		r := httptest.NewRequest(http.MethodGet, "/x%0Aforged%1b%5B31m", nil)
		srv.Handler.ServeHTTP(httptest.NewRecorder(), r)
	})
	if strings.Count(log, "\n") != 2 || strings.Contains(log, "\x1b") {
		t.Errorf("path is not escaped in the log: %q", log)
	}
}
