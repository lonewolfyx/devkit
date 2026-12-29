package ports

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ebitengine/purego"
	"github.com/lonewolfyx/devkit/packages/portkit/modules/ports"
	"golang.org/x/sys/unix"
)

type Service struct{}

// lsof -F gives one field per line. TCP is queried separately so the LISTEN
// predicate cannot be accidentally applied to UDP. Exclude outbound UDP peers.
func parseSockets(data []byte) []ports.Listener {
	var socket ports.Listener
	var entries []ports.Listener
	seen := make(map[ports.Listener]bool)
	lines := bufio.NewScanner(bytes.NewReader(data))
	for lines.Scan() {
		line := lines.Text()
		if len(line) < 2 {
			continue
		}
		value := line[1:]
		switch line[0] {
		case 'p':
			pid, _ := strconv.Atoi(value)
			socket = ports.Listener{PID: pid}
		case 'c':
			socket.Process = value
		case 'f':
			socket.Proto, socket.Family = "", ""
		case 't':
			socket.Family = value
		case 'P':
			socket.Proto = value
		case 'n':
			if socket.PID < 1 || socket.Process == "" || (socket.Proto != "TCP" && socket.Proto != "UDP") || strings.Contains(value, "->") {
				continue
			}
			host, port, err := net.SplitHostPort(value)
			if err != nil {
				continue
			}
			number, err := strconv.Atoi(port)
			if err != nil || number < 1 || number > 65535 {
				continue
			}
			socket.Port, socket.Address = number, host
			if !seen[socket] {
				entries = append(entries, socket)
				seen[socket] = true
			}
		}
	}
	return entries
}

func socketList(ctx context.Context, proto string) (ports.Snapshot, error) {
	args := []string{"-nP", "-i" + proto, "-FpcPnt"}
	if proto == "TCP" {
		args = append(args, "-sTCP:LISTEN")
	}
	cmd := exec.CommandContext(ctx, "/usr/sbin/lsof", args...)
	data, err := cmd.Output()
	if ctx.Err() != nil {
		return ports.Snapshot{}, ctx.Err()
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 && len(exit.Stderr) == 0 && len(data) == 0 {
			return ports.Snapshot{}, nil
		}
		return ports.Snapshot{}, fmt.Errorf("无法读取本机 %s 端口：%w", proto, err)
	}
	return ports.Snapshot{
		Listeners: parseSockets(data),
		RawLines:  bytes.Count(data, []byte("\n")),
	}, nil
}

// Query cwd separately because lsof's socket filter excludes directory records.
func workingDirectories(ctx context.Context, pids []string) map[int]string {
	if len(pids) == 0 {
		return nil
	}
	cmd := exec.CommandContext(ctx, "/usr/sbin/lsof", "-nP", "-a", "-p", strings.Join(pids, ","), "-d", "cwd", "-Fpn")
	data, _ := cmd.Output()
	paths := make(map[int]string)
	var pid int
	lines := bufio.NewScanner(bytes.NewReader(data))
	for lines.Scan() {
		line := lines.Text()
		if len(line) < 2 {
			continue
		}
		switch line[0] {
		case 'p':
			pid, _ = strconv.Atoi(line[1:])
		case 'n':
			if filepath.IsAbs(line[1:]) {
				paths[pid] = line[1:]
			}
		}
	}
	return paths
}

// ps -o comm can be just "node" when the shell launches a tool via PATH.
// Ask libproc for the executable vnode path without reading any arguments.
var procPIDPath func(pid int32, buf *byte, size uint32) int32

func init() {
	purego.RegisterLibFunc(&procPIDPath, purego.RTLD_DEFAULT, "proc_pidpath")
}

func executablePath(pid int) string {
	var buf [4096]byte // PROC_PIDPATHINFO_MAXSIZE
	if procPIDPath(int32(pid), &buf[0], uint32(len(buf))) <= 0 {
		return ""
	}
	return unix.ByteSliceToString(buf[:])
}

