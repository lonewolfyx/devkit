package devkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/lonewolfyx/devkit/packages/devkit/modules/desktop"
)

// Service owns the job state. Only catalog keys cross the installation boundary,
// never shell commands, filenames or download URLs from the UI.
type Service struct {
	home, dir, history string
	mu                 sync.Mutex
	records            map[string]desktop.Job
	active             map[string]context.CancelFunc
	brewSlot           chan struct{}
	downloads          chan struct{}
	wg                 sync.WaitGroup
	closed             bool
}

var _ desktop.Backend = (*Service)(nil)

func New(home, downloads, support string) *Service {
	s := &Service{home: home, dir: filepath.Join(downloads, "DevKit"), history: filepath.Join(support, "tasks.json"),
		records: map[string]desktop.Job{}, active: map[string]context.CancelFunc{}, brewSlot: make(chan struct{}, 1), downloads: make(chan struct{}, 2)}
	var jobs []desktop.Job
	if b, err := os.ReadFile(s.history); err == nil && json.Unmarshal(b, &jobs) == nil {
		for _, j := range jobs {
			if _, err := product(j.Key); err != nil {
				continue
			}
			if j.State != "success" && j.State != "failed" && j.State != "cancelled" {
				j.State = "failed"
				j.Message = "上次任务中断，请重新尝试"
			}
			if j.File != "" && (filepath.Dir(j.File) != s.dir || filepath.Ext(j.File) != ".dmg") {
				j.File = ""
			}
			s.records[j.Key] = j
		}
	}
	return s
}

func (s *Service) Jobs() []desktop.Job {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]desktop.Job, 0, len(s.records))
	for _, j := range s.records {
		list = append(list, j)
	}
	slices.SortFunc(list, func(a, b desktop.Job) int {
		if a.Started > b.Started {
			return -1
		}
		if a.Started < b.Started {
			return 1
		}
		return strings.Compare(a.Key, b.Key)
	})
	return list
}

func (s *Service) HasActive() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.active) > 0
}

func (s *Service) saveLocked() error {
	jobs := make([]desktop.Job, 0, len(s.records))
	for _, j := range s.records {
		jobs = append(jobs, j)
	}
	b, err := json.Marshal(jobs)
	if err != nil {
		return err
	}
	tmp := s.history + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, s.history)
}

func (s *Service) Start(key string) error {
	p, err := product(key)
	if err != nil {
		return err
	}
	if p.JetCode == "" {
		if err := checkBrewInstall(p, brewPath()); err != nil {
			return err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errors.New("DevKit 正在退出")
	}
	if _, ok := s.active[key]; ok {
		return errors.New("此任务正在执行中")
	}
	ctx, cancel := context.WithCancel(context.Background())
	j := desktop.Job{Key: key, State: "queued", Message: "等待开始", Started: time.Now().UnixMilli()}
	s.records[key] = j
	s.active[key] = cancel
	if err := s.saveLocked(); err != nil {
		log.Print(err)
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer cancel()
		defer func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			delete(s.active, key)
			s.records[key] = j
			if err := s.saveLocked(); err != nil {
				log.Print(err)
			}
		}()
		report := func(state, message string, done, total int64) {
			s.mu.Lock()
			defer s.mu.Unlock()
			j.State, j.Message, j.Done, j.Total = state, message, done, total
			s.records[key] = j
		}
		slot := s.downloads
		if p.JetCode == "" {
			slot = s.brewSlot
		}
		select {
		case <-ctx.Done():
			j.State, j.Message = "cancelled", "已取消"
			return
		case slot <- struct{}{}:
			defer func() { <-slot }()
		}
		var taskErr error
		if p.JetCode != "" {
			j.File, taskErr = downloadJetBrains(ctx, p, s.dir, report)
		} else {
			taskErr = install(ctx, brewPath(), p, report)
		}
		switch {
		case taskErr == nil:
			j.State, j.Message = "success", "安装完成"
			if p.JetCode != "" {
				j.Message = "下载完成 · SHA-256 校验通过"
			}
		case ctx.Err() != nil:
			j.State, j.Message = "cancelled", "已取消"
		default:
			j.State, j.Message = "failed", fmt.Sprintf("%.380s", taskErr.Error())
		}
	}()
	return nil
}

func (s *Service) Cancel(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cancel, ok := s.active[key]; ok {
		if s.records[key].State == "installing" {
			return errors.New("正在安装，为避免损坏安装内容，请等待完成")
		}
		cancel()
		return nil
	}
	return errors.New("该任务已经结束")
}

func (s *Service) ClearFinished() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k := range s.records {
		if _, ok := s.active[k]; !ok {
			delete(s.records, k)
		}
	}
	return s.saveLocked()
}

func (s *Service) Shutdown() {
	s.mu.Lock()
	s.closed = true
	for _, cancel := range s.active {
		cancel()
	}
	s.mu.Unlock()
	s.wg.Wait()
}

type reporter func(state, message string, done, total int64)

// Keep only enough output for an actionable error. No terminal and no password
// prompt. brew handles the package definitions, dependencies and checksums.
type tailLog []byte

func (w *tailLog) Write(p []byte) (int, error) {
	*w = append(*w, p...)
	if len(*w) > 4096 {
		*w = (*w)[len(*w)-4096:]
	}
	return len(p), nil
}

func brewArgs(p desktop.Product) []string {
	args := []string{"install"}
	if p.Cask {
		args = append(args, "--cask")
	}
	return append(args, p.BrewPackage)
}

// A .pkg cask needs a password prompt, which a background job cannot provide.
func checkBrewInstall(p desktop.Product, cmdPath string) error {
	switch {
	case p.BrewPackage == "":
		return errors.New("请通过软件详情中的官网获取此应用")
	case p.RequiresAdmin:
		return errors.New("此安装包需要管理员授权，请在终端或通过官网安装")
	case cmdPath == "":
		return errors.New("未找到 Homebrew，可通过软件详情中的官网安装")
	}
	return nil
}

func install(ctx context.Context, cmdPath string, p desktop.Product, report reporter) error {
	if err := checkBrewInstall(p, cmdPath); err != nil {
		return err
	}
	report("installing", "Homebrew 正在安装 "+p.Name, 0, 0)
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, cmdPath, brewArgs(p)...)
	cmd.Dir = "/"
	cmd.WaitDelay = 2 * time.Second
	cmd.Env = append(os.Environ(), "HOMEBREW_NO_AUTO_UPDATE=1", "HOMEBREW_NO_ANALYTICS=1", "HOMEBREW_NO_INSTALL_CLEANUP=1", "HOMEBREW_NO_ENV_HINTS=1", "NONINTERACTIVE=1", "PATH=/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin")
	var tail tailLog
	cmd.Stdout, cmd.Stderr = io.Writer(&tail), io.Writer(&tail)
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		message := strings.TrimSpace(strings.ToValidUTF8(string(tail), ""))
		if i := strings.LastIndex(message, "Error:"); i >= 0 {
			message = message[i:]
		}
		return fmt.Errorf("安装失败（%v）%s", err, message)
	}
	return nil
}
