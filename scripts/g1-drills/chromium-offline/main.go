// Command chromium-offline is the G1 ninth follow-up drill (ADR-0029
// evidence): a headless Chromium under the unchanged ADR-0028 launcher with
// no network, driven over a pipe, saving a file into an outbox that becomes
// a sealed staging submission.
//
// The launcher passes only stdin, stdout and stderr to the command, and uses
// descriptor 3 for the seccomp filter. Chromium's --remote-debugging-pipe
// reads commands on descriptor 3 and writes replies on descriptor 4, so the
// sandboxed shell moves stdin to 3 and stdout to 4 before starting Chromium.
// No launcher change is needed.
//
// It prints key=value evidence only. Paths inside the drill root are printed
// relative to it, and the home directory is replaced by "~".
//
// Usage (see run-followups9.sh):
//
//	go run ./scripts/g1-drills/chromium-offline -root DIR -app DIR -flatpak-files DIR
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/TBOHell/switchboard-workspace/internal/sandbox"
	"github.com/TBOHell/switchboard-workspace/internal/staging"
)

var home, _ = os.UserHomeDir()

func scrub(s string) string {
	if home != "" {
		s = strings.ReplaceAll(s, home, "~")
	}
	return strings.ReplaceAll(s, "\n", " | ")
}

func out(k string, v any) { fmt.Printf("%s=%s\n", k, scrub(fmt.Sprint(v))) }

const page = `<!doctype html>
<html><head><title>Switchboard offline drill</title></head>
<body><h1>Offline drill page</h1><p id="fact">The answer is 42.</p>
<script>
function save() {
  const b = new Blob(["drill report\nanswer=42\n"], {type: "text/plain"});
  const a = document.createElement("a");
  a.href = URL.createObjectURL(b);
  a.download = "report.txt";
  document.body.appendChild(a);
  a.click();
}
</script></body></html>
`

func main() {
	root := flag.String("root", "", "drill root (non-hidden folder in home; becomes the writable root)")
	app := flag.String("app", "", "copy of the Chromium app files inside the drill root")
	fpFiles := flag.String("flatpak-files", "", "the installed Flatpak app files (to show the launcher refuses them)")
	flag.Parse()
	if *root == "" || *app == "" || *fpFiles == "" {
		flag.Usage()
		os.Exit(2)
	}
	l, err := sandbox.NewLauncher()
	if err != nil {
		out("launcher_error", err)
		os.Exit(1)
	}
	l.WritableRoots = []string{*root}

	work := filepath.Join(*root, "work")
	outbox := filepath.Join(*root, "outbox")
	base := filepath.Join(*root, "base")
	for _, d := range []string{work, outbox, base} {
		must(os.MkdirAll(d, 0o755))
	}
	must(os.WriteFile(filepath.Join(work, "page.html"), []byte(page), 0o644))

	limits := sandbox.Limits{MemoryMax: 2 << 30, TasksMax: 256, CPUQuotaPercent: 200, RuntimeMax: 5 * time.Minute}
	out("limits", "MemoryMax=2G TasksMax=256 CPUQuota=200% RuntimeMax=300s (standard profile values)")

	// 1. The installed Flatpak files cannot be mounted: /var is a refused source.
	_, err = l.Run(context.Background(), sandbox.Launch{Spec: spec(*fpFiles, work, outbox, nil), Limits: limits})
	out("flatpak_files_mount_refused", err != nil)
	if err != nil {
		out("flatpak_files_mount_error", err)
	}

	// The launch base: the originals as they were when the session started.
	lb, err := staging.RecordLaunchBase(base, staging.LaunchIdentity{Session: "sess-drill", Project: "proj-drill",
		Task: "task-drill", Target: "proj-drill/base"}, staging.SnapshotLimits{MaxEntries: 1000, MaxBytes: 64 << 20}, time.Now())
	if err != nil {
		out("staging_launch_base_error", err)
		return
	}

	// 2. Chromium with its own sandbox enabled.
	a := runBrowser(l, *app, work, outbox, limits, nil, false)
	out("own_sandbox_started", a.started)
	out("own_sandbox_exit", a.exit)
	out("own_sandbox_stderr_sandbox_lines", a.sandboxLines)

	// 3. Chromium with --no-sandbox: the outer sandbox is the only boundary.
	b := runBrowser(l, *app, work, outbox, limits, []string{"--no-sandbox"}, true)
	out("no_sandbox_started", b.started)
	out("no_sandbox_exit", b.exit)
	out("no_sandbox_unit_result", b.unitResult)
	out("no_sandbox_stderr_sandbox_lines", b.sandboxLines)

	// 4. Nothing left behind.
	time.Sleep(time.Second)
	out("leftover_processes", countProcs("sbdrill-profile"))
	out("leftover_scopes", countScopes())
	out("outbox_entries", listDir(outbox))

	// 5. Outbox -> sealed staging submission -> content check -> tamper check.
	sl := staging.Limits{MaxEntries: 100, MaxFileBytes: 64 << 20, MaxTotalBytes: 256 << 20}
	m, err := staging.ReadChanges(outbox, base, sl)
	if err != nil {
		out("staging_read_error", err)
		return
	}
	for _, c := range m.Changes {
		out("staging_change", fmt.Sprintf("%s kind=%s type=%s size=%d sha256=%s", c.Path, c.Kind, c.Type, c.Size, c.SHA256))
	}
	sub, err := staging.Seal(outbox, base, staging.Meta{ID: "sub-drill9", Revision: 1, Project: "proj-drill",
		Task: "task-drill", Session: "sess-drill", Actor: "agent-drill", Created: time.Now()}, lb, sl)
	if err != nil {
		out("staging_submission_error", err)
		return
	}
	d, _ := sub.Digest()
	out("staging_submission_digest", d)
	out("staging_verify_untouched", errString(staging.VerifyContent(outbox, base, sub, sl)))
	if len(m.Changes) > 0 {
		f, err := os.OpenFile(filepath.Join(outbox, m.Changes[0].Path), os.O_APPEND|os.O_WRONLY, 0)
		if err == nil {
			_, _ = f.WriteString("tampered\n")
			_ = f.Close()
		}
		err = staging.VerifyContent(outbox, base, sub, sl)
		out("staging_verify_after_edit_is_tampered", errors.Is(err, staging.ErrTampered))
	}
}

