package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

// runMainVariable makes the test binary behave as the real program, so that the
// tests exercise actual signals and exit codes.
const runMainVariable = "PLACEBUDGET_TEST_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(runMainVariable) != "" {
		main()
		return
	}
	os.Exit(m.Run())
}

func TestHTTPRolesAnswerHealthzThenStopCleanlyOnSIGTERM(t *testing.T) {
	for name, env := range map[string][]string{
		"default": nil,
		"all":     {"APP_ROLE=all"},
		"web":     {"APP_ROLE=web"},
	} {
		t.Run(name, func(t *testing.T) {
			process := start(t, env...)
			addr := process.waitForLog(t, "listening")["addr"].(string)

			response, err := http.Get("http://" + addr + "/healthz")
			if err != nil {
				t.Fatal(err)
			}
			response.Body.Close()
			if response.StatusCode != http.StatusOK {
				t.Errorf("got status %d, want 200", response.StatusCode)
			}

			process.terminate(t)
		})
	}
}

func TestWorkerRunsWithoutHTTPUntilSIGTERM(t *testing.T) {
	process := start(t, "APP_ROLE=worker")
	process.waitForLog(t, "starting")

	if logs := process.terminate(t); strings.Contains(logs, "listening") {
		t.Errorf("the worker opened an HTTP port:\n%s", logs)
	}
}

func TestMigrateExitsByItself(t *testing.T) {
	if output, err := command(t, "APP_ROLE=migrate").CombinedOutput(); err != nil {
		t.Errorf("got %v, want a success:\n%s", err, output)
	}
}

func TestAnInvalidConfigurationStopsTheStartupWithEveryError(t *testing.T) {
	output, err := command(t, "APP_ROLE=server", "HTTP_ADDR=8080").CombinedOutput()
	if err == nil {
		t.Fatal("the process started with an invalid configuration")
	}
	for _, want := range []string{`unknown role "server"`, "all, web, worker, migrate", "HTTP_ADDR"} {
		if !strings.Contains(string(output), want) {
			t.Errorf("the output does not mention %q:\n%s", want, output)
		}
	}
}

func TestAnUnavailableAddressStopsTheStartup(t *testing.T) {
	process := start(t, "APP_ROLE=web")
	addr := process.waitForLog(t, "listening")["addr"].(string)

	output, err := command(t, "APP_ROLE=web", "HTTP_ADDR="+addr).CombinedOutput()
	if err == nil {
		t.Fatal("two processes share the same address")
	}
	if !strings.Contains(string(output), "HTTP_ADDR") {
		t.Errorf("the output does not name HTTP_ADDR:\n%s", output)
	}
}

// command prepares the program with a controlled environment, on a free port
// unless env says otherwise.
func command(t *testing.T, env ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), os.Args[0])
	cmd.Env = append([]string{runMainVariable + "=1", "HTTP_ADDR=127.0.0.1:0"}, env...)
	return cmd
}

type runningProcess struct {
	cmd  *exec.Cmd
	logs *bufio.Reader
}

func start(t *testing.T, env ...string) runningProcess {
	t.Helper()
	cmd := command(t, env...)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// Also unblocks the reads below if the process hangs.
	watchdog := time.AfterFunc(30*time.Second, func() { _ = cmd.Process.Kill() })
	t.Cleanup(func() {
		watchdog.Stop()
		// Both fail when the test has already stopped the process.
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	return runningProcess{cmd: cmd, logs: bufio.NewReader(stderr)}
}

// waitForLog returns the attributes of the first log line with this message.
func (p runningProcess) waitForLog(t *testing.T, message string) map[string]any {
	t.Helper()
	var seen bytes.Buffer
	for {
		line, err := p.logs.ReadBytes('\n')
		seen.Write(line)
		if err != nil {
			t.Fatalf("the process ended before logging %q:\n%s", message, seen.String())
		}
		var entry map[string]any
		if json.Unmarshal(line, &entry) == nil && entry["msg"] == message {
			return entry
		}
	}
}

// terminate sends SIGTERM, requires a successful exit and returns the logs left.
func (p runningProcess) terminate(t *testing.T) string {
	t.Helper()
	if err := p.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	logs, err := io.ReadAll(p.logs)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.cmd.Wait(); err != nil {
		t.Errorf("got %v after SIGTERM, want a clean exit:\n%s", err, logs)
	}
	return string(logs)
}
