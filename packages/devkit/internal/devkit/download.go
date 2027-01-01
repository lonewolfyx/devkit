package devkit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const maxPackageSize = 12 << 30

var downloadsClient = &http.Client{Timeout: 2 * time.Hour}

type reporter func(state, message string, done, total int64)

func (s downloadSource) permits(link string) bool {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Host == "" || u.Host != u.Hostname() {
		return false
	}
	base, err := url.Parse(s.url)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == base.Hostname() || slices.Contains(s.hosts, host)
}

func (s downloadSource) request(req *http.Request) (*http.Response, error) {
	if !s.permits(req.URL.String()) {
		return nil, errors.New("下载地址不在此软件的官方来源清单中")
	}
	req.Header.Set("User-Agent", "DevKit/1.0 (Macintosh; Mac OS X)")
	client := *downloadsClient
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) > 8 || !s.permits(next.URL.String()) {
			return errors.New("未通过下载来源检查")
		}
		return nil
	}
	resp, err := client.Do(req)
	if err != nil {
		// Redirect URLs can contain short-lived CDN access tokens.
		var requestErr *url.Error
		if errors.As(err, &requestErr) {
			err = requestErr.Err
		}
		return nil, fmt.Errorf("连接 %s 失败：%w", req.URL.Hostname(), err)
	}
	if resp.StatusCode != http.StatusOK && !(req.Header.Get("Range") != "" && resp.StatusCode == http.StatusPartialContent) {
		resp.Body.Close()
		return nil, fmt.Errorf("%s 暂时无法提供下载：HTTP %d", req.URL.Hostname(), resp.StatusCode)
	}
	return resp, nil
}

func (s downloadSource) open(ctx context.Context, link string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return nil, errors.New("下载地址无效")
	}
	return s.request(req)
}

func (s downloadSource) metadata(ctx context.Context, link string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	resp, err := s.open(ctx, link)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	const limit = 4 << 20
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(b) > limit {
		return nil, errors.New("无法读取官方版本信息")
	}
	return b, nil
}

func (s downloadSource) filename(a artifact) string {
	switch s.format {
	case "binary":
		return "claude"
	case "tar.gz":
		return "pnpm.tar.gz"
	case "zip-dmg":
		return s.key + ".zip"
	default:
		if name := path.Base(a.Link); strings.HasSuffix(name, "."+s.format) && !strings.ContainsAny(name, "?%#") {
			return name
		}
		return s.key + "." + s.format
	}
}

func (s downloadSource) download(ctx context.Context, folder string, report reporter) (string, error) {
	report("preparing", "正在获取官方安装包信息", 0, 0)
	a, err := s.latest(ctx)
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(folder, 0755); err != nil {
		return "", err
	}
	resp, err := s.open(ctx, a.Link)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if strings.HasPrefix(strings.ToLower(resp.Header.Get("Content-Type")), "text/") {
		return "", errors.New("官网返回了网页，请检查下载地址")
	}
	if a.Size > 0 && resp.ContentLength > 0 && a.Size != resp.ContentLength {
		return "", errors.New("安装包大小与官方发布信息不一致")
	}
	if a.Size == 0 {
		a.Size = max(0, resp.ContentLength)
	}
	return receive(ctx, resp.Body, a.Size, a.SHA256, folder, s.filename(a), report)
}

// Publish the complete file without ever replacing another download. A zero
// size is allowed for servers which stream without a Content-Length header.
func receive(ctx context.Context, body io.Reader, size int64, want, folder, name string, report reporter) (string, error) {
	if name != filepath.Base(name) || strings.HasPrefix(name, ".") || name == "" || strings.ContainsAny(name, "\x00\r\n\\") {
		return "", errors.New("安装包文件名无效")
	}
	if size < 0 || size > maxPackageSize {
		return "", errors.New("安装包大小无效")
	}
	f, err := os.CreateTemp(folder, ".devkit-*.part")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	h := sha256.New()
	var out io.Writer = f
	if want != "" {
		out = io.MultiWriter(f, h)
	}
	limit := int64(maxPackageSize)
	if size > 0 {
		limit = size
	}
	buf := make([]byte, 128*1024)
	var n int64
	var last time.Time
	src := io.LimitReader(body, limit+1)
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		count, readErr := src.Read(buf)
		if count > 0 {
			if _, err := out.Write(buf[:count]); err != nil {
				return "", fmt.Errorf("写入安装包失败：%w", err)
			}
			n += int64(count)
			if time.Since(last) > 200*time.Millisecond {
				report("downloading", name, n, size)
				last = time.Now()
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return "", fmt.Errorf("下载中断：%w", readErr)
		}
	}
	if err = f.Close(); err != nil {
		return "", err
	}
	report("verifying", "正在检查安装包", n, n)
	if n == 0 || n > limit || (size > 0 && n != size) || (want != "" && hex.EncodeToString(h.Sum(nil)) != want) {
		return "", errors.New("安装包不完整或校验失败，已丢弃未通过校验的文件")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	ext := filepath.Ext(name)
	// Files in Downloads can be opened from Finder as soon as they appear.
	// Mark them before publishing the link, including for cancelled installs.
	if ext == ".dmg" || ext == ".pkg" || ext == ".zip" {
		if err := quarantine(f.Name()); err != nil {
			return "", err
		}
	}
	for i := 0; i < 1000; i++ {
		target := filepath.Join(folder, name)
		if i > 0 {
			target = filepath.Join(folder, fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(name, ext), i, ext))
		}
		err = os.Link(f.Name(), target)
		if err == nil {
			return target, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return "", err
		}
	}
	return "", errors.New("同名文件过多，请先清理下载目录")
}
