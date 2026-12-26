// Package pgembed runs a real Postgres 16 for tests and local development,
// without Docker. The server never outlives the process that started it.
package pgembed

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
)

const version = embeddedpostgres.V16

type Options struct {
	// Dir holds the cluster. It is reused if it already contains one.
	Dir string
	// Ephemeral deletes Dir on stop and trades durability for speed.
	Ephemeral bool
	// Params are extra Postgres settings.
	Params map[string]string
}

type Server struct {
	pg       *embeddedpostgres.EmbeddedPostgres
	port     uint32
	watchdog io.Closer
	done     <-chan error
	stop     sync.Once
	stopErr  error
	lock     io.Closer
}

// ErrInUse means another process is running the cluster in Options.Dir.
var ErrInUse = errors.New("another process is using this database directory")

// Start launches Postgres on a free port.
func Start(opts Options) (*Server, error) {
	dir, err := filepath.Abs(opts.Dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	// Held until Stop. Without it, a second process that fails to start would
	// make its watchdog shut down the first one's server.
	dirLock, err := flock(filepath.Join(dir, "lock"), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return nil, fmt.Errorf("%w: %s", ErrInUse, dir)
	} else if err != nil {
		return nil, err
	}
	binaries, unlock, err := lockBinaries()
	if err != nil {
		_ = dirLock.Close()
		return nil, fmt.Errorf("postgres binaries: %w", err)
	}
	defer unlock()

	data := filepath.Join(dir, "data")
	params := map[string]string{
		"listen_addresses":        "127.0.0.1",
		"unix_socket_directories": "", // the default is a shared /tmp
		"max_connections":         "200",
	}
	if opts.Ephemeral {
		params["fsync"] = "off"
		params["synchronous_commit"] = "off"
		params["full_page_writes"] = "off"
	}
	for k, v := range opts.Params {
		params[k] = v
	}

	s := &Server{lock: dirLock}
	if err := s.startWatchdog(binaries, data, dir, opts.Ephemeral); err != nil {
		_ = dirLock.Close()
		return nil, fmt.Errorf("start watchdog: %w", err)
	}
	// The free port can be taken before Postgres binds it, and a server that was
	// killed a moment ago may still be shutting down.
	for attempt := range 5 {
		time.Sleep(time.Duration(attempt) * 300 * time.Millisecond)
		if s.port, err = freePort(); err != nil {
			break
		}
		var log bytes.Buffer
		s.pg = embeddedpostgres.NewDatabase(embeddedpostgres.DefaultConfig().
			Version(version).Port(s.port).
			BinariesPath(binaries).RuntimePath(filepath.Join(dir, "run")).DataPath(data).
			Encoding("UTF8").Locale("C.UTF-8").
			StartParameters(params).Logger(&log))
		if err = s.pg.Start(); err == nil {
			// Written last, so an interrupted extraction is never reused.
			return s, os.WriteFile(filepath.Join(binaries, marker), nil, 0o644)
		}
		err = fmt.Errorf("start postgres: %w\n%s", err, log.String())
	}
	_ = s.release()
	return nil, err
}

// URL returns the connection string for a database on this server.
func (s *Server) URL(database string) string {
	return fmt.Sprintf("postgres://postgres:postgres@127.0.0.1:%d/%s?sslmode=disable", s.port, database)
}

// Stop shuts Postgres down and waits for it. It is safe to call twice.
func (s *Server) Stop() error {
	s.stop.Do(func() { s.stopErr = errors.Join(s.pg.Stop(), s.release()) })
	return s.stopErr
}

// startWatchdog starts a shell that blocks reading a pipe held open only by
// this process. When the process ends for any reason, including SIGKILL and a
// test timeout, the pipe closes and the shell stops Postgres.
func (s *Server) startWatchdog(binaries, data, dir string, remove bool) error {
	const script = `cat >/dev/null
"$1" stop -D "$2" -m fast -w >/dev/null 2>&1
if [ "$4" = remove ]; then rm -rf "$3"; fi`
	mode := "keep"
	if remove {
		mode = "remove"
	}
	cmd := exec.Command("/bin/sh", "-c", script, "pg-watchdog", filepath.Join(binaries, "bin", "pg_ctl"), data, dir, mode)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // Ctrl-C must not reach it first
	pipe, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	s.watchdog, s.done = pipe, done
	return nil
}

func (s *Server) release() error {
	return errors.Join(s.watchdog.Close(), <-s.done, s.lock.Close())
}

const marker = ".complete"

// lockBinaries returns the directory shared by every process on this machine.
// While it is empty the caller holds an exclusive lock, so that parallel test
// binaries do not extract the archive over each other.
func lockBinaries() (dir string, unlock func(), err error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", nil, err
	}
	root := filepath.Join(cache, "geekhack-postgres")
	dir = filepath.Join(root, string(version))
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", nil, err
	}
	extracted := func() bool {
		_, err := os.Stat(filepath.Join(dir, marker))
		return err == nil
	}
	if extracted() {
		return dir, func() {}, nil
	}
	file, err := flock(dir+".lock", syscall.LOCK_EX)
	if err != nil {
		return "", nil, err
	}
	unlock = func() { _ = file.Close() }
	if !extracted() {
		if err := os.RemoveAll(dir); err != nil {
			unlock()
			return "", nil, err
		}
	}
	return dir, unlock, nil
}

// flock locks a file. Closing it, or exiting, releases the lock.
func flock(path string, how int) (io.Closer, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), how); err != nil {
		_ = file.Close()
		return nil, err
	}
	return file, nil
}

func freePort() (uint32, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return uint32(l.Addr().(*net.TCPAddr).Port), nil
}
