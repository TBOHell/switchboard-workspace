package healthipc

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"time"
)

// ActionRunStart starts one command for the owner. Typing it is the
// approval for that one run; see internal/core.OwnerRuns.
const ActionRunStart = "run.start"

// maxFrameData bounds the output bytes one frame carries.
const maxFrameData = 32 << 10

// maxFrameBytes bounds one encoded frame on the client side. Base64 of
// maxFrameData plus the frame fields fits well inside it.
const maxFrameBytes = 128 << 10

// runWriteTimeout bounds one frame write. A client that stops reading for
// longer is treated as gone and its run is cancelled.
const runWriteTimeout = 30 * time.Second

// maxCommandArgs bounds the argument count of one run. The request line
// limit bounds their total size.
const maxCommandArgs = 256

// Output streams a frame can carry.
const (
	StreamStdout = "stdout"
	StreamStderr = "stderr"
)

// RunRequest is what run.start asks Core to run.
type RunRequest struct {
	Key     string
	Project string
	Target  string
	Profile string
	Command []string
}

// RunResult is what Core reports about a finished run.
type RunResult struct {
	RunID       string   `json:"run_id,omitempty"`
	SessionID   string   `json:"session_id,omitempty"`
	GrantID     string   `json:"grant_id,omitempty"`
	Started     bool     `json:"started"`
	ExitCode    int      `json:"exit_code"`
	Signal      int      `json:"signal,omitempty"`
	Enforcement string   `json:"enforcement,omitempty"`
	Reasons     []string `json:"reasons,omitempty"`
	DiskBreach  string   `json:"disk_breach,omitempty"`
	Changes     string   `json:"changes,omitempty"`
}

// RunFrame is one line of a run.start reply. Output frames carry Stream and
// Data. The last frame has Done set and carries the result or an error.
type RunFrame struct {
	Version   int        `json:"version"`
	RequestID string     `json:"request_id,omitempty"`
	Stream    string     `json:"stream,omitempty"`
	Data      []byte     `json:"data,omitempty"`
	Done      bool       `json:"done,omitempty"`
	OK        bool       `json:"ok,omitempty"`
	Error     string     `json:"error,omitempty"`
	Result    *RunResult `json:"result,omitempty"`
}

// RunFunc runs one owner command. It must return once ctx is cancelled.
// Its output goes to stdout and stderr; it gets no input.
type RunFunc func(ctx context.Context, req RunRequest, stdout, stderr io.Writer) (RunResult, error)

// SetRun sets the function run.start requests call. Until it is set,
// run.start is refused. It is safe to call while the server is serving.
func (s *Server) SetRun(f RunFunc) {
	if f == nil {
		s.run.Store(nil)
		return
	}
	s.run.Store(&f)
}

func validateRun(req Request) string {
	switch {
	case req.RequestID == "":
		return "run.start requires request_id"
	case req.IdempotencyKey == "" || len(req.IdempotencyKey) > maxIDBytes:
		return "run.start requires an idempotency_key of at most 128 bytes"
	case req.Path != "" || req.RunID != "" || req.Digest != "":
		return "run.start does not take a path, run_id or digest"
	case req.Project == "" || req.Target == "" || req.Profile == "":
		return "run.start requires project, target and profile"
	case len(req.Command) == 0 || req.Command[0] == "":
		return "run.start requires a command"
	case len(req.Command) > maxCommandArgs:
		return "run.start command has too many arguments"
	}
	for _, arg := range req.Command {
		if strings.IndexByte(arg, 0) >= 0 {
			return "run.start command arguments cannot contain NUL bytes"
		}
	}
	return ""
}

