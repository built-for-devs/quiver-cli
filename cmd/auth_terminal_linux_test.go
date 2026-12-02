package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/built-for-devs/quiver-cli/internal/config"
	"golang.org/x/sys/unix"
)

func TestAuthLoginTerminal(t *testing.T) {
	if os.Getenv("QUIVER_TEST_AUTH_TERMINAL") == "1" {
		os.Args = []string{"quiver", "auth", "login", "--token", "-", "--no-verify", "--json"}
		os.Exit(Execute())
	}
	for _, tc := range []struct {
		name   string
		action func(*os.File, *os.Process) error
		code   int
	}{
		{"interrupt", func(tty *os.File, _ *os.Process) error { _, err := tty.Write([]byte{3}); return err }, 130},
		{"terminate", func(_ *os.File, proc *os.Process) error { return proc.Signal(syscall.SIGTERM) }, 143},
		{"invalid token", func(tty *os.File, _ *os.Process) error { _, err := tty.WriteString("invalid-fixture\n"); return err }, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
			if err != nil {
				t.Skipf("PTY unavailable: %v", err)
			}
			defer master.Close()
			if err := unix.IoctlSetPointerInt(int(master.Fd()), unix.TIOCSPTLCK, 0); err != nil {
				t.Fatal(err)
			}
			num, err := unix.IoctlGetInt(int(master.Fd()), unix.TIOCGPTN)
			if err != nil {
				t.Fatal(err)
			}
			slave, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", num), os.O_RDWR|unix.O_NOCTTY, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer slave.Close()
			attrs := func() unix.Termios {
				t.Helper()
				state, err := unix.IoctlGetTermios(int(slave.Fd()), unix.TCGETS)
				if err != nil {
					t.Fatal(err)
				}
				return *state
			}
			initial := attrs()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestAuthLoginTerminal$")
			child.Env = append(os.Environ(), "QUIVER_TEST_AUTH_TERMINAL=1", config.EnvConfig+"="+filepath.Join(t.TempDir(), "config"))
			child.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
			var stderr bytes.Buffer
			child.Stdin, child.Stderr = slave, &stderr
			if err := child.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() { _ = child.Process.Kill(); _ = child.Wait() }()
			for attrs().Lflag&unix.ECHO != 0 {
				if ctx.Err() != nil {
					t.Fatal("login never disabled terminal echo")
				}
				time.Sleep(10 * time.Millisecond)
			}
			if err := tc.action(master, child.Process); err != nil {
				t.Fatal(err)
			}
			var status *exec.ExitError
			if err := child.Wait(); !errors.As(err, &status) || status.ExitCode() != tc.code {
				t.Fatalf("login exit = %v, want code %d", err, tc.code)
			}
			if attrs() != initial {
				t.Error("login left the terminal settings changed")
			}
			if tc.code == 2 && !json.Valid(stderr.Bytes()) {
				t.Error("login stderr is not JSON")
			}
		})
	}
}
