package devkit

import (
	"archive/zip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func requireQuarantine(t *testing.T, file string) {
	t.Helper()
	if n, err := unix.Getxattr(file, "com.apple.quarantine", nil); err != nil || n == 0 {
		t.Fatalf("missing quarantine attribute on %s: %v", file, err)
	}
}

func TestZIPPaths(t *testing.T) {
	for _, tc := range []struct{ name, member, link string }{
		{"parent", "../outside", ""},
		{"outside link", "App.app/link", "../../outside"},
		{"write via link", "App.app/link/child", "Resources"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "unsafe.zip")
			out, err := os.Create(file)
			if err != nil {
				t.Fatal(err)
			}
			w := zip.NewWriter(out)
			if tc.link != "" {
				h := &zip.FileHeader{Name: "App.app/link"}
				h.SetMode(os.ModeSymlink | 0777)
				l, err := w.CreateHeader(h)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := l.Write([]byte(tc.link)); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := w.Create(tc.member); err != nil {
				t.Fatal(err)
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			if err := out.Close(); err != nil {
				t.Fatal(err)
			}
			if err := extractZIP(t.Context(), file, t.TempDir()); err == nil {
				t.Fatal("unsafe ZIP was accepted")
			}
		})
	}
}

func tool(t *testing.T, program string, args ...string) {
	t.Helper()
	if out, err := exec.CommandContext(t.Context(), program, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s: %v, %s", program, err, out)
	}
}

func testBundle(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	app := filepath.Join(dir, "WebStorm.app")
	contents := filepath.Join(app, "Contents")
	if err := os.MkdirAll(filepath.Join(contents, "MacOS"), 0755); err != nil {
		t.Fatal(err)
	}
	info := `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>com.jetbrains.WebStorm</string>
<key>CFBundleExecutable</key><string>test</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleVersion</key><string>1.0</string>
</dict></plist>`
	if err := os.WriteFile(filepath.Join(contents, "Info.plist"), []byte(info), 0644); err != nil {
		t.Fatal(err)
	}
	tool(t, "/bin/cp", "/usr/bin/true", filepath.Join(contents, "MacOS/test"))
	tool(t, "/usr/bin/codesign", "--force", "--sign", "-", app)
	return dir
}

func testDiskImage(t *testing.T) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "installer.dmg")
	tool(t, "/usr/bin/hdiutil", "create", "-quiet", "-fs", "HFS+", "-srcfolder", testBundle(t), file)
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestZIPInstall(t *testing.T) {
	p, _ := product("webstorm")
	p.Installer = "zip"
	dir := t.TempDir()
	file := filepath.Join(dir, "test.zip")
	tool(t, "/usr/bin/ditto", "-c", "-k", testBundle(t), file)
	applications := t.TempDir()
	if err := installApplication(t.Context(), p, file, applications); err != nil {
		t.Fatal(err)
	}
	requireQuarantine(t, filepath.Join(applications, "WebStorm.app"))
	if err := installApplication(t.Context(), p, file, applications); err == nil || !strings.Contains(err.Error(), "已存在") {
		t.Fatalf("existing app should be protected: %v", err)
	}
	p.BundleIDs = []string{"com.example.unexpected"}
	empty := t.TempDir()
	if err := installApplication(t.Context(), p, file, empty); err == nil || !strings.Contains(err.Error(), "应用标识") {
		t.Fatalf("wrong app should be rejected: %v", err)
	}
	if files, err := os.ReadDir(empty); err != nil || len(files) != 0 {
		t.Fatalf("staged files left behind: %v %v", files, err)
	}
}

func TestDamagedAppIsNotInstalled(t *testing.T) {
	dir := testBundle(t)
	file := filepath.Join(dir, "WebStorm.app", "Contents", "MacOS", "test")
	if err := os.WriteFile(file, []byte("invalid"), 0755); err != nil {
		t.Fatal(err)
	}
	p, _ := product("webstorm")
	dest := t.TempDir()
	if err := copyApplication(t.Context(), p, dir, dest); err == nil || !strings.Contains(err.Error(), "签名") {
		t.Fatalf("damaged application must be rejected: %v", err)
	}
	if files, err := os.ReadDir(dest); err != nil || len(files) != 0 {
		t.Fatalf("damaged application left behind: %v %v", files, err)
	}
}
