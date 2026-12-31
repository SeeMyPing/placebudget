package httpserver

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthzAnswers200(t *testing.T) {
	response := httptest.NewRecorder()
	NewHandler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusOK {
		t.Errorf("got status %d, want 200", response.Code)
	}
}

func TestShutdownLetsTheRequestInProgressFinish(t *testing.T) {
	server := startBlockedServer(t, time.Minute)

	server.stop()
	// New connections being refused proves that the shutdown has begun.
	waitUntilRefused(t, server.addr)
	close(server.release)

	if status := <-server.status; status != http.StatusOK {
		t.Errorf("the request in progress got status %d, want 200", status)
	}
	if err := <-server.stopped; err != nil {
		t.Errorf("Serve returned %v, want nil", err)
	}
}

func TestShutdownGivesUpAfterTheGracePeriod(t *testing.T) {
	server := startBlockedServer(t, 10*time.Millisecond)
	defer close(server.release)

	server.stop()

	if err := <-server.stopped; !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Serve returned %v, want a deadline error", err)
	}
}

func TestServeReportsAListenerFailure(t *testing.T) {
	listener := listen(t)
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	err := Serve(t.Context(), listener, NewHandler(), time.Second, slog.New(slog.DiscardHandler))
	if !errors.Is(err, net.ErrClosed) {
		t.Errorf("Serve returned %v, want %v", err, net.ErrClosed)
	}
}

// blockedServer is a running server with one request in progress, which only
// completes once release is closed.
type blockedServer struct {
	addr    string
	stop    context.CancelFunc
	release chan struct{}
	status  chan int
	stopped chan error
}

func startBlockedServer(t *testing.T, gracePeriod time.Duration) blockedServer {
	t.Helper()
	listener := listen(t)
	ctx, stop := context.WithCancel(t.Context())
	t.Cleanup(stop)
	server := blockedServer{
		addr:    listener.Addr().String(),
		stop:    stop,
		release: make(chan struct{}),
		status:  make(chan int, 1),
		stopped: make(chan error, 1),
	}

	started := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-server.release
		w.WriteHeader(http.StatusOK)
	})
	go func() {
		server.stopped <- Serve(ctx, listener, handler, gracePeriod, slog.New(slog.DiscardHandler))
	}()
	go func() { server.status <- getStatus("http://" + server.addr) }()

	select {
	case <-started:
	case <-time.After(10 * time.Second):
		t.Fatal("the request never reached the server")
	}
	return server
}

// getStatus returns 0 when the request fails.
func getStatus(url string) int {
	response, err := http.Get(url)
	if err != nil {
		return 0
	}
	defer response.Body.Close()
	return response.StatusCode
}

func listen(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return listener
}

func waitUntilRefused(t *testing.T, addr string) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			return
		}
		conn.Close()
	}
	t.Fatal("the server still accepts connections")
}
