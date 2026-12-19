//go:build rehearsal || sqlite_trial

package core

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/TBOHell/switchboard-workspace/internal/journal"
	"github.com/TBOHell/switchboard-workspace/internal/library"
)

var sampleDescriptions = map[string]string{
	"V1 roadmap":              "This roadmap lays out how Switchboard will progress from a local library to a working AI Librarian on the Latitude 7420.",
	"Sample notes":            "These project notes cover source links, the Latitude 7420 and recovery of original files.",
	"Foundational principles": "This guide explains how Switchboard should preserve knowledge, protect access and use local AI.",
}

func summaryKey(rev library.Revision) string {
	return fmt.Sprintf("summary/v1/%x/%d/%x", rev.Asset, rev.Sequence, rev.Observation.SHA256)
}

func saveSummary(dir string, rev library.Revision, sentence string) error {
	j, err := journal.Open(filepath.Join(filepath.Dir(dir), "private", "summaries.jsonl"))
	if err != nil {
		return err
	}
	raw, _ := json.Marshal(sentence)
	key := summaryKey(rev)
	rec, _, err := j.Begin(key, journal.Digest(raw))
	if err != nil {
		return err
	}
	if rec.State == "completed" {
		return nil
	}
	_, err = j.Complete(key, raw)
	return err
}

type summaryChange struct{ Token, Action, Text string }

func validSummary(s string) bool {
	return s != "" && s == strings.TrimSpace(s) && utf8.RuneCountInString(s) <= 180 && strings.IndexFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) < 0
}

// A pending change stores only a digest. Recovery explicitly keeps the last
// completed state, including its visibility, without rewriting the journal.
func recoveryMarker(token, digest string) (string, []byte) {
	raw, _ := json.Marshal("keep-previous/" + token + "/" + digest)
	return "summary-recovery/" + token, raw
}

// Each edit is bound to the registered revision and the preceding state.
// A hidden description is absent from replies. Restore reuses the last edit.
func summaryState(records map[string]journal.Record, key, sentence string) (string, string, bool, string) {
	hidden := false
	for n := 0; n <= len(records); n++ {
		token := journal.Digest([]byte(fmt.Sprintf("%s/%d/%t/%s", key, n, hidden, sentence)))
		rec, ok := records["summary-change/"+token]
		if !ok {
			return sentence, token, hidden, ""
		}
		if rec.State == "pending" {
			markerKey, raw := recoveryMarker(token, rec.RequestDigest)
			marker, found := records[markerKey]
			if !found || marker.State == "pending" && marker.RequestDigest == journal.Digest(raw) {
				return "", token, hidden, "interrupted"
			}
			if marker.State != "completed" || marker.RequestDigest != journal.Digest(raw) || string(marker.Result) != string(raw) {
				break
			}
			continue
		}
		var change summaryChange
		if rec.State != "completed" || rec.RequestDigest != journal.Digest(rec.Result) || json.Unmarshal(rec.Result, &change) != nil || change.Token != token {
			break
		}
		switch {
		case change.Action == "edit" && !hidden && validSummary(change.Text):
			sentence = change.Text
		case change.Action == "hide" && !hidden && change.Text == "":
			hidden = true
		case change.Action == "restore" && hidden && change.Text == "":
			hidden = false
		default:
			return "", "", false, "unavailable"
		}
	}
	return "", "", false, "unavailable"
}

type summaryList struct {
	Descriptions map[string]string
	Tokens       map[string]string
	Issues       map[string]string
	recovery     map[string]string
}

// Only discoverable registered revisions qualify. No document bytes are read.
func (i intake) summaryList(dir, project string, choices []ownerAsset, samples map[string]string) summaryList {
	out := summaryList{Descriptions: map[string]string{}, Tokens: map[string]string{}, Issues: map[string]string{}, recovery: map[string]string{}}
	for _, a := range choices {
		out.Issues[a.ID] = "unavailable"
	}
	j, err := journal.Open(filepath.Join(filepath.Dir(dir), "private", "summaries.jsonl"))
	if err != nil {
		return out
	}
	records, err := j.Snapshot()
	if err != nil {
		return out
	}
	bundled := map[[32]byte]string{}
	for title, body := range samples {
		bundled[sha256.Sum256([]byte(body))] = sampleDescriptions[title]
	}
	for _, a := range choices {
		rev, ok := i.registry.Current(project, library.Location{RootID: a.Root, RelativePath: a.Path})
		if !ok || fmt.Sprintf("%x", rev.Asset) != a.ID {
			continue
		}
		key := summaryKey(rev)
		sentence := bundled[rev.Observation.SHA256]
		if sentence == "" {
			rec, found := records[key]
			if !found {
				delete(out.Issues, a.ID)
				// Display only a status. Never reuse earlier wording or edit tokens.
				if rev.Sequence > 1 {
					for _, prior := range i.registry.ExclusiveHistory(project, rev.Observation.Location) {
						if prior.Asset != rev.Asset || prior.Sequence >= rev.Sequence {
							continue
						}
						if bundled[prior.Observation.SHA256] != "" || records[summaryKey(prior)].State == "completed" {
							out.Issues[a.ID] = "stale"
							break
						}
					}
				}
				continue
			}
			if rec.State == "pending" {
				out.Issues[a.ID] = "unfinished"
				continue
			}
			if rec.State != "completed" || rec.RequestDigest != journal.Digest(rec.Result) || json.Unmarshal(rec.Result, &sentence) != nil || !validSummary(sentence) {
				continue
			}
		}
		sentence, token, hidden, issue := summaryState(records, key, sentence)
		if issue != "" {
			out.Issues[a.ID] = issue
			if issue == "interrupted" {
				out.Tokens[a.ID] = token
				out.recovery[token] = records["summary-change/"+token].RequestDigest
				if hidden {
					out.Issues[a.ID] = "interrupted-hidden"
				}
			}
			continue
		}
		delete(out.Issues, a.ID)
		out.Tokens[a.ID] = token
		if !hidden {
			out.Descriptions[a.ID] = sentence
		}
	}
	return out
}

func (list summaryList) change(dir, request string) error {
	var change summaryChange
	if json.Unmarshal([]byte(request), &change) != nil || change.Token == "" {
		return ErrNotAuthorized
	}
	for id, token := range list.Tokens {
		if token != change.Token {
			continue
		}
		if digest, ok := list.recovery[token]; ok {
			if change.Action != "keep-previous" || change.Text != "" {
				return ErrNotAuthorized
			}
			j, err := journal.Open(filepath.Join(filepath.Dir(dir), "private", "summaries.jsonl"))
			if err != nil {
				return err
			}
			key, raw := recoveryMarker(token, digest)
			if _, _, err = j.Begin(key, journal.Digest(raw)); err != nil {
				return err
			}
			_, err = j.Complete(key, raw)
			return err
		}
		_, visible := list.Descriptions[id]
		if !(visible && change.Action == "edit" && validSummary(change.Text) ||
			visible && change.Action == "hide" && change.Text == "" ||
			!visible && change.Action == "restore" && change.Text == "") {
			return ErrNotAuthorized
		}
		j, err := journal.Open(filepath.Join(filepath.Dir(dir), "private", "summaries.jsonl"))
		if err != nil {
			return err
		}
		raw, _ := json.Marshal(change)
		key := "summary-change/" + token
		if _, fresh, err := j.Begin(key, journal.Digest(raw)); err != nil || !fresh {
			return ErrNotAuthorized
		}
		_, err = j.Complete(key, raw)
		return err
	}
	return ErrNotAuthorized
}