func errString(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}

func must(err error) {
	if err != nil {
		out("setup_error", err)
		os.Exit(1)
	}
}

func spec(appSrc, work, outbox string, args []string) sandbox.Spec {
	cmd := append([]string{"/bin/sh", "-c",
		`exec /app/chromium/chrome "$@" 3<&0 4>&1 </dev/null >&2`, "sh"}, args...)
	return sandbox.Spec{
		Command: cmd,
		Env:     map[string]string{"PATH": "/usr/bin", "HOME": "/tmp", "LANG": "C.UTF-8"},
		Mounts: []sandbox.Mount{
			{Source: appSrc, Dest: "/app", Access: sandbox.ReadOnly},
			{Source: work, Dest: "/work", Access: sandbox.ReadOnly},
			{Source: outbox, Dest: "/outbox", Access: sandbox.ReadWrite},
		},
		WorkDir: "/tmp",
	}
}

type browserRun struct {
	started      bool
	exit         string
	unitResult   string
	sandboxLines string
}

// cdp is a minimal Chrome DevTools Protocol client over the pipe transport
// (JSON messages, each ended by a NUL byte).
type cdp struct {
	w      io.Writer
	mu     sync.Mutex
	next   int
	wait   map[int]chan map[string]any
	events chan map[string]any
}

func (c *cdp) read(r io.Reader) {
	br := bufio.NewReader(r)
	for {
		msg, err := br.ReadBytes(0)
		if err != nil {
			close(c.events)
			return
		}
		var m map[string]any
		if json.Unmarshal(bytes.TrimSuffix(msg, []byte{0}), &m) != nil {
			continue
		}
		if id, ok := m["id"].(float64); ok {
			c.mu.Lock()
			ch := c.wait[int(id)]
			delete(c.wait, int(id))
			c.mu.Unlock()
			if ch != nil {
				ch <- m
			}
			continue
		}
		select {
		case c.events <- m:
		default:
		}
	}
}

