//go:build rehearsal

package core

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TBOHell/switchboard-workspace/internal/library"
)

func TestKateLaunch(t *testing.T) {
	ctx := context.Background()
	principal := fmt.Sprintf("uid:%d", os.Getuid())
	t.Setenv("SB_PRIVATE_TEST", "never-forward")
	for _, mode := range []string{"success", "cancel", "wrong", "editor", "modified", "replaced", "hardlink", "symlink", "missing", "revoke", "session", "manifest", "shared", "failure"} {
		t.Run(mode, func(t *testing.T) {
			s, r, _, path := referenceFixture(t)
			name := "--test ; #1 & 50%.md"
			source := filepath.Join(filepath.Dir(path), name)
			requireReferenceOK(t, os.Rename(path, source))
			r.Source.Declaration.RelativePath = name
			base := t.TempDir()
			imp := trialIntake(t, s, r, base, new(library.Registry))
			dir := filepath.Join(base, "projects")
			manifest := trialDestination(t, imp, dir)
			sel, p, err := imp.selectDeclaredImport(ctx, principal, dir, source)
			requireReferenceOK(t, err)
			rev, err := sel.confirm(ctx, p, false)
			requireReferenceOK(t, err)
			asset := fmt.Sprintf("%x", rev.Asset)
			o, prompt, err := prepareRead(principal, dir, "p", asset, imp.registry, &imp)
			requireReferenceOK(t, err)
			defer o.Revoke()
			version := "first"
			calls := 0
			target := filepath.Join(imp.target.Path, rev.Observation.Location.RelativePath)
			k := kateController{identify: func() (string, error) { return version, nil }, start: func(c *exec.Cmd) error {
				calls++
				if c.Path != katePath || len(c.Args) != 6 || strings.Join(c.Args[1:5], " ") != "--startanon --encoding UTF-8 --" || c.Dir != "/" || len(c.ExtraFiles) != 0 || c.Stdin != nil || c.Stdout != nil || c.Stderr != nil || strings.Contains(strings.Join(c.Env, " "), "never-forward") {
					t.Fatal("unexpected command or inherited data")
				}
				u, err := url.Parse(c.Args[5])
				if err != nil || u.Scheme != "file" || u.Host != "" || u.Path != target || u.Fragment != "" || u.RawQuery != "" {
					t.Fatal("wrong document")
				}
				if mode == "failure" {
					return os.ErrPermission
				}
				return nil
			}}
			if _, _, err := k.prepare(ctx, s, o); err == nil {
				t.Fatal("launch before read approval")
			}
			requireReferenceOK(t, o.Approve(ctx, prompt))
			nonce, msg, err := k.prepare(ctx, s, o)
			requireReferenceOK(t, err)
			if !strings.Contains(msg, target) || !strings.Contains(msg, "revision 1") {
				t.Fatal("missing prompt evidence")
			}
			input := nonce
			switch mode {
			case "wrong":
				input = "bogus"
			case "cancel":
				k.reset()
			case "editor":
				version = "changed"
			case "modified":
				requireReferenceOK(t, os.WriteFile(target, []byte("new"), 0600))
			case "missing", "replaced", "symlink":
				requireReferenceOK(t, os.Rename(target, target+".old"))
				if mode == "replaced" {
					requireReferenceOK(t, os.WriteFile(target, []byte("alpha"), 0600))
				}
				if mode == "symlink" {
					requireReferenceOK(t, os.Symlink(target+".old", target))
				}
			case "hardlink":
				requireReferenceOK(t, os.Link(target, target+".extra"))
			case "revoke":
				o.Revoke()
			case "shared":
				_, err := imp.registry.Register("second", rev.Observation, rev.Asset, rev.Sequence)
				requireReferenceOK(t, err)
			case "manifest":
				requireReferenceOK(t, os.Rename(manifest, manifest+".held"))
			case "session":
				o, prompt, err = prepareRead(principal, dir, "p", asset, imp.registry, &imp)
				requireReferenceOK(t, err)
				defer o.Revoke()
				requireReferenceOK(t, o.Approve(ctx, prompt))
			}
			if err := k.confirm(ctx, s, o, input); (err == nil) != (mode == "success") {
				t.Fatal("unexpected result", err)
			}
			if err := k.confirm(ctx, s, o, nonce); err == nil {
				t.Fatal("replay")
			}
			want := 0
			if mode == "success" || mode == "failure" {
				want = 1
			}
			if calls != want {
				t.Fatalf("launch count %d", calls)
			}
		})
	}
}