// runStart serves one run.start connection: it streams output frames and
// ends with a done frame. If the client closes the connection or stops
// reading, the run is cancelled.
func (s *Server) runStart(ctx context.Context, conn *net.UnixConn, reader *bufio.Reader, req Request) {
	out := &frameConn{conn: conn, id: req.RequestID}
	if msg := validateRun(req); msg != "" {
		out.done(RunFrame{Error: msg})
		return
	}
	if reader.Buffered() > 0 {
		out.done(RunFrame{Error: "run.start takes one request per connection"})
		return
	}
	f := s.run.Load()
	if f == nil {
		out.done(RunFrame{Error: s.runUnavailable()})
		return
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	out.cancel = cancel
	// The run can take any time; only writes are bounded from here on.
	_ = conn.SetDeadline(time.Time{})
	// The client sends nothing more. Anything it sends, or closing its
	// side, cancels the run.
	go func() {
		var b [1]byte
		_, _ = conn.Read(b[:])
		cancel()
	}()
	res, err := (*f)(ctx, RunRequest{Key: req.IdempotencyKey, Project: req.Project, Target: req.Target,
		Profile: req.Profile, Command: req.Command},
		streamWriter{out, StreamStdout}, streamWriter{out, StreamStderr})
	final := RunFrame{OK: err == nil}
	if err != nil {
		final.Error = err.Error()
	}
	if res.RunID != "" || err == nil {
		final.Result = &res
	}
	out.done(final)
}

// SetRunUnavailable sets the reason run.start gives while no run function
// is set.
func (s *Server) SetRunUnavailable(reason string) {
	s.runReason.Store(&reason)
}

func (s *Server) runUnavailable() string {
	if r := s.runReason.Load(); r != nil && *r != "" {
		return "runs are not available: " + *r
	}
	return "runs are not available"
}

// frameConn writes run frames one at a time. After a failed write it drops
// all later output and cancels the run.
type frameConn struct {
	mu     sync.Mutex
	conn   *net.UnixConn
	id     string
	cancel context.CancelFunc
	failed bool
	closed bool
}

func (f *frameConn) send(frame RunFrame) {
	if f.failed || f.closed {
		return
	}
	frame.Version, frame.RequestID = protocolVersion, f.id
	data, err := json.Marshal(frame)
	if err == nil {
		_ = f.conn.SetWriteDeadline(time.Now().Add(runWriteTimeout))
		_, err = f.conn.Write(append(data, '\n'))
	}
	if err != nil {
		f.failed = true
		if f.cancel != nil {
			f.cancel()
		}
	}
}

func (f *frameConn) output(stream string, p []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for len(p) > 0 && !f.failed && !f.closed {
		n := min(len(p), maxFrameData)
		f.send(RunFrame{Stream: stream, Data: p[:n]})
		p = p[n:]
	}
}

func (f *frameConn) done(frame RunFrame) {
	f.mu.Lock()
	defer f.mu.Unlock()
	frame.Done = true
	f.send(frame)
	f.closed = true
}

// streamWriter never fails, so a client that went away cannot block the
// command on a full pipe; its output is dropped and the run is cancelled.
type streamWriter struct {
	f      *frameConn
	stream string
}

func (w streamWriter) Write(p []byte) (int, error) {
	w.f.output(w.stream, p)
	return len(p), nil
}

// ErrOldCore means the running Core predates run.start.
var ErrOldCore = errors.New("this Core does not support sb run; restart it with the current sb")

// Run asks Core to run one command and copies its output to stdout and
// stderr as it arrives. The request and idempotency key are new for every
// call, so a repeated call is a new run. Closing the connection (for
// example when this process is interrupted) cancels the run in Core.
func Run(ctx context.Context, path string, req RunRequest, stdout, stderr io.Writer) (RunResult, error) {
	id, err := newID()
	if err != nil {
		return RunResult{}, err
	}
	key, err := newID()
	if err != nil {
		return RunResult{}, err
	}
	data, err := json.Marshal(Request{Version: protocolVersion, Action: ActionRunStart, RequestID: id,
		IdempotencyKey: key, Project: req.Project, Target: req.Target, Profile: req.Profile, Command: req.Command})
	if err != nil {
		return RunResult{}, err
	}
	if len(data) >= maxRequestBytes {
		return RunResult{}, errors.New("command too long for one request")
	}
	var d net.Dialer
	dialCtx, cancelDial := context.WithTimeout(ctx, 2*time.Second)
	c, err := d.DialContext(dialCtx, "unix", path)
	cancelDial()
	if err != nil {
		return RunResult{}, err
	}
	conn := c.(*net.UnixConn)
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	_ = conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
	if _, err := conn.Write(append(data, '\n')); err != nil {
		return RunResult{}, err
	}
	reader := bufio.NewReaderSize(conn, maxFrameBytes)
	for first := true; ; first = false {
		line, err := reader.ReadSlice('\n')
		if err != nil {
			if ctx.Err() != nil {
				return RunResult{}, ctx.Err()
			}
			if errors.Is(err, bufio.ErrBufferFull) {
				return RunResult{}, errors.New("Core sent an oversized frame")
			}
			return RunResult{}, errors.New("connection to Core ended before the run finished")
		}
		var frame RunFrame
		if err := json.Unmarshal(line, &frame); err != nil {
			return RunResult{}, errors.New("Core sent an invalid frame")
		}
		if frame.Version != protocolVersion {
			return RunResult{}, errors.New("Core returned unsupported protocol version")
		}
		// A Core older than run.start refuses the new fields or the action
		// and does not echo the request ID.
		if first && frame.RequestID == "" && (frame.Error == "invalid request" || frame.Error == "unsupported action") {
			return RunResult{}, ErrOldCore
		}
		if frame.RequestID != id {
			return RunResult{}, errors.New("Core reply does not match the request")
		}
		if frame.Done {
			var res RunResult
			if frame.Result != nil {
				res = *frame.Result
			}
			if !frame.OK {
				msg := frame.Error
				if msg == "" {
					msg = "run failed"
				}
				return res, errors.New(msg)
			}
			if frame.Result == nil {
				return res, errors.New("Core did not report the run result")
			}
			return res, nil
		}
		var w io.Writer
		switch frame.Stream {
		case StreamStdout:
			w = stdout
		case StreamStderr:
			w = stderr
		default:
			return RunResult{}, errors.New("Core sent a frame for an unknown stream")
		}
		if _, err := w.Write(frame.Data); err != nil {
			return RunResult{}, err
		}
	}
}