func (c *cdp) call(session, method string, params map[string]any) (map[string]any, error) {
	c.mu.Lock()
	c.next++
	id := c.next
	ch := make(chan map[string]any, 1)
	c.wait[id] = ch
	c.mu.Unlock()
	msg := map[string]any{"id": id, "method": method, "params": params}
	if session != "" {
		msg["sessionId"] = session
	}
	data, _ := json.Marshal(msg)
	if _, err := c.w.Write(append(data, 0)); err != nil {
		return nil, err
	}
	select {
	case r := <-ch:
		if e, ok := r["error"]; ok {
			return nil, fmt.Errorf("%s: %v", method, e)
		}
		res, _ := r["result"].(map[string]any)
		return res, nil
	case <-time.After(20 * time.Second):
		return nil, fmt.Errorf("%s: no reply in 20s", method)
	}
}

func (c *cdp) waitEvent(method string, ok func(map[string]any) bool, d time.Duration) bool {
	deadline := time.After(d)
	for {
		select {
		case ev, open := <-c.events:
			if !open {
				return false
			}
			if ev["method"] == method {
				p, _ := ev["params"].(map[string]any)
				if ok == nil || ok(p) {
					return true
				}
			}
		case <-deadline:
			return false
		}
	}
}

func runBrowser(l *sandbox.Launcher, app, work, outbox string, lim sandbox.Limits, extra []string, full bool) browserRun {
	args := append([]string{
		"--headless", "--remote-debugging-pipe", "--user-data-dir=/tmp/sbdrill-profile",
		"--no-first-run", "--no-default-browser-check", "--disable-gpu", "--disable-breakpad",
		"--disable-background-networking", "--disable-component-update", "--disable-sync",
		"--password-store=basic", "--disable-dev-shm-usage",
	}, extra...)
	args = append(args, "file:///work/page.html")

	inR, inW, _ := os.Pipe()
	outR, outW, _ := os.Pipe()
	var stderr bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	type done struct {
		res sandbox.Result
		err error
	}
	fin := make(chan done, 1)
	go func() {
		r, err := l.Run(ctx, sandbox.Launch{Spec: spec(app, work, outbox, args), Limits: lim,
			Stdin: inR, Stdout: outW, Stderr: &stderr})
		inR.Close()
		outW.Close()
		fin <- done{r, err}
	}()
	c := &cdp{w: inW, wait: map[int]chan map[string]any{}, events: make(chan map[string]any, 256)}
	go c.read(outR)

	var br browserRun
	prefix := "own_sandbox_"
	if full {
		prefix = "no_sandbox_"
	}
	if v, err := c.call("", "Browser.getVersion", nil); err == nil {
		br.started = true
		out(prefix+"product", v["product"])
	} else {
		out(prefix+"getversion_error", err)
	}
	if br.started && full {
		drive(c, prefix, outbox)
	}
	if br.started {
		_, _ = c.call("", "Browser.close", nil)
	}
	inW.Close()
	var d done
	select {
	case d = <-fin:
	case <-time.After(30 * time.Second):
		cancel()
		d = <-fin
		out(prefix+"needed_cancel", true)
	}
	outR.Close()
	br.exit = fmt.Sprintf("code=%d signal=%d err=%v", d.res.ExitCode, int(d.res.Signal), d.err)
	br.unitResult = d.res.UnitResult
	var lines []string
	for _, ln := range strings.Split(stderr.String(), "\n") {
		if strings.Contains(strings.ToLower(ln), "sandbox") && len(lines) < 4 {
			if len(ln) > 220 {
				ln = ln[:220]
			}
			lines = append(lines, strings.TrimSpace(ln))
		}
	}
	br.sandboxLines = strings.Join(lines, " || ")
	if br.sandboxLines == "" {
		br.sandboxLines = "none"
	}
	return br
}

