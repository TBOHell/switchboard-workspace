//go:build sqlite_trial

package core

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"filippo.io/age"

	"github.com/TBOHell/switchboard-workspace/internal/backup"
	"github.com/TBOHell/switchboard-workspace/internal/identity"
	"github.com/TBOHell/switchboard-workspace/internal/journal"
	"github.com/TBOHell/switchboard-workspace/internal/knowledge"
	"github.com/TBOHell/switchboard-workspace/internal/library"
	"github.com/TBOHell/switchboard-workspace/internal/sqlitestore"
)

// Synthetic recovery material travels on a private pipe, independently of
// the simulated removable media. No live keys, key files or agent access.
type trialRecoveryMaterial struct {
	Identity      string
	Inventory     []backup.Entry
	LinkedProject string
}

func trialDecrypt(key *age.X25519Identity) func(io.Reader) (io.Reader, error) {
	return func(src io.Reader) (io.Reader, error) { return age.Decrypt(src, key) }
}

// Use the same owner actions as the lab. Both assets stay owned by p.
func trialOrganize(t *testing.T, ctx context.Context, s Sessions, imp *intake, dir string, pool *sqlitestore.Store, first, second importPlan) string {
	t.Helper()
	principal := fmt.Sprintf("uid:%d", os.Getuid())
	choices, _, err := imp.managedChoices(principal, dir, "p")
	requireReferenceOK(t, err)
	if len(choices) != 2 {
		t.Fatal("unexpected source coverage")
	}
	for _, op := range []struct {
		action string
		item   labGroup
	}{
		{"new-project", labGroup{Name: "Cooling"}},
		{"organize", labGroup{"project", "Cooling", fmt.Sprintf("%x", first.Asset)}},
		{"organize", labGroup{"tag", "Thermal", fmt.Sprintf("%x", second.Asset)}},
	} {
		raw, err := json.Marshal(op.item)
		requireReferenceOK(t, err)
		_, err = labOrganize(dir, choices, op.action, string(raw))
		requireReferenceOK(t, err)
	}
	views, err := labOrganize(dir, choices, "views", "")
	requireReferenceOK(t, err)
	project := views.Projects["Cooling"]
	if !strings.HasPrefix(project, "lab-") || len(views.Links) != 2 {
		t.Fatal("missing original project links")
	}
	requireReferenceOK(t, pool.UpgradeConcepts(ctx))
	owner, prompt, err := prepareRead(principal, dir, "p", fmt.Sprintf("%x", second.Asset), imp.registry, imp)
	requireReferenceOK(t, err)
	defer owner.Revoke()
	requireReferenceOK(t, owner.Approve(ctx, prompt))
	ref, session, _, err := owner.Resolve(ctx, owner.project, owner.asset)
	requireReferenceOK(t, err)
	access := boundRead{owner.Resolve, owner.project, owner.asset, owner.resource, session.SessionID}
	rev, data, err := s.currentText(ctx, imp.registry, ref, access, nil)
	requireReferenceOK(t, err)
	requireReferenceOK(t, saveSummary(dir, rev, knowledge.DescribeText(data)))
	summaries := imp.summaryList(dir, "p", choices, nil)
	raw, err := json.Marshal(summaryChange{Token: summaries.Tokens[fmt.Sprintf("%x", second.Asset)], Action: "edit", Text: "These notes cover cooling."})
	requireReferenceOK(t, err)
	requireReferenceOK(t, summaries.change(dir, string(raw)))
	// Simulate a crash after the intent but before a replacement is saved.
	// The owner's subsequent choice must survive encrypted recovery too.
	id := fmt.Sprintf("%x", second.Asset)
	token := imp.summaryList(dir, "p", choices, nil).Tokens[id]
	log, err := journal.Open(filepath.Join(filepath.Dir(dir), "private", "summaries.jsonl"))
	requireReferenceOK(t, err)
	next, err := json.Marshal(summaryChange{Token: token, Action: "edit", Text: "Unfinished edit."})
	requireReferenceOK(t, err)
	_, _, err = log.Begin("summary-change/"+token, journal.Digest(next))
	requireReferenceOK(t, err)
	interrupted := imp.summaryList(dir, "p", choices, nil)
	if interrupted.Issues[id] != "interrupted" || interrupted.Descriptions[id] != "" {
		t.Fatal("expected interrupted summary")
	}
	keep, err := json.Marshal(summaryChange{Token: token, Action: "keep-previous"})
	requireReferenceOK(t, err)
	requireReferenceOK(t, interrupted.change(dir, string(keep)))
	var reader conceptReader
	idx, err := reader.load(ctx, s, owner)
	requireReferenceOK(t, err)
	action := memoryAction{owner: owner, index: idx, decision: "remember"}
	_, err = action.run(ctx, s, pool)
	requireReferenceOK(t, err)
	for _, decision := range []string{"accepted", "rejected"} {
		action.decision = "inspect"
		saved, err := action.run(ctx, s, pool)
		requireReferenceOK(t, err)
		if len(saved.links) != 1 {
			t.Fatal("expected one trial suggestion")
		}
		action.set, action.link, action.decision = saved.id, saved.links[0], decision
		_, err = action.run(ctx, s, pool)
		requireReferenceOK(t, err)
	}
	return project
}

