package ports

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/lonewolfyx/devkit/packages/portkit/modules/ports"
)

func TestParseSockets(t *testing.T) {
	records := []string{
		"p512", "cServer Process", "f1", "tIPv6", "PTCP", "n[::1]:5173",
		"f2", "tIPv4", "PTCP", "n*:5173",
		"f3", "tIPv4", "PTCP", "n*:5173",
		"p99", "cudp", "f8", "tIPv4", "PUDP", "n127.0.0.1:3210",
		"f9", "tIPv4", "PUDP", "n*:*", "f10", "tIPv4", "PUDP", "n127.0.0.1:4213->127.0.0.1:53",
		"p0", "cnothing", "f1", "tIPv6", "PTCP", "n[::1]:3000",
	}
	got := parseSockets([]byte(strings.Join(records, "\n")))
	if len(got) != 3 || got[0].Process != "Server Process" || got[0].Address != "::1" || got[1].Address != "*" || got[2].Port != 3210 || got[2].Proto != "UDP" {
		t.Fatalf("unexpected socket data: %+v", got)
	}
}

func TestProtected(t *testing.T) {
	for _, p := range []string{"", "unknown", "/usr/libexec/rapportd", "/System/Library/CoreServices/ControlCenter.app/Contents/MacOS/ControlCenter", "/bin/zsh"} {
		if !protected(p) {
			t.Fatalf("unprotected system path %s", p)
		}
	}
	if _, allowed := processIdentity(os.Getpid()); allowed {
		t.Fatal("self must be protected")
	}
	if _, err := (&Service{}).Terminate(t.Context(), ports.Listener{PID: -1, CanStop: true}); err == nil {
		t.Error("negative PID accepted")
	}
}

// This subprocess is the only target used by the integration test. It binds
// loopback on ephemeral ports and automatically expires even if the test dies.
func TestFixtureServer(t *testing.T) {
	if os.Getenv("PORT_FIXTURE_SERVER") != "1" {
		t.Skip("test child only")
	}
	tcp, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcp.Close()
	udp, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer udp.Close()
	fmt.Printf("%d %d\n", tcp.Addr().(*net.TCPAddr).Port, udp.LocalAddr().(*net.UDPAddr).Port)
	time.Sleep(25 * time.Second)
}

func TestStopOwnListener(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root-owned processes are protected")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestFixtureServer$")
	child.Args[0] = "port-fixture" // argv[0] need not be an absolute path.
	child.Env = append(os.Environ(), "PORT_FIXTURE_SERVER=1")
	out, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if child.ProcessState == nil {
			child.Process.Kill()
			child.Wait()
		}
	}()
	var tcp, udp int
	if _, err = fmt.Fscanln(bufio.NewReader(out), &tcp, &udp); err != nil {
		t.Fatal(err)
	}
	svc := &Service{}
	snapshot, err := svc.Ports(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var target ports.Listener
	var foundUDP bool
	for _, row := range snapshot.Listeners {
		if row.PID != child.Process.Pid {
			continue
		}
		if row.Proto == "TCP" && row.Port == tcp {
			target = row
		}
		if row.Proto == "UDP" && row.Port == udp {
			foundUDP = true
		}
	}
	if !foundUDP || !target.CanStop || target.PID != child.Process.Pid {
		t.Fatalf("test listener unavailable %+v udp=%t", target, foundUDP)
	}
	cwd, err := os.Getwd()
	if err != nil || target.Directory != cwd || snapshot.RawLines < len(snapshot.Listeners) {
		t.Fatalf("unexpected directory or scan statistics: %q, %d lines", target.Directory, snapshot.RawLines)
	}
	stale := target
	stale.Identity += ":different"
	if _, err = svc.Terminate(ctx, stale); err == nil {
		t.Fatal("stale identity was accepted")
	}
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", tcp), time.Second)
	if err != nil {
		t.Fatal("listener died before confirmation:", err)
	}
	conn.Close()
	message, err := svc.Terminate(ctx, target)
	if err != nil {
		t.Fatal(err)
	}
	child.Wait()
	if !strings.Contains(message, "已释放") {
		t.Errorf("expected release, got %s", message)
	}
	test, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", tcp))
	if err != nil {
		t.Fatal("cannot bind released test port:", err)
	}
	test.Close()
	t.Logf("verified TCP %d and UDP %d, rejected stale identity, stopped test process, rebound TCP", tcp, udp)
}
