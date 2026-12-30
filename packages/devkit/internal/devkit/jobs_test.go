package devkit

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestTrust(t *testing.T) {
	for _, s := range []string{"https://jetbrains.com.evil.example/app.dmg", "https://eviljetbrains.com", "http://download.jetbrains.com/", "https://user@download.jetbrains.com/app", "https://cdn.jetbrains.com:4000/", "file:///tmp/file"} {
		u, err := url.Parse(s)
		if err != nil || trustedURL(u) {
			t.Error("unexpected URL", s)
		}
	}
}

func TestReceive(t *testing.T) {
	payload := []byte("test package")
	hash := fmt.Sprintf("%x", sha256.Sum256(payload))
	folder := t.TempDir()
	report := func(string, string, int64, int64) {}
	existing := filepath.Join(folder, "app.dmg")
	if err := os.WriteFile(existing, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	dest, err := receive(t.Context(), bytes.NewReader(payload), int64(len(payload)), hash, folder, "app.dmg", report)
	if err != nil || filepath.Base(dest) != "app (1).dmg" {
		t.Fatal(dest, err)
	}
	orig, _ := os.ReadFile(existing)
	saved, _ := os.ReadFile(dest)
	if string(orig) != "original" || !bytes.Equal(saved, payload) {
		t.Fatal("original modified or download corrupted")
	}
	for _, tc := range []struct {
		name, hash string
		size       int64
	}{
		{"bad.dmg", strings.Repeat("0", 64), int64(len(payload))},
		{"truncated.dmg", hash, 1000},
		{"oversize.dmg", hash, 2},
		{"../outside.dmg", hash, int64(len(payload))},
	} {
		if _, err = receive(t.Context(), bytes.NewReader(payload), tc.size, tc.hash, folder, tc.name, report); err == nil {
			t.Fatal("invalid download accepted", tc.name)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = receive(ctx, bytes.NewReader(payload), int64(len(payload)), hash, folder, "cancel.dmg", report); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if files, _ := os.ReadDir(folder); len(files) != 2 {
		t.Fatal("partial files left over", files)
	}
}

type mockTransport func(req *http.Request) (*http.Response, error)

func (m mockTransport) RoundTrip(req *http.Request) (*http.Response, error) { return m(req) }

func TestJetBrainsMacDownloads(t *testing.T) {
	const releases = `{"DM":[{"downloads":{
		"mac":{"link":"https://download.jetbrains.com/intel.dmg","size":1,"checksumLink":"https://download.jetbrains.com/intel.dmg.sha256"},
		"macARM64":{"link":"https://download.jetbrains.com/arm.dmg","size":2,"checksumLink":"https://download.jetbrains.com/arm.dmg.sha256"}
	}}]}`
	transport := downloadsClient.Transport
	defer func() { downloadsClient.Transport = transport }()
	downloadsClient.Transport = mockTransport(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(releases))}, nil
	})
	for arch, file := range map[string]string{"amd64": "intel.dmg", "arm64": "arm.dmg"} {
		a, err := latest(t.Context(), "DM", arch)
		if err != nil || a.Link != "https://download.jetbrains.com/"+file {
			t.Errorf("dotMemory on %s: got %q, %v, want %s", arch, a.Link, err, file)
		}
	}
}

func TestTasks(t *testing.T) {
	ready := make(chan struct{})
	const data = "installer bytes"
	transport := downloadsClient.Transport
	defer func() { downloadsClient.Transport = transport }()
	downloadsClient.Transport = mockTransport(func(req *http.Request) (*http.Response, error) {
		var payload string
		switch {
		case req.URL.Query().Get("code") == "DG":
			close(ready)
			<-req.Context().Done()
			return nil, req.Context().Err()
		case req.URL.Query().Get("code") == "WS":
			asset := fmt.Sprintf("{\"link\":\"https://download.jetbrains.com/ws.dmg\",\"size\":%d,\"checksumLink\":\"https://download.jetbrains.com/ws.dmg.sha256\"}", len(data))
			payload = fmt.Sprintf("{\"WS\":[{\"downloads\":{\"macM1\":%s,\"mac\":%s}}]}", asset, asset)
		case req.URL.Path == "/ws.dmg.sha256":
			payload = fmt.Sprintf("%x  ws.dmg", sha256.Sum256([]byte(data)))
		case req.URL.Path == "/ws.dmg":
			payload = data
		default:
			return nil, fmt.Errorf("unexpected endpoint %s", req.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(payload))}, nil
	})
	dir := t.TempDir()
	svc := New(dir, dir, dir)
	defer svc.Shutdown()
	if err := svc.Start("datagrip"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ready:
	case <-time.After(3 * time.Second):
		t.Fatal("task did not start")
	}
	if err := svc.Start("datagrip"); err == nil {
		t.Fatal("duplicate task")
	}
	if err := svc.ClearFinished(); err != nil || len(svc.Jobs()) != 1 {
		t.Fatal("cleared a running job", err)
	}
	if err := svc.Start("webstorm"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Cancel("datagrip"); err != nil {
		t.Fatal(err)
	}
	svc.wg.Wait()
	if svc.HasActive() {
		t.Fatal("unexpected running task")
	}
	restored := New(dir, dir, dir)
	if len(restored.Jobs()) != 2 {
		t.Fatal("jobs did not persist", restored.Jobs())
	}
	for _, j := range restored.Jobs() {
		if j.Key == "datagrip" && j.State != "cancelled" {
			t.Fatalf("cancel failed: %+v", j)
		}
		if j.Key == "webstorm" && (j.State != "success" || j.Done != j.Total || j.Total != int64(len(data))) {
			t.Fatalf("download failed: %+v", j)
		}
	}
	if err := restored.ClearFinished(); err != nil || len(restored.Jobs()) > 0 {
		t.Error("failed to clear history", err)
	}
	if data2, err := os.ReadFile(filepath.Join(restored.dir, "ws.dmg")); err != nil || string(data2) != data {
		t.Error("task cleanup removed installer", err)
	}
}

func TestBrewAndVersion(t *testing.T) {
	dir := t.TempDir()
	// This fake executable only inspects argv. No real installations in tests.
	brew := filepath.Join(dir, "brew")
	script := "#!/bin/sh\n[ \"$#\" = 3 ] && [ \"$1\" = install ] && [ \"$2\" = --cask ] && [ \"$3\" = figma ] && exit 0\necho 'Error: test refusal' >&2\nexit 2\n"
	if err := os.WriteFile(brew, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	figma, _ := product("figma")
	npm, _ := product("npm")
	report := func(string, string, int64, int64) {}
	if err := install(t.Context(), brew, figma, report); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(brewArgs(npm), []string{"install", "node"}) {
		t.Error("npm ships with node")
	}
	if err := install(t.Context(), brew, npm, report); err == nil || !strings.Contains(err.Error(), "test refusal") {
		t.Fatal("missing install error", err)
	}
	for _, v := range []string{"v9.0.0", "v22.3.0", "v22.14.0"} {
		bin := filepath.Join(dir, ".nvm/versions/node", v, "bin")
		if err := os.MkdirAll(bin, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(bin, "pnpm"), []byte("#!/bin/sh\n[ \"$1\" = '--version' ] && echo '"+v+"'\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", "/bin:/usr/bin")
	svc := New(dir, dir, dir)
	if v, err := svc.Verify(t.Context(), "pnpm"); err != nil || v != "v22.14.0" {
		t.Fatal("could not verify nvm package", v, err)
	}
	if _, err := svc.Verify(t.Context(), "webstorm"); err == nil {
		t.Fatal("GUI app used as command")
	}
}