// The rehearsal has a single quiescent writer. Do not infer that snapshotting
// the database alone can coordinate a live multi-file backup.
func trialRecoveryBundle(t *testing.T, driver, base, dir string, pool *sqlitestore.Store, p, second importPlan, project string) {
	t.Helper()
	snap, err := pool.Snapshot(context.Background(), base)
	requireReferenceOK(t, err)
	bundle := filepath.Join(t.TempDir(), "recovery.age")
	decision := filepath.Join(base, "decision.md")
	requireReferenceOK(t, os.WriteFile(decision, []byte("Keep stable identities across edits."), 0600))
	inputs := []backup.Input{
		{SourcePath: filepath.Join(base, "private", "summaries.jsonl"), ArchivePath: "private/summaries.jsonl"},
		{SourcePath: snap, ArchivePath: "catalog.db"},
		{SourcePath: filepath.Join(base, "private", "import.jsonl"), ArchivePath: "private/import.jsonl"},
		{SourcePath: filepath.Join(dir, p.Project, "project.json"), ArchivePath: "projects/" + p.Project + "/project.json"},
		{SourcePath: p.Destination, ArchivePath: "Library/" + p.Location.RelativePath},
		{SourcePath: second.Destination, ArchivePath: "Library/" + second.Location.RelativePath},
		{SourcePath: decision, ArchivePath: "knowledge/decision.md"},
		{SourcePath: filepath.Join(dir, project, "project.json"), ArchivePath: "projects/" + project + "/project.json"},
		{SourcePath: filepath.Join(base, "private", "organization.jsonl"), ArchivePath: "private/organization.jsonl"},
	}
	var expected []backup.Entry
	var records int64
	for _, input := range inputs {
		data, err := os.ReadFile(input.SourcePath)
		requireReferenceOK(t, err)
		sum := sha256.Sum256(data)
		size := int64(len(data))
		switch input.ArchivePath {
		case "Library/" + p.Location.RelativePath:
			sum, size = p.SHA256, p.Size
		case "Library/" + second.Location.RelativePath:
			sum, size = second.SHA256, second.Size
		default:
			records += size
		}
		expected = append(expected, backup.Entry{Path: input.ArchivePath, Size: size, SHA256: fmt.Sprintf("%x", sum)})
	}
	// A consistent archive can still be incomplete. The independent inventory
	// must reject a missing project or journal before creating a snapshot.
	for i, input := range inputs {
		if input.ArchivePath != "private/summaries.jsonl" && input.ArchivePath != "private/organization.jsonl" && input.ArchivePath != "projects/"+project+"/project.json" {
			continue
		}
		partial := append([]backup.Input{}, inputs[:i]...)
		partial = append(partial, inputs[i+1:]...)
		dst := filepath.Join(base, "partial.age")
		if err := backup.SealChecked(dst, partial, expected, func(io.Writer) (io.WriteCloser, error) { t.Fatal("started incomplete archive"); return nil, nil }); err == nil {
			t.Fatal("accepted missing", input.ArchivePath)
		}
		if _, err := os.Lstat(dst); !os.IsNotExist(err) {
			t.Fatal("partial archive exists")
		}
	}
	key, err := age.GenerateX25519Identity()
	requireReferenceOK(t, err)
	recipient := key.Recipient()
	requireReferenceOK(t, backup.SealChecked(bundle, inputs, expected, func(dst io.Writer) (io.WriteCloser, error) {
		return age.Encrypt(dst, recipient)
	}))
	wrong, err := age.GenerateX25519Identity()
	requireReferenceOK(t, err)
	ciphertext, err := os.ReadFile(bundle)
	requireReferenceOK(t, err)
	altered := bytes.Clone(ciphertext)
	altered[len(altered)-1] ^= 1
	for _, test := range []struct {
		name string
		data []byte
		key  *age.X25519Identity
	}{
		{"wrong-key", ciphertext, wrong}, {"tampered", altered, key}, {"truncated", ciphertext[:len(ciphertext)-1], key}, {"trailing", append(bytes.Clone(ciphertext), 1), key},
	} {
		path := filepath.Join(base, test.name+".age")
		requireReferenceOK(t, os.WriteFile(path, test.data, 0600))
		dst := filepath.Join(base, test.name)
		if _, err := backup.UnsealChecked(path, dst, expected, trialDecrypt(test.key)); err == nil {
			t.Fatalf("accepted %s", test.name)
		}
		if _, err := os.Lstat(dst); !os.IsNotExist(err) {
			t.Fatalf("published %s", test.name)
		}
	}
	info, err := os.Stat(bundle)
	requireReferenceOK(t, err)
	t.Logf("Snapshot bytes: documents %d, catalog and records %d, optional history 0, encrypted archive %d", p.Size+second.Size, records, info.Size())
	raw, err := json.Marshal(trialRecoveryMaterial{key.String(), expected, project})
	requireReferenceOK(t, err)
	exe, err := os.Executable()
	requireReferenceOK(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestRecoveryReader$", "-test.v")
	cmd.Env = append(os.Environ(), "SB_TRIAL_RECOVERY="+bundle, "SB_TRIAL_DRIVER="+driver, "SB_TRIAL_ASSET="+identity.Text(p.Asset), "SB_TRIAL_SECOND="+identity.Text(second.Asset))
	cmd.Stdin = bytes.NewReader(raw)
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "verified independent recovery") {
		t.Fatalf("fresh process: %v %s", err, output)
	}
}

