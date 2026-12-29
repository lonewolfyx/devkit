package devkit

import (
	"context"
	"net/http"
	"os"
	"runtime"
	"testing"
	"time"
)

// Opt in to reach the real vendor. Only reads release metadata, checksums and
// response headers; it neither downloads the disk images nor runs installers.
func TestLiveJetBrains(t *testing.T) {
	if os.Getenv("DEVKIT_LIVE") != "1" {
		t.Skip("set DEVKIT_LIVE=1 to contact JetBrains")
	}
	for _, p := range catalog {
		if p.JetCode == "" {
			continue
		}
		t.Run(p.Key, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(t.Context(), 55*time.Second)
			defer cancel()
			a, err := latest(ctx, p.JetCode, runtime.GOARCH)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = checksum(ctx, a.ChecksumLink); err != nil {
				t.Fatal(err)
			}
			req, err := http.NewRequestWithContext(ctx, http.MethodHead, a.Link, nil)
			if err != nil {
				t.Fatal(err)
			}
			res, err := downloadsClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			if res.StatusCode != 200 || (res.ContentLength > 0 && res.ContentLength != a.Size) {
				t.Fatalf("HEAD %d, length %d expected %d", res.StatusCode, res.ContentLength, a.Size)
			}
			t.Logf("OK: %s (%d bytes)", a.Link, a.Size)
		})
	}
}
