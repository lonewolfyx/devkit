package devkit

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/lonewolfyx/devkit/packages/devkit/modules/desktop"
)

// Finder-launched programs do not inherit a developer's interactive shell.
// Inspect common version managers without evaluating arbitrary shell profiles.
func commandDirs(home string) []string {
	var dirs []string
	for _, p := range filepath.SplitList(os.Getenv("PATH")) {
		if filepath.IsAbs(p) && p != "/usr/bin" && p != "/bin" {
			dirs = append(dirs, p)
		}
	}
	if home != "" {
		for _, sub := range []string{".local/bin", "Library/pnpm/bin", "Library/pnpm", ".volta/bin", ".local/share/mise/shims", ".asdf/shims", ".bun/bin", ".npm-global/bin"} {
			dirs = append(dirs, filepath.Join(home, sub))
		}
		versions, _ := filepath.Glob(filepath.Join(home, ".nvm/versions/node/v*/bin"))
		// Version-like directories sorted numerically (v24 > v9).
		slices.SortFunc(versions, func(a, b string) int {
			ver := func(p string) [3]int {
				var v [3]int
				fmt.Sscanf(filepath.Base(filepath.Dir(p)), "v%d.%d.%d", &v[0], &v[1], &v[2])
				return v
			}
			av, bv := ver(a), ver(b)
			return slices.Compare(bv[:], av[:])
		})
		dirs = append(dirs, versions...)
	}
	return append(dirs, "/opt/homebrew/bin", "/usr/local/bin", "/opt/local/bin", "/usr/bin", "/bin", "/usr/sbin", "/sbin")
}

func executable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0
}

func brewPath() string {
	for _, path := range []string{"/opt/homebrew/bin/brew", "/usr/local/bin/brew"} {
		if executable(path) {
			return path
		}
	}
	return ""
}

func lookup(dirs []string, cmd string) string {
	for _, dir := range dirs {
		path := filepath.Join(dir, cmd)
		if path == "/usr/bin/git" && !executable("/Library/Developer/CommandLineTools/usr/bin/git") && !executable("/Applications/Xcode.app/Contents/Developer/usr/bin/git") {
			continue
		}
		if executable(path) {
			return path
		}
	}
	return ""
}

func (s *Service) Environment(ctx context.Context) (desktop.EnvironmentInfo, error) {
	e := desktop.EnvironmentInfo{Commands: map[string]string{}, Brew: brewPath(), Arch: runtime.GOARCH, Downloads: s.dir}
	dirs := commandDirs(s.home)
	for _, p := range catalog {
		if p.Command != "" {
			if path := lookup(dirs, p.Command); path != "" {
				e.Commands[p.Key] = path
			}
		}
	}
	return e, ctx.Err()
}

func (s *Service) Verify(ctx context.Context, key string) (string, error) {
	p, err := product(key)
	if err != nil || p.Command == "" {
		return "", errors.New("请选择一个命令行工具")
	}
	dirs := commandDirs(s.home)
	path := lookup(dirs, p.Command)
	if path == "" {
		return "", fmt.Errorf("未找到 %s，请先安装或重新检测", p.Command)
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--version")
	cmd.Dir = s.home
	cmd.Env = append(os.Environ(), "PATH="+strings.Join(dirs, ":"), "NO_COLOR=1", "COREPACK_ENABLE_NETWORK=0", "COREPACK_ENABLE_DOWNLOAD_PROMPT=0")
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return "", errors.New("验证超时，请在终端检查运行环境")
	}
	v := strings.TrimSpace(string(out))
	if err != nil {
		return "", fmt.Errorf("验证失败：%.220s（%v）", v, err)
	}
	if v == "" {
		return "", errors.New("命令没有返回版本信息")
	}
	return fmt.Sprintf("%.160s", v), nil
}