func drive(c *cdp, prefix, outbox string) {
	tg, err := c.call("", "Target.getTargets", nil)
	if err != nil {
		out(prefix+"targets_error", err)
		return
	}
	var target string
	infos, _ := tg["targetInfos"].([]any)
	for _, t := range infos {
		ti, _ := t.(map[string]any)
		if ti["type"] == "page" {
			target, _ = ti["targetId"].(string)
			out(prefix+"page_url", ti["url"])
		}
	}
	at, err := c.call("", "Target.attachToTarget", map[string]any{"targetId": target, "flatten": true})
	if err != nil {
		out(prefix+"attach_error", err)
		return
	}
	s, _ := at["sessionId"].(string)
	eval := func(expr string, await bool) string {
		r, err := c.call(s, "Runtime.evaluate", map[string]any{"expression": expr, "returnByValue": true, "awaitPromise": await})
		if err != nil {
			return "error: " + err.Error()
		}
		ro, _ := r["result"].(map[string]any)
		return fmt.Sprint(ro["value"])
	}
	out(prefix+"page_title", eval("document.title", false))
	out(prefix+"page_fact_text", eval("document.getElementById('fact').innerText", false))

	_, err = c.call("", "Browser.setDownloadBehavior", map[string]any{"behavior": "allow", "downloadPath": "/outbox", "eventsEnabled": true})
	out(prefix+"set_download_behavior", errString(err))
	eval("save()", false)
	ok := c.waitEvent("Browser.downloadProgress", func(p map[string]any) bool { return p["state"] == "completed" }, 20*time.Second)
	out(prefix+"download_completed", ok)
	out(prefix+"outbox_after_download", listDir(outbox))

	// The sandbox has loopback only: a page fetch and a navigation to the
	// outside must both fail.
	out(prefix+"fetch_external", eval(`fetch("https://example.com/").then(()=>"reached", e=>"failed: "+e.message)`, true))
	nav, err := c.call(s, "Page.navigate", map[string]any{"url": "https://example.com/"})
	if err != nil {
		out(prefix+"navigate_external", "error: "+err.Error())
	} else {
		out(prefix+"navigate_external_errortext", nav["errorText"])
	}
	// What the page can see of the sandbox filesystem through file: URLs.
	for _, p := range []string{"/etc/passwd", "/run", "/tmp/sbdrill-profile"} {
		r, err := c.call(s, "Page.navigate", map[string]any{"url": "file://" + p})
		v := ""
		if err != nil {
			v = "error: " + err.Error()
		} else if et, _ := r["errorText"].(string); et != "" {
			v = et
		} else {
			time.Sleep(500 * time.Millisecond)
			v = "loaded"
		}
		out(prefix+"file_url_"+strings.ReplaceAll(strings.Trim(p, "/"), "/", "_"), v)
	}
	if ps := countScopes(); ps > 0 {
		out(prefix+"scope_during_run", scopeUsage())
	}
}

func listDir(dir string) string {
	es, err := os.ReadDir(dir)
	if err != nil {
		return "error: " + err.Error()
	}
	var names []string
	for _, e := range es {
		fi, _ := e.Info()
		names = append(names, fmt.Sprintf("%s(%d bytes)", e.Name(), fi.Size()))
	}
	sort.Strings(names)
	if len(names) == 0 {
		return "empty"
	}
	return strings.Join(names, ",")
}

func countProcs(marker string) int {
	o, _ := exec.Command("pgrep", "-fc", marker).Output()
	n := 0
	fmt.Sscan(strings.TrimSpace(string(o)), &n)
	return n
}

func scopes() []string {
	o, _ := exec.Command("systemctl", "--user", "list-units", "--plain", "--no-legend", "--all", "sb-sandbox-*").Output()
	var us []string
	for _, ln := range strings.Split(string(o), "\n") {
		if f := strings.Fields(ln); len(f) > 0 {
			us = append(us, f[0])
		}
	}
	return us
}

func countScopes() int { return len(scopes()) }

func scopeUsage() string {
	var parts []string
	for _, u := range scopes() {
		o, _ := exec.Command("systemctl", "--user", "show", u, "-p", "MemoryCurrent", "-p", "MemoryPeak", "-p", "TasksCurrent", "-p", "MemoryMax", "-p", "TasksMax").Output()
		parts = append(parts, strings.Join(strings.Fields(string(o)), " "))
	}
	return strings.Join(parts, " ; ")
}
