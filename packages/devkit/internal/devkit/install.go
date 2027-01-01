package devkit

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/lonewolfyx/devkit/packages/devkit/modules/desktop"
)

// Only the catalog can select these operations. The file in a persisted job
// is for Finder, never an input to a new installation.
func (s *Service) run(ctx context.Context, p desktop.Product, src downloadSource, brew string, report reporter) (string, string, error) {
	switch {
	case p.BrewPackage != "":
		report("installing", "Homebrew 正在安装 AgentBar", 0, 0)
		return "", "安装完成", installAgentBar(ctx, brew, p)
	case p.Installer == "xcode":
		report("installing", "正在请求 Apple 命令行工具", 0, 0)
		err := runCommand(ctx, "/usr/bin/xcode-select", "--install")
		return "", "已请求安装，请在系统对话框中完成安装", err
	case p.Command != "" && src.format != "pkg":
		return "", "安装完成", installCommand(ctx, src, report)
	}

	file, err := src.download(ctx, s.dir, report)
	if err != nil {
		return "", "", err
	}
	if src.format == "pkg" {
		report("installing", "正在检查签名并打开 macOS 安装器", 0, 0)
		if err := runCommand(ctx, "/usr/sbin/pkgutil", "--check-signature", file); err != nil {
			return file, "", fmt.Errorf("安装包签名检查失败：%w", err)
		}
		err = runCommand(ctx, "/usr/bin/open", "-b", "com.apple.installer", file)
		return file, "已打开 macOS 安装器，请按提示完成安装", err
	}
	report("installing", "正在检查并安装到“应用程序”", 0, 0)
	err = installApplication(ctx, p, file, s.applications)
	return file, "已安装到“应用程序”", err
}

func installAgentBar(ctx context.Context, brew string, p desktop.Product) error {
	if p.Key != "agentbar" || p.BrewPackage == "" || brew == "" {
		return errors.New("无法通过 Homebrew 安装此软件")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, brew, "install", "--cask", p.BrewPackage)
	cmd.Dir = "/"
	cmd.Env = append(os.Environ(), "HOMEBREW_NO_AUTO_UPDATE=1", "HOMEBREW_NO_ANALYTICS=1", "HOMEBREW_NO_INSTALL_CLEANUP=1", "HOMEBREW_NO_ENV_HINTS=1", "NONINTERACTIVE=1", "PATH=/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin")
	return run(ctx, cmd)
}

// Use the vendors' native setup commands from a private directory, after
// verifying the archive or binary against the upstream SHA-256 digest.
func installCommand(ctx context.Context, src downloadSource, report reporter) error {
	work, err := os.MkdirTemp("", "devkit-cli-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	file, err := src.download(ctx, work, report)
	if err != nil {
		return err
	}
	report("installing", "正在执行官方安装程序", 0, 0)
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	var cmd *exec.Cmd
	switch src.key {
	case "pnpm":
		if err := runCommand(ctx, "/usr/bin/tar", "-xzf", file, "-C", work); err != nil {
			return err
		}
		bin := filepath.Join(work, "pnpm")
		info, err := os.Lstat(bin)
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
			return errors.New("安装包中没有可执行的 pnpm 程序")
		}
		cmd = exec.CommandContext(ctx, bin, "pm", "setup")
	case "claude":
		if err := os.Chmod(file, 0700); err != nil {
			return err
		}
		cmd = exec.CommandContext(ctx, file, "install", "stable")
	default:
		return errors.New("未知命令行工具")
	}
	cmd.Dir = work
	if os.Getenv("SHELL") == "" {
		cmd.Env = append(os.Environ(), "SHELL=/bin/zsh")
	}
	return run(ctx, cmd)
}

func runCommand(ctx context.Context, bin string, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	return run(ctx, exec.CommandContext(ctx, bin, args...))
}

// Bound output even when an installer writes a long log.
type tailLog []byte

func (w *tailLog) Write(p []byte) (int, error) {
	*w = append(*w, p...)
	if len(*w) > 4096 {
		*w = (*w)[len(*w)-4096:]
	}
	return len(p), nil
}

func run(ctx context.Context, cmd *exec.Cmd) error {
	var tail tailLog
	cmd.Stdout, cmd.Stderr = &tail, &tail
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		message := strings.TrimSpace(strings.ToValidUTF8(string(tail), ""))
		if i := strings.LastIndex(message, "Error:"); i >= 0 {
			message = message[i:]
		}
		return fmt.Errorf("%s 执行失败（%v）%s", filepath.Base(cmd.Path), err, message)
	}
	return nil
}