func processIdentity(pid int) (string, bool) {
	info, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || info == nil || int(info.Proc.P_pid) != pid {
		return "", false
	}
	t := info.Proc.P_starttime
	uid := int(info.Eproc.Ucred.Uid)
	id := fmt.Sprintf("%d:%d:%d:%d", pid, uid, t.Sec, t.Usec)
	return id, uid == os.Getuid() && uid != 0 && pid > 1 && pid != os.Getpid() && t.Sec > 0
}

func protected(path string) bool {
	if !filepath.IsAbs(path) {
		return true
	}
	for _, prefix := range []string{"/System/", "/usr/libexec/", "/usr/sbin/", "/sbin/", "/Library/Apple/", "/Applications/Utilities/", "/usr/bin/", "/bin/"} {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

func (s *Service) Ports(ctx context.Context) (ports.Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	tcp, err := socketList(ctx, "TCP")
	if err != nil {
		return ports.Snapshot{}, err
	}
	udp, err := socketList(ctx, "UDP")
	if err != nil {
		return ports.Snapshot{}, err
	}
	list := append(tcp.Listeners, udp.Listeners...)
	type meta struct {
		id, path string
		owned    bool
	}
	proc := map[int]meta{}
	var pids []string
	for _, socket := range list {
		if _, ok := proc[socket.PID]; !ok {
			id, owned := processIdentity(socket.PID)
			proc[socket.PID] = meta{id, executablePath(socket.PID), owned}
			pids = append(pids, strconv.Itoa(socket.PID))
		}
	}
	directories := workingDirectories(ctx, pids)
	for i := range list {
		item := &list[i]
		item.Directory = directories[item.PID]
		item.Executable = proc[item.PID].path
		item.Identity = proc[item.PID].id
		item.CanStop = proc[item.PID].owned && !protected(item.Executable)
	}
	slices.SortFunc(list, func(a, b ports.Listener) int {
		if a.Port != b.Port {
			return a.Port - b.Port
		}
		if a.PID != b.PID {
			return a.PID - b.PID
		}
		if a.Proto != b.Proto {
			return strings.Compare(a.Proto, b.Proto)
		}
		if a.Family != b.Family {
			return strings.Compare(a.Family, b.Family)
		}
		return strings.Compare(a.Address, b.Address)
	})
	return ports.Snapshot{Listeners: list, RawLines: tcp.RawLines + udp.RawLines}, ctx.Err()
}

// Only the original, still-listening, user-owned process may receive SIGTERM.
// Never send a signal to a process group or escalate to SIGKILL.
func (s *Service) Terminate(ctx context.Context, requested ports.Listener) (string, error) {
	if requested.PID <= 1 || requested.Identity == "" || !requested.CanStop {
		return "", errors.New("系统进程或没有足够权限，无法结束")
	}
	snapshot, err := s.Ports(ctx)
	if err != nil {
		return "", err
	}
	// The working directory can change independently of the listening socket.
	if !slices.ContainsFunc(snapshot.Listeners, func(current ports.Listener) bool {
		current.Directory = requested.Directory
		return current == requested
	}) {
		return "", errors.New("端口或进程信息已改变，请刷新后重试")
	}
	id, owned := processIdentity(requested.PID)
	if !owned || id != requested.Identity || executablePath(requested.PID) != requested.Executable {
		return "", errors.New("进程身份已变化，已取消操作")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := unix.Kill(requested.PID, unix.SIGTERM); err != nil {
		return "", fmt.Errorf("请求退出失败：%w", err)
	}
	for i := 0; i < 12; i++ {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(125 * time.Millisecond):
		}
		if current, _ := processIdentity(requested.PID); current != id {
			break
		}
	}
	snapshot, err = s.Ports(ctx)
	if err != nil {
		return "已发送退出请求，请刷新确认端口状态", nil
	}
	for _, l := range snapshot.Listeners {
		if l.Proto == requested.Proto && l.Port == requested.Port {
			return fmt.Sprintf("已请求退出，端口 %d 仍有进程占用", l.Port), nil
		}
	}
	return fmt.Sprintf("%s 端口 %d 已释放", requested.Proto, requested.Port), nil
}
