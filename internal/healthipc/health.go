// Package healthipc exposes Core's small local-only endpoint: health and
// status for any caller running as the owner, and target registration.
package healthipc

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const protocolVersion = 1

// maxRequestBytes bounds one request line; it leaves room for a PATH_MAX path.
const maxRequestBytes = 16384

// maxIDBytes bounds request IDs and idempotency keys.
const maxIDBytes = 128

// Actions the server accepts.
const (
	ActionHealth    = "health"
	ActionTargetAdd = "target.add"
)

// Request is one request line. Unknown fields are refused, so a field that
// would change what a request is allowed to do is never silently dropped.
type Request struct {
	Reference *ReferenceQuery `json:"reference,omitempty"`
	Version   int             `json:"version"`
	Action    string          `json:"action"`
	// RequestID is echoed in the reply. IdempotencyKey is required for
	// target.add; see AddTarget.
	RequestID      string `json:"request_id,omitempty"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
	Project        string `json:"project,omitempty"`
	Target         string `json:"target,omitempty"`
	Path           string `json:"path,omitempty"`
	// Profile and Command are for run.start only.
	Profile string   `json:"profile,omitempty"`
	Command []string `json:"command,omitempty"`
	// RunID is for run.review and run.apply; Digest for run.apply only.
	RunID  string `json:"run_id,omitempty"`
	Digest string `json:"digest,omitempty"`
}

type Response struct {
	Reference   *ReferenceResult `json:"reference,omitempty"`
	Version     int              `json:"version"`
	OK          bool             `json:"ok"`
	State       string           `json:"state"`
	NetworkUsed bool             `json:"network_used"`
	Error       string           `json:"error,omitempty"`
	// Status fields are optional so an older client still reads the reply.
	Sessions       string        `json:"sessions,omitempty"`
	SessionsReason string        `json:"sessions_reason,omitempty"`
	Targets        []TargetState `json:"targets,omitempty"`
	RequestID      string        `json:"request_id,omitempty"`
	// Added is the target a successful target.add registered.
	Added *TargetState `json:"added,omitempty"`
	// Review is a run.review reply; Apply a run.apply outcome, which can
	// come with an error (stale originals, a partial apply).
	Review *Review       `json:"review,omitempty"`
	Apply  *ApplyOutcome `json:"apply,omitempty"`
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
	retrieve     atomic.Pointer[RetrievalFunc]
	path         string
	listener     *net.UnixListener
	uid          uint32
	socketInfo   os.FileInfo
	status       atomic.Pointer[func() Status]
	addTarget    atomic.Pointer[AddTargetFunc]
	run          atomic.Pointer[RunFunc]
	runReason    atomic.Pointer[string]
	review       atomic.Pointer[reviewFuncs]
	reviewReason atomic.Pointer[string]
	// handlers tracks open connections so Serve returns only after every
	// run it started has finished.
	handlers sync.WaitGroup
}

// AddTargetFunc registers a project target and returns its state.
type AddTargetFunc func(project, target, path string) (TargetState, error)

// SetAddTarget sets the function target.add requests call. Until it is set,
// target.add is refused. It is safe to call while the server is serving.
func (s *Server) SetAddTarget(f AddTargetFunc) {
	if f == nil {
		s.addTarget.Store(nil)
		return
	}
	s.addTarget.Store(&f)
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
	// Runs are cancelled with ctx; wait for them to record their end.
	defer s.handlers.Wait()
	for {
		conn, err := s.listener.AcceptUnix()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		s.handlers.Add(1)
		go func() {
			defer s.handlers.Done()
			s.handle(ctx, conn)
		}()
	}
}

func (s *Server) handle(ctx context.Context, conn *net.UnixConn) {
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
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		s.write(conn, Response{Version: protocolVersion, Error: "invalid request"})
		return
	}
	if req.Version != protocolVersion {
		s.write(conn, Response{Version: protocolVersion, Error: "unsupported protocol version"})
		return
	}
	if len(req.RequestID) > maxIDBytes {
		s.write(conn, Response{Version: protocolVersion, Error: "request_id too long"})
		return
	}
	if req.Reference != nil && req.Action != actionRetrieve {
		s.write(conn, Response{Version: protocolVersion, Error: "invalid request"})
		return
	}
	switch req.Action {
	case actionRetrieve:
		s.write(conn, s.retrieval(ctx, req))
	case ActionHealth:
		s.health(conn, req)
	case ActionTargetAdd:
		// Registration checks the folder and writes the record; give it
		// longer than a health reply.
		_ = conn.SetDeadline(time.Now().Add(addTargetTimeout))
		s.write(conn, s.targetAdd(req))
	case ActionRunStart:
		s.runStart(ctx, conn, reader, req)
	case ActionRunReview, ActionRunApply:
		_ = conn.SetDeadline(time.Now().Add(reviewTimeout))
		s.write(conn, s.reviewAction(req))
	default:
		s.write(conn, Response{Version: protocolVersion, RequestID: req.RequestID, Error: "unsupported action"})
	}
}

// addTargetTimeout bounds one target.add exchange on both sides.
const addTargetTimeout = 15 * time.Second

func (s *Server) targetAdd(req Request) Response {
	resp := Response{Version: protocolVersion, RequestID: req.RequestID}
	switch {
	case req.RequestID == "":
		resp.Error = "target.add requires request_id"
	case req.IdempotencyKey == "" || len(req.IdempotencyKey) > maxIDBytes:
		resp.Error = "target.add requires an idempotency_key of at most 128 bytes"
	case req.Project == "" || req.Target == "" || req.Path == "":
		resp.Error = "target.add requires project, target and path"
	case req.Profile != "" || len(req.Command) > 0 || req.RunID != "" || req.Digest != "":
		resp.Error = "target.add does not take a profile, command, run_id or digest"
	}
	if resp.Error != "" {
		return resp
	}
	f := s.addTarget.Load()
	if f == nil {
		resp.Error = "target registration is not available"
		return resp
	}
	st, err := (*f)(req.Project, req.Target, req.Path)
	if err != nil {
		resp.Error = err.Error()
		return resp
	}
	resp.OK, resp.State, resp.Added = true, "ready", &st
	return resp
}

func (s *Server) health(conn *net.UnixConn, req Request) {
	resp := Response{Version: protocolVersion, OK: true, State: "ready", NetworkUsed: false, RequestID: req.RequestID}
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
	resp, err := exchange(path, Request{Version: protocolVersion, Action: ActionHealth}, 3*time.Second)
	if err != nil {
		return Response{}, err
	}
	if !resp.OK {
		return resp, fmt.Errorf("Core health request failed: %s", resp.Error)
	}
	return resp, nil
}

// AddTarget asks Core to register a project target. The request and
// idempotency key are new for every call. Core does not keep a table of
// keys yet; repeating an add is still safe because registering the same
// folder again under the same name changes nothing, and another folder
// under that name is refused.
func AddTarget(path, project, target, folder string) (TargetState, error) {
	id, err := newID()
	if err != nil {
		return TargetState{}, err
	}
	key, err := newID()
	if err != nil {
		return TargetState{}, err
	}
	resp, err := exchange(path, Request{Version: protocolVersion, Action: ActionTargetAdd, RequestID: id,
		IdempotencyKey: key, Project: project, Target: target, Path: folder}, addTargetTimeout)
	if err != nil {
		return TargetState{}, err
	}
	// A Core older than target.add does not echo request IDs.
	if !resp.OK && resp.Error == "unsupported action" && (resp.RequestID == "" || resp.RequestID == id) {
		return TargetState{}, errors.New("this Core does not support target registration; restart it with the current sb")
	}
	if resp.RequestID != id {
		return TargetState{}, errors.New("Core reply does not match the request")
	}
	if !resp.OK {
		return TargetState{}, errors.New(resp.Error)
	}
	if resp.Added == nil {
		return TargetState{}, errors.New("Core did not report the registered target")
	}
	return *resp.Added, nil
}

func exchange(path string, req Request, timeout time.Duration) (Response, error) {
	conn, err := net.DialTimeout("unix", path, 2*time.Second)
	if err != nil {
		return Response{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	data, err := json.Marshal(req)
	if err != nil {
		return Response{}, err
	}
	if len(data) >= maxRequestBytes {
		return Response{}, errors.New("request too large")
	}
	if _, err := conn.Write(append(data, '\n')); err != nil {
		return Response{}, err
	}
	var resp Response
	if err := json.NewDecoder(bufio.NewReader(conn)).Decode(&resp); err != nil {
		return Response{}, err
	}
	if resp.Version != protocolVersion {
		return Response{}, errors.New("Core returned unsupported protocol version")
	}
	return resp, nil
}

func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
