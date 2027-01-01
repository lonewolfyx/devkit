package devkit

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTrust(t *testing.T) {
	src, _ := sourceFor("webstorm", "arm64")
	for _, s := range []string{"https://jetbrains.com.evil.example/app.dmg", "https://eviljetbrains.com", "https://other.jetbrains.com/app.dmg", "http://download.jetbrains.com/", "https://user@download.jetbrains.com/app", "https://download.jetbrains.com:4000/", "file:///tmp/file"} {
		if src.permits(s) {
			t.Error("unexpected URL", s)
		}
	}
}

func TestCommandRequiresChecksum(t *testing.T) {
	for _, key := range []string{"pnpm", "claude"} {
		src, _ := sourceFor(key, "arm64")
		src.resolve = nil
		if _, err := src.latest(t.Context()); err == nil || !strings.Contains(err.Error(), "SHA-256") {
			t.Fatalf("%s: accepted command without checksum, %v", key, err)
		}
	}
}

func TestRedirectIsScopedToProduct(t *testing.T) {
	transport := downloadsClient.Transport
	defer func() { downloadsClient.Transport = transport }()
	visited := []string{}
	downloadsClient.Transport = mockTransport(func(req *http.Request) (*http.Response, error) {
		visited = append(visited, req.URL.Host)
		location := "https://releases.warp.dev/Warp.dmg"
		if len(visited) == 2 {
			location = "https://dl.google.com/other.dmg"
		}
		return &http.Response{
			StatusCode: http.StatusFound,
			Header:     http.Header{"Location": {location}},
			Body:       http.NoBody,
		}, nil
	})
	src, _ := sourceFor("warp", "arm64")
	if _, err := src.open(t.Context(), src.url); err == nil || strings.Join(visited, ",") != "app.warp.dev,releases.warp.dev" {
		t.Fatalf("unexpected redirect: %v, visits %v", err, visited)
	}
}

func TestRejectInvalidFeed(t *testing.T) {
	transport := downloadsClient.Transport
	defer func() { downloadsClient.Transport = transport }()
	src, _ := sourceFor("vscode", "arm64")
	for _, data := range []string{
		`{"url":"https://vscode.download.prss.microsoft.com/editor.dmg"}`,
		`{"url":"https://vscode.download.prss.microsoft.com/editor.dmg","sha256hash":"bad"}`,
		`{"url":"https://other.example/editor.dmg","sha256hash":"` + strings.Repeat("a", 64) + `"}`,
	} {
		downloadsClient.Transport = mockTransport(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(data))}, nil
		})
		if _, err := src.latest(t.Context()); err == nil {
			t.Fatalf("accepted invalid release: %s", data)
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
	requireQuarantine(t, dest)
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
		data := releases
		if name, ok := strings.CutSuffix(req.URL.Path, ".sha256"); ok {
			data = strings.Repeat("a", 64) + "  " + filepath.Base(name)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(data))}, nil
	})
	for arch, file := range map[string]string{"amd64": "intel.dmg", "arm64": "arm.dmg"} {
		source, _ := sourceFor("dotmemory", arch)
		a, err := source.latest(t.Context())
		if err != nil || a.Link != "https://download.jetbrains.com/"+file {
			t.Errorf("dotMemory on %s: got %q, %v, want %s", arch, a.Link, err, file)
		}
	}
}

func TestTasks(t *testing.T) {
	ready := make(chan struct{})
	data := testDiskImage(t)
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
	svc.applications = t.TempDir()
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
		if j.Key == "webstorm" && (j.State != "success" || j.Done != int64(len(data)) || j.Total != j.Done ||
			!executable(filepath.Join(svc.applications, "WebStorm.app/Contents/MacOS/test"))) {
			t.Fatalf("installation failed: %+v", j)
		}
	}
	if err := restored.ClearFinished(); err != nil || len(restored.Jobs()) > 0 {
		t.Error("failed to clear history", err)
	}
	if data2, err := os.ReadFile(filepath.Join(restored.dir, "ws.dmg")); err != nil || string(data2) != data {
		t.Error("task cleanup removed installer", err)
	}

	// Saving a newer installer must not mount the image or overwrite either file.
	if err := svc.Download("webstorm"); err != nil {
		t.Fatal(err)
	}
	svc.wg.Wait()
	job := svc.records["webstorm"]
	if job.State != "success" || filepath.Base(job.File) != "ws (1).dmg" {
		t.Fatalf("download-only failed: %+v", job)
	}
	requireQuarantine(t, job.File)
	svc.Shutdown()
	for _, key := range []string{"agentbar", "git", "claude", "pnpm", "npm", "resharper"} {
		if err := svc.Download(key); err == nil || !strings.Contains(err.Error(), "不支持单独下载") {
			t.Errorf("unexpected download-only result for %s: %v", key, err)
		}
	}
}

func TestBrewAndVersion(t *testing.T) {
	dir := t.TempDir()
	// This fake executable only inspects argv. No real installations in tests.
	brew := filepath.Join(dir, "brew")
	script := "#!/bin/sh\n[ \"$#\" = 3 ] && [ \"$1\" = install ] && [ \"$2\" = --cask ] && [ \"$3\" = codex-ecosystem/tap/codex-agent-bar ] && exit 0\necho 'Error: test refusal' >&2\nexit 2\n"
	if err := os.WriteFile(brew, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	agent, _ := product("agentbar")
	agent.BrewPackage = "codex-ecosystem/tap/codex-agent-bar"
	if err := installAgentBar(t.Context(), brew, agent); err != nil {
		t.Fatal(err)
	}
	figma, _ := product("figma")
	if err := installAgentBar(t.Context(), brew, figma); err == nil {
		t.Fatal("unexpected brew install")
	}
	agent.BrewPackage = "bad"
	if err := installAgentBar(t.Context(), brew, agent); err == nil || !strings.Contains(err.Error(), "test refusal") {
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
