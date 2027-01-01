package devkit

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/lonewolfyx/devkit/packages/devkit/modules/desktop"
	"golang.org/x/sys/unix"
)

// Downloads use Go's HTTP client, so mark the file and the copied app as
// internet downloads for the same Gatekeeper checks as a browser download.
func quarantine(file string) error {
	value := fmt.Sprintf("0083;%x;DevKit;", time.Now().Unix())
	if err := unix.Setxattr(file, "com.apple.quarantine", []byte(value), 0); err != nil {
		return fmt.Errorf("无法标记下载来源：%w", err)
	}
	return nil
}

func installApplication(ctx context.Context, p desktop.Product, file, applications string) error {
	if p.Installer == "dmg" {
		return installDMG(ctx, p, file, applications)
	}
	if p.Installer != "zip" && p.Installer != "zip-dmg" {
		return errors.New("不支持的安装包类型")
	}
	work, err := os.MkdirTemp("", "devkit-zip-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	if err := extractZIP(ctx, file, work); err != nil {
		return err
	}
	if p.Installer == "zip-dmg" {
		// Apifox wraps its disk image in a ZIP archive.
		files, err := os.ReadDir(work)
		if err != nil {
			return err
		}
		var image string
		for _, entry := range files {
			if entry.Type().IsRegular() && strings.HasSuffix(entry.Name(), ".dmg") {
				if image != "" {
					return errors.New("压缩包中有多个磁盘映像")
				}
				image = filepath.Join(work, entry.Name())
			}
		}
		if image == "" {
			return errors.New("压缩包中未找到磁盘映像")
		}
		return installDMG(ctx, p, image, applications)
	}
	return copyApplication(ctx, p, work, applications)
}

func extractZIP(ctx context.Context, file, dir string) error {
	archive, err := zip.OpenReader(file)
	if err != nil {
		return fmt.Errorf("无法读取 ZIP：%w", err)
	}
	defer archive.Close()
	remaining := uint64(maxPackageSize)
	links := make(map[string]bool)
	for _, entry := range archive.File {
		if !filepath.IsLocal(entry.Name) || strings.Contains("/"+entry.Name+"/", "/../") || entry.UncompressedSize64 > remaining {
			return errors.New("压缩包包含无效路径或超出大小限制")
		}
		remaining -= entry.UncompressedSize64
		if entry.Mode()&os.ModeSymlink != 0 {
			if err := checkZIPLink(entry); err != nil {
				return err
			}
			links[strings.ToLower(filepath.Clean(entry.Name))] = true
		}
	}
	// App frameworks use relative symlinks, but no member should write
	// through another member's link while ditto is extracting the archive.
	for _, entry := range archive.File {
		for parent := filepath.Dir(strings.ToLower(entry.Name)); parent != "."; parent = filepath.Dir(parent) {
			if links[parent] {
				return errors.New("压缩包包含通过符号链接写入的路径")
			}
		}
	}
	return runCommand(ctx, "/usr/bin/ditto", "-x", "-k", file, dir)
}

func checkZIPLink(entry *zip.File) error {
	r, err := entry.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, 4097))
	target := string(data)
	if err != nil || len(data) > 4096 || target == "" || strings.ContainsRune(target, 0) ||
		filepath.IsAbs(target) || !filepath.IsLocal(filepath.Join(filepath.Dir(entry.Name), target)) {
		return errors.New("压缩包中的符号链接指向无效位置")
	}
	return nil
}

func installDMG(ctx context.Context, p desktop.Product, file, applications string) (err error) {
	var mount string
	if hasLicenseAgreement(ctx, file) {
		// DiskImageMounter displays the vendor's agreement and mounts the
		// image only if the user accepts it in the system dialog.
		if err := runCommand(ctx, "/usr/bin/open", "-nW", "-b", "com.apple.DiskImageMounter", file); err != nil {
			return err
		}
		mount, err = mountedVolume(ctx, file)
		if err != nil {
			return err
		}
	} else {
		mount, err = os.MkdirTemp("", "devkit-mount-")
		if err != nil {
			return err
		}
		// Never recursively delete a mount point, even on a failed detach.
		defer os.Remove(mount)
		if err := runCommand(ctx, "/usr/bin/hdiutil", "attach", "-readonly", "-nobrowse", "-noautoopen", "-mountpoint", mount, file); err != nil {
			return fmt.Errorf("挂载磁盘映像失败：%w", err)
		}
	}
	defer func() {
		// Shutdown can cancel the job while ditto is copying. Detach anyway.
		cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if detachErr := runCommand(cleanup, "/usr/bin/hdiutil", "detach", mount); detachErr != nil {
			err = errors.Join(err, fmt.Errorf("请在访达中推出磁盘映像：%w", detachErr))
		}
	}()
	return copyApplication(ctx, p, mount, applications)
}

