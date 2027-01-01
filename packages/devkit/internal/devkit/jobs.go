package devkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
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
	applications       string
	downloads          chan struct{}
	wg                 sync.WaitGroup
	closed             bool
}

var _ desktop.Backend = (*Service)(nil)

func New(home, downloads, support string) *Service {
	s := &Service{home: home, dir: filepath.Join(downloads, "DevKit"), history: filepath.Join(support, "tasks.json"),
		records: map[string]desktop.Job{}, active: map[string]context.CancelFunc{}, applications: "/Applications", downloads: make(chan struct{}, 2)}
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
			if j.File != "" && (filepath.Dir(j.File) != s.dir || !slices.Contains([]string{".dmg", ".zip", ".pkg"}, filepath.Ext(j.File))) {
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

func (s *Service) Start(key string) error { return s.start(key, false) }

// Download lets users save a newer archive without replacing an installed app.
func (s *Service) Download(key string) error { return s.start(key, true) }

func (s *Service) start(key string, downloadOnly bool) error {
	p, err := product(key)
	if err != nil {
		return err
	}
	source, direct := sourceFor(key, runtime.GOARCH)
	if downloadOnly && (!direct || !slices.Contains([]string{"dmg", "zip", "zip-dmg"}, source.format)) {
		return errors.New("此软件不支持单独下载安装包")
	}
	var brew string
	if p.BrewPackage != "" {
		brew = brewPath()
		if brew == "" {
			return errors.New("未找到 Homebrew，请通过官网获取 AgentBar")
		}
	} else if !direct && p.Installer != "xcode" {
		return errors.New("请通过软件详情中的官网获取此工具")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errors.New("DevKit 正在退出")
	}
	if _, ok := s.active[key]; ok {
		return errors.New("此任务正在执行中")
	}
	if (key == "mamp" || key == "mamp-free") && (s.active["mamp"] != nil || s.active["mamp-free"] != nil) {
		return errors.New("MAMP 和 MAMP PRO 共用的安装包正在下载或安装")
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
			j.State, j.Message = state, message
			if state != "installing" {
				j.Done, j.Total = done, total
			}
			s.records[key] = j
		}
		select {
		case <-ctx.Done():
			j.State, j.Message = "cancelled", "已取消"
			return
		case s.downloads <- struct{}{}:
			defer func() { <-s.downloads }()
		}
		var taskErr error
		if downloadOnly {
			j.File, taskErr = source.download(ctx, s.dir, report)
			j.Message = "安装包已下载，现有应用未更改"
		} else {
			j.File, j.Message, taskErr = s.run(ctx, p, source, brew, report)
		}
		switch {
		case taskErr == nil:
			j.State = "success"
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
