//go:build rehearsal

package core

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/TBOHell/switchboard-workspace/internal/identity"
	"github.com/TBOHell/switchboard-workspace/internal/library"
)

// Only the package tested on this host. A replacement requires new evidence.
const katePath = "/usr/bin/kate"
const kateSHA = "5ae0f6eb1a081400435d08d8e601f6c4aa54ca7c1b8b2804234f90340cbc4b8b"

func kateVersion() (string, error) {
	fd, st, err := pinText(katePath)
	if err != nil {
		return "", err
	}
	defer syscall.Close(fd)
	if st.Uid != 0 || st.Mode&0022 != 0 || st.Mode&0111 == 0 || st.Size != 101112 {
		return "", ErrNotAuthorized
	}
	data, err := os.ReadFile(fmt.Sprintf("/proc/self/fd/%d", fd))
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != kateSHA {
		return "", ErrNotAuthorized
	}
	version := textVersion(st)
	return version, verifyTextPath(katePath, version)
}

func kateCommand(path string) *exec.Cmd {
	// Encode punctuation as a local URL. Never let a document name supply
	// options, a protocol, a query string or a command.
	target := (&url.URL{Scheme: "file", Path: path}).String()
	cmd := exec.Command(katePath, "--startanon", "--encoding", "UTF-8", "--", target)
	cmd.Dir = "/"
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	for _, name := range []string{"HOME", "USER", "LANG", "LC_ALL", "DISPLAY", "XAUTHORITY", "WAYLAND_DISPLAY", "XDG_RUNTIME_DIR", "XDG_SESSION_TYPE", "DBUS_SESSION_BUS_ADDRESS"} {
		if value := os.Getenv(name); value != "" {
			cmd.Env = append(cmd.Env, name+"="+value)
		}
	}
	// Unset standard streams map to the null device. No ExtraFiles.
	return cmd
}

func startKate(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

type katePlan struct {
	owner, session, resource, path, version, editor string
	rev                                             library.Revision
}

// The owner-window dispatcher is serial. A different request, including
// cancellation, invalidates the outstanding challenge.
type kateController struct {
	identify func() (string, error)
	start    func(*exec.Cmd) error
	pending  katePlan
	nonce    string
}

func (k *kateController) inspect(ctx context.Context, s Sessions, o *OwnerRead) (katePlan, error) {
	var zero katePlan
	if o == nil || o.managed == nil || o.project != "p" || o.owner != fmt.Sprintf("uid:%d", os.Getuid()) {
		return zero, ErrNotAuthorized
	}
	ref, session, _, err := o.Resolve(ctx, o.project, o.asset)
	if err != nil {
		return zero, err
	}
	loc := ref.Source.Declaration.RelativePath
	name := filepath.Base(loc)
	ext := strings.ToLower(filepath.Ext(name))
	if !labName(name) || (ext != ".txt" && ext != ".md") {
		return zero, ErrNotAuthorized
	}
	manifest, err := readManifest(o.dir, o.project)
	if err != nil {
		return zero, err
	}
	for _, rule := range manifest.Permissions.Assets {
		if rule.ID == o.asset || (rule.Root == ref.Root.ID && rule.Path == loc) {
			return zero, ErrNotAuthorized
		}
	}
	path := filepath.Join(ref.Root.Path, loc)
	if checkImportFolder(filepath.Dir(path)) != nil {
		return zero, ErrNotAuthorized
	}
	fd, st, err := pinText(path)
	if err != nil {
		return zero, err
	}
	syscall.Close(fd)
	version := textVersion(st)
	access := boundRead{o.Resolve, o.project, o.asset, o.resource, session.SessionID}
	rev, _, err := s.currentText(ctx, o.registry, ref, access, nil)
	if err != nil {
		return zero, err
	}
	editor, err := k.identify()
	if err != nil || editor == "" || verifyTextPath(path, version) != nil || ctx.Err() != nil {
		return zero, ErrNotAuthorized
	}
	return katePlan{o.owner, session.SessionID, o.resource, path, version, editor, rev}, nil
}

func (k *kateController) reset() { k.pending = katePlan{}; k.nonce = "" }

func (k *kateController) prepare(ctx context.Context, s Sessions, o *OwnerRead) (string, string, error) {
	k.reset()
	plan, err := k.inspect(ctx, s, o)
	if err != nil {
		return "", "", err
	}
	id, err := identity.New()
	if err != nil {
		return "", "", err
	}
	k.pending, k.nonce = plan, identity.Text(id)
	return k.nonce, fmt.Sprintf("Project P • revision %d\n%s\n\nOpen this saved copy once in Kate (%s)? Kate runs with your desktop permissions. It can change the copy, use plugins, keep recent files or backups and stay open after Switchboard closes.\n\nSave in Kate, then return here to review the new revision.", plan.rev.Sequence, plan.path, katePath), nil
}

func (k *kateController) confirm(ctx context.Context, s Sessions, o *OwnerRead, token string) error {
	plan, nonce := k.pending, k.nonce
	k.reset()
	if nonce == "" || token != nonce {
		return ErrNotAuthorized
	}
	current, err := k.inspect(ctx, s, o)
	if err != nil || current != plan {
		return ErrNotAuthorized
	}
	return k.start(kateCommand(plan.path))
}