func imageProperty(ctx context.Context, key, format string, args ...string) ([]byte, error) {
	data, err := exec.CommandContext(ctx, "/usr/bin/hdiutil", args...).Output()
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "/usr/bin/plutil", "-extract", key, format, "-o", "-", "-")
	cmd.Stdin = bytes.NewReader(data)
	return cmd.Output()
}

func hasLicenseAgreement(ctx context.Context, file string) bool {
	b, err := imageProperty(ctx, "Properties.Software License Agreement", "raw", "imageinfo", "-plist", file)
	return err == nil && strings.TrimSpace(string(b)) == "true"
}

func mountedVolume(ctx context.Context, file string) (string, error) {
	data, err := imageProperty(ctx, "images", "json", "info", "-plist")
	if err != nil {
		return "", fmt.Errorf("无法获取磁盘映像信息：%w", err)
	}
	var images []struct {
		Path    string `json:"image-path"`
		Volumes []struct {
			Mount string `json:"mount-point"`
		} `json:"system-entities"`
	}
	if err := json.Unmarshal(data, &images); err != nil {
		return "", err
	}
	want, err := os.Stat(file)
	if err != nil {
		return "", err
	}
	for _, image := range images {
		info, err := os.Stat(image.Path)
		if err != nil || !os.SameFile(want, info) {
			continue
		}
		for _, volume := range image.Volumes {
			if filepath.IsAbs(volume.Mount) {
				return volume.Mount, nil
			}
		}
	}
	return "", errors.New("磁盘映像未挂载，请在系统窗口中确认许可协议后重试")
}

// Stage on the destination volume. Unlike copying into /Applications/Foo.app
// directly, publishing with RENAME_EXCL can neither merge nor replace an app.
func copyApplication(ctx context.Context, p desktop.Product, dir, applications string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var name string
	for _, entry := range entries {
		if entry.IsDir() && slices.ContainsFunc(p.AppNames, func(n string) bool { return strings.EqualFold(entry.Name(), n) }) {
			name = entry.Name()
			break
		}
	}
	if name == "" {
		return fmt.Errorf("安装包中没有找到 %s 的应用程序", p.Name)
	}
	dest := filepath.Join(applications, name)
	exists := fmt.Errorf("%s 已存在，请在“应用程序”中检查", name)
	if _, err := os.Lstat(dest); err == nil {
		return exists
	} else if !os.IsNotExist(err) {
		return err
	}
	stage, err := os.MkdirTemp(applications, ".devkit-")
	if err != nil {
		return fmt.Errorf("无法写入“应用程序”，请检查目录权限：%w", err)
	}
	defer os.RemoveAll(stage)
	target := filepath.Join(stage, name)
	var options []string
	if p.Key == "chrome" {
		// Google's HFS image carries FinderInfo on the signed framework.
		// Leave that metadata behind, keeping quarantine and strict verification.
		options = []string{"--norsrc", "--qtn"}
	}
	if err := runCommand(ctx, "/usr/bin/ditto", append(options, filepath.Join(dir, name), target)...); err != nil {
		return err
	}
	info := filepath.Join(target, "Contents", "Info.plist")
	id, err := exec.CommandContext(ctx, "/usr/bin/plutil", "-extract", "CFBundleIdentifier", "raw", info).Output()
	if err != nil || !slices.ContainsFunc(p.BundleIDs, func(want string) bool {
		return strings.EqualFold(strings.TrimSpace(string(id)), want)
	}) {
		return fmt.Errorf("%s 的应用标识与软件清单不符", name)
	}
	if err := runCommand(ctx, "/usr/bin/codesign", "--verify", "--strict", target); err != nil {
		return fmt.Errorf("应用签名检查失败：%w", err)
	}
	if err := quarantine(target); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := unix.RenamexNp(target, dest, unix.RENAME_EXCL); err != nil {
		if errors.Is(err, unix.EEXIST) {
			return exists
		}
		return fmt.Errorf("将应用移入“应用程序”失败：%w", err)
	}
	return nil
}
