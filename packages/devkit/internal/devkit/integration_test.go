package devkit

import (
	"context"
	"io"
	"net/http"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Check release metadata and a small response range, without running installers.
func TestLiveDownloads(t *testing.T) {
	if os.Getenv("DEVKIT_LIVE") != "1" {
		t.Skip("set DEVKIT_LIVE=1 to contact software vendors")
	}
	arch := runtime.GOARCH
	if override := os.Getenv("DEVKIT_ARCH"); override != "" {
		arch = override
	}
	for _, entry := range downloadList {
		t.Run(entry.key, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
			defer cancel()
			s, ok := sourceFor(entry.key, arch)
			if !ok {
				t.Fatalf("no download for %s", arch)
			}
			a, err := s.latest(ctx)
			if err != nil {
				t.Fatal(err)
			}
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.Link, nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Range", "bytes=0-63")
			resp, err := s.request(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			var first [64]byte
			if _, err := io.ReadFull(resp.Body, first[:]); err != nil {
				t.Fatal(err)
			}
			if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/") || first[0] == '<' {
				t.Fatal("got a web page instead of a package")
			}
			if resp.StatusCode == 200 && a.Size > 0 && resp.ContentLength > 0 && resp.ContentLength != a.Size {
				t.Fatalf("length %d expected %d", resp.ContentLength, a.Size)
			}
			t.Logf("%s %s (%s)", arch, s.filename(a), resp.Request.URL.Hostname())
		})
	}
}
