package devkit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/lonewolfyx/devkit/packages/devkit/modules/desktop"
)

type artifact struct {
	Link         string
	Size         int64
	ChecksumLink string
}

type release struct {
	Downloads map[string]artifact
	Version   string
}

func trustedURL(u *url.URL) bool {
	return u.Scheme == "https" && u.User == nil && u.Port() == "" && (u.Hostname() == "jetbrains.com" || strings.HasSuffix(u.Hostname(), ".jetbrains.com"))
}

var downloadsClient = &http.Client{
	Timeout: 2 * time.Hour,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 8 || !trustedURL(req.URL) {
			return errors.New("未通过下载来源检查")
		}
		return nil
	},
}

func openDownload(ctx context.Context, link string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", link, nil)
	if err != nil || !trustedURL(req.URL) {
		return nil, errors.New("不是 JetBrains 的 HTTPS 下载地址")
	}
	resp, err := downloadsClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("无法连接 JetBrains，请检查网络或重试：%w", err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("JetBrains 暂时无法提供下载：HTTP %d", resp.StatusCode)
	}
	return resp.Body, nil
}

func latest(ctx context.Context, code, arch string) (artifact, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	body, err := openDownload(ctx, "https://data.services.jetbrains.com/products/releases?code="+url.QueryEscape(code)+"&latest=true&type=release")
	if err != nil {
		return artifact{}, err
	}
	defer body.Close()
	releases := map[string][]release{}
	if err = json.NewDecoder(io.LimitReader(body, 2<<20)).Decode(&releases); err != nil || len(releases[code]) == 0 {
		return artifact{}, errors.New("暂时无法读取官方版本信息，请稍后再试")
	}
	files := releases[code][0].Downloads
	a := files["mac"]
	if arch == "arm64" {
		// dotMemory and dotTrace use macARM64 instead of the IDEs' macM1.
		var ok bool
		if a, ok = files["macM1"]; !ok {
			a = files["macARM64"]
		}
	}
	if !strings.HasSuffix(a.Link, ".dmg") || a.Size < 1 || a.ChecksumLink != a.Link+".sha256" {
		return artifact{}, errors.New("未找到适配此 Mac 的安装包")
	}
	return a, nil
}

func checksum(ctx context.Context, link string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	body, err := openDownload(ctx, link)
	if err != nil {
		return "", err
	}
	defer body.Close()
	b, err := io.ReadAll(io.LimitReader(body, 4096))
	if err != nil {
		return "", err
	}
	parts := strings.Fields(string(b))
	if len(parts) > 0 && len(parts[0]) == 64 {
		if _, err := hex.DecodeString(parts[0]); err == nil {
			return strings.ToLower(parts[0]), nil
		}
	}
	return "", errors.New("无法读取官方 SHA-256 校验值")
}

func downloadJetBrains(ctx context.Context, p desktop.Product, folder string, report reporter) (string, error) {
	report("preparing", "正在获取官方稳定版与校验信息", 0, 0)
	a, err := latest(ctx, p.JetCode, runtime.GOARCH)
	if err != nil {
		return "", err
	}
	want, err := checksum(ctx, a.ChecksumLink)
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(folder, 0755); err != nil {
		return "", fmt.Errorf("无法创建下载目录：%w", err)
	}
	body, err := openDownload(ctx, a.Link)
	if err != nil {
		return "", err
	}
	defer body.Close()
	return receive(ctx, body, a.Size, want, folder, path.Base(a.Link), report)
}

// Write to a unique staging file next to the destination, then publish the
// verified bytes without replacing any file the user already has.
func receive(ctx context.Context, body io.Reader, size int64, want, folder, name string, report reporter) (string, error) {
	if name != filepath.Base(name) || !strings.HasSuffix(name, ".dmg") {
		return "", errors.New("安装包文件名无效")
	}
	f, err := os.CreateTemp(folder, ".devkit-*.part")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	h := sha256.New()
	out := io.MultiWriter(f, h)
	buf := make([]byte, 128*1024)
	var n int64
	var last time.Time
	src := io.LimitReader(body, size+1)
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
	report("verifying", "正在校验文件", n, size)
	if n != size || hex.EncodeToString(h.Sum(nil)) != want {
		return "", errors.New("安装包不完整或校验失败，已丢弃未通过校验的文件")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	for i := 0; i < 1000; i++ {
		target := filepath.Join(folder, name)
		if i > 0 {
			target = filepath.Join(folder, fmt.Sprintf("%s (%d).dmg", strings.TrimSuffix(name, ".dmg"), i))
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