// Recovery uses a new directory and fresh runtime. Never follow absolute
// locations stored in an archive or confer access based on restored records.
func TestRecoveryReader(t *testing.T) {
	bundle := os.Getenv("SB_TRIAL_RECOVERY")
	if bundle == "" {
		t.Skip("started by trialRecoveryBundle")
	}
	driver := os.Getenv("SB_TRIAL_DRIVER")
	if len(sql.Drivers()) != 1 || sql.Drivers()[0] != driver {
		t.Fatal("unexpected trial driver")
	}
	base := t.TempDir()
	requireReferenceOK(t, os.Chmod(base, 0700))
	dest := filepath.Join(base, "recovered")
	var material trialRecoveryMaterial
	requireReferenceOK(t, json.NewDecoder(io.LimitReader(os.Stdin, 1<<20)).Decode(&material))
	keyMaterial, err := age.ParseX25519Identity(material.Identity)
	if err != nil {
		t.Fatal("invalid trial identity")
	}
	manifest, err := backup.UnsealChecked(bundle, dest, material.Inventory, trialDecrypt(keyMaterial))
	requireReferenceOK(t, err)
	if len(manifest.Files) != 9 {
		t.Fatal("incomplete recovery set")
	}
	if _, err = backup.UnsealChecked(bundle, dest, material.Inventory, trialDecrypt(keyMaterial)); err == nil {
		t.Fatal("restore replaced existing data")
	}
	ctx := context.Background()
	pool, err := sqlitestore.OpenExisting(ctx, driver, filepath.Join(dest, "catalog.db"), sqlitestore.Limits{Readers: 2, BusyTimeout: time.Second})
	requireReferenceOK(t, err)
	defer pool.Close()
	reg, err := library.OpenDurable(ctx, pool)
	requireReferenceOK(t, err)
	id := os.Getenv("SB_TRIAL_ASSET")
	jpath := filepath.Join(dest, "private", "import.jsonl")
	j, err := journal.Open(jpath)
	requireReferenceOK(t, err)
	decision, err := os.ReadFile(filepath.Join(dest, "knowledge", "decision.md"))
	requireReferenceOK(t, err)
	if string(decision) != "Keep stable identities across edits." {
		t.Fatal("decision lost")
	}
	second := os.Getenv("SB_TRIAL_SECOND")
	if second == id {
		t.Fatal("duplicate identity")
	}
	var choices []ownerAsset
	for _, item := range []struct{ id, name string }{{id, "notes.md"}, {second, "second.md"}} {
		id := item.id
		key := "managed/" + id
		receipt, ok, err := j.Lookup(key)
		if err != nil || !ok || receipt.State != "completed" {
			t.Fatal("missing completed receipt", err)
		}
		var rev library.Revision
		requireReferenceOK(t, json.Unmarshal(receipt.Result, &rev))
		if identity.Text(rev.Asset) != id || !identity.Valid(rev.Asset) || rev.Sequence != 1 {
			t.Fatal("invalid receipt identity")
		}
		loc := library.Location{RootID: "managed", RelativePath: filepath.Join(id, item.name)}
		if got, ok := reg.Current("p", loc); !ok || got != rev {
			t.Fatal("ledger and receipt disagree")
		}
		if _, ok := reg.Current(material.LinkedProject, loc); ok {
			t.Fatal("project link conferred ownership")
		}
		choices = append(choices, ownerAsset{ID: fmt.Sprintf("%x", rev.Asset), Root: loc.RootID, Path: loc.RelativePath})
		if _, ok := reg.Current("foreign", loc); ok {
			t.Fatal("foreign project association")
		}
		m, err := readManifest(filepath.Join(dest, "projects"), "p")
		requireReferenceOK(t, err)
		if len(m.Permissions.Assets) != 0 || len(m.Roots) != 1 || m.Roots[0].ID != loc.RootID || m.Roots[0].Mode != "managed" {
			t.Fatal("manifest mismatch")
		}
		intent, ok, err := j.Lookup(key + "/intent")
		var p importPlan
		if err != nil || !ok || intent.State != "completed" || json.Unmarshal(intent.Result, &p) != nil || p.digest() != receipt.RequestDigest || p.digest() != intent.RequestDigest || p.Project != "p" || p.Asset != rev.Asset || p.Location != loc {
			t.Fatal("intent mismatch")
		}
		data, err := os.ReadFile(filepath.Join(dest, "Library", loc.RelativePath))
		requireReferenceOK(t, err)
		if sum := sha256.Sum256(data); sum != p.SHA256 || sum != rev.Observation.SHA256 || int64(len(data)) != rev.Observation.Size {
			t.Fatal("source digest mismatch")
		}
		if id == second {
			idx, err := knowledge.Extract(ctx, "p", rev, data)
			requireReferenceOK(t, err)
			requireReferenceOK(t, pool.Read(ctx, func(c *sql.Conn) error {
				tx, err := c.BeginTx(ctx, nil)
				if err != nil {
					return err
				}
				defer tx.Rollback()
				saved, err := loadSet(ctx, tx, idx)
				if err != nil {
					return err
				}
				if len(saved.links) != 1 || saved.links[0].ordinal != 2 || saved.links[0].state != "rejected" {
					t.Fatal("review correction did not survive recovery")
				}
				return nil
			}))
		}
		if _, err = os.Lstat(jpath + ".lock"); !os.IsNotExist(err) {
			t.Fatal("recovery changed the journal directory")
		}
		// The archive records its original root. Recovery cannot redirect an old
		// receipt or carry forward a read grant to a different physical root.
		op := intake{registry: reg, log: j}
		op.target.ID = loc.RootID
		op.target.Path = filepath.Join(dest, "Library")
		if op.registered("p", rev) {
			t.Fatal("silently rebound restored location")
		}
	}
	dir := filepath.Join(dest, "projects")
	restored := intake{registry: reg}
	descriptions := restored.summaryList(dir, "p", choices, nil).Descriptions
	if len(descriptions) != 1 || descriptions[choices[1].ID] != "These notes cover cooling." || len(restored.summaryList(dir, "p", nil, nil).Descriptions) != 0 {
		t.Fatal("restored summary scope mismatch")
	}
	views, err := labOrganize(dir, choices, "views", "")
	requireReferenceOK(t, err)
	if views.Projects["Cooling"] != material.LinkedProject || len(views.Projects) != 2 || len(views.Tags) != 1 || views.Tags[0] != "Thermal" || len(views.Links) != 2 {
		t.Fatal("project coverage mismatch")
	}
	want := map[labGroup]bool{{"project", material.LinkedProject, choices[0].ID}: true, {"tag", "Thermal", choices[1].ID}: true}
	for _, link := range views.Links {
		if !want[link] {
			t.Fatal("misbound organization record")
		}
		delete(want, link)
	}
	hidden, err := labOrganize(dir, nil, "views", "")
	requireReferenceOK(t, err)
	if len(hidden.Links) != 0 || len(hidden.Tags) != 0 {
		t.Fatal("revealed links without authorized choices")
	}
	t.Log("verified independent recovery")
}
