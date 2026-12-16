// Package healthipc exposes a small authenticated, local-only Core health endpoint.
package healthipc

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"
)

const protocolVersion = 1
const maxRequestBytes = 4096

type Request struct {
	Version int    `json:"version"`
	Action  string `json:"action"`
}

type Response struct {
	Version     int    `json:"version"`
	OK          bool   `json:"ok"`
	State       string `json:"state"`
	NetworkUsed bool   `json:"network_used"`
	Error       string `json:"error,omitempty"`
	// Status fields are optional so an older client still reads the reply.
	Sessions       string        `json:"sessions,omitempty"`
	SessionsReason string        `json:"sessions_reason,omitempty"`
	Targets        []TargetState `json:"targets,omitempty"`
}

// TargetState is one registered project target as Core reports it.
type TargetState struct {
	Project string `json:"project"`
	Target  string `json:"target"`
	Path    string `json:"path"`
	State   string `json:"state"`
	Reason  string `json:"reason,omitempty"`
}

// Status is the Core state a health reply carries besides "ready".
type Status struct {
	Sessions       string
	SessionsReason string
	Targets        []TargetState
}

type Server struct {
	path       string
	listener   *net.UnixListener
	uid        uint32
	socketInfo os.FileInfo
	status     atomic.Pointer[func() Status]
}

// SetStatus sets the function each health reply asks for Core's session and
// target state. It is safe to call while the server is serving.
func (s *Server) SetStatus(f func() Status) {
	if f == nil {
		s.status.Store(nil)
		return
	}
	s.status.Store(&f)
}

func Listen(path string) (*Server, error) {
	if path == "" {
		return nil, errors.New("empty IPC socket path")
	}
	abs, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	if len(abs) > 100 {
		return nil, errors.New("IPC socket path too long for portable Unix-domain socket limits")
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
		return nil, err
	}
	if info, err := os.Lstat(abs); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || info.Mode()&os.ModeSocket == 0 {
			return nil, errors.New("refusing to replace non-socket IPC path")
		}
		return nil, errors.New("IPC socket path already exists; refusing to unlink it")
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	addr := &net.UnixAddr{Name: abs, Net: "unix"}
	ln, err := net.ListenUnix("unix", addr)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(abs, 0o600); err != nil {
		ln.Close()
		os.Remove(abs)
		return nil, err
	}
	info, err := os.Lstat(abs)
	if err != nil {
		ln.Close()
		return nil, err
	}
	return &Server{path: abs, listener: ln, uid: uint32(os.Getuid()), socketInfo: info}, nil
}

// RemoveStaleSocket removes only a current-user-owned Unix socket whose listener
// is demonstrably absent. Callers must hold the Core instance lock first.
func RemoveStaleSocket(path string) error {
	abs, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		return err
	}
	info, err := os.Lstat(abs)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || info.Mode()&os.ModeSocket == 0 {
		return errors.New("refusing to remove a non-socket runtime path")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uint32(os.Getuid()) {
		return errors.New("refusing to remove a socket not owned by the current user")
	}
	conn, dialErr := net.DialTimeout("unix", abs, 500*time.Millisecond)
	if dialErr == nil {
		conn.Close()
		return errors.New("refusing to remove an active IPC socket")
	}
	if !errors.Is(dialErr, syscall.ECONNREFUSED) {
		return fmt.Errorf("cannot prove IPC socket is stale: %w", dialErr)
	}
	current, err := os.Lstat(abs)
	if err != nil {
		return err
	}
	if !os.SameFile(info, current) {
		return errors.New("IPC socket path changed during stale check")
	}
	if err := os.Remove(abs); err != nil {
		return err
	}
	if dir, err := os.Open(filepath.Dir(abs)); err == nil {
		syncErr := dir.Sync()
		dir.Close()
		if syncErr != nil {
			return syncErr
		}
	}
	return nil
}

func (s *Server) Serve(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			s.listener.Close()
		case <-done:
		}
	}()
	defer close(done)
	for {
		conn, err := s.listener.AcceptUnix()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn *net.UnixConn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	uid, err := peerUID(conn)
	if err != nil || uid != s.uid {
		return
	}
	reader := bufio.NewReaderSize(conn, maxRequestBytes)
	line, err := reader.ReadSlice('\n')
	if err != nil || len(line) > maxRequestBytes {
		return
	}
	var req Request
	if err := json.Unmarshal(line, &req); err != nil {
		s.write(conn, Response{Version: protocolVersion, Error: "invalid request"})
		return
	}
	if req.Version != protocolVersion {
		s.write(conn, Response{Version: protocolVersion, Error: "unsupported protocol version"})
		return
	}
	if req.Action != "health" {
		s.write(conn, Response{Version: protocolVersion, Error: "unsupported action"})
		return
	}
	resp := Response{Version: protocolVersion, OK: true, State: "ready", NetworkUsed: false}
	if f := s.status.Load(); f != nil {
		st := (*f)()
		resp.Sessions, resp.SessionsReason, resp.Targets = st.Sessions, st.SessionsReason, st.Targets
	}
	s.write(conn, resp)
}

func (s *Server) Close() error {
	if s == nil || s.listener == nil {
		return nil
	}
	err := s.listener.Close()
	if errors.Is(err, net.ErrClosed) {
		err = nil
	}
	if current, statErr := os.Lstat(s.path); statErr == nil && os.SameFile(current, s.socketInfo) {
		if removeErr := os.Remove(s.path); removeErr != nil && err == nil {
			err = removeErr
		}
	} else if statErr != nil && !errors.Is(statErr, os.ErrNotExist) && err == nil {
		err = statErr
	}
	s.listener = nil
	return err
}

func (s *Server) write(conn *net.UnixConn, resp Response) {
	data, err := json.Marshal(resp)
	if err != nil {
		return
	}
	_, _ = conn.Write(append(data, '\n'))
}

func peerUID(conn *net.UnixConn) (uint32, error) {
	raw, err := conn.SyscallConn()
	if err != nil {
		return 0, err
	}
	var cred *syscall.Ucred
	var controlErr error
	if err := raw.Control(func(fd uintptr) {
		cred, controlErr = syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
	}); err != nil {
		return 0, err
	}
	if controlErr != nil {
		return 0, controlErr
	}
	if cred == nil {
		return 0, fmt.Errorf("peer credentials unavailable")
	}
	return cred.Uid, nil
}

func Check(path string) (Response, error) {
	conn, err := net.DialTimeout("unix", path, 2*time.Second)
	if err != nil {
		return Response{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	req, _ := json.Marshal(Request{Version: protocolVersion, Action: "health"})
	if _, err := conn.Write(append(req, '\n')); err != nil {
		return Response{}, err
	}
	var resp Response
	if err := json.NewDecoder(bufio.NewReader(conn)).Decode(&resp); err != nil {
		return Response{}, err
	}
	if resp.Version != protocolVersion {
		return Response{}, errors.New("Core returned unsupported protocol version")
	}
	if !resp.OK {
		return resp, fmt.Errorf("Core health request failed: %s", resp.Error)
	}
	return resp, nil
}
