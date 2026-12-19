//go:build rehearsal

package core

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TBOHell/switchboard-workspace/internal/healthipc"
	"github.com/TBOHell/switchboard-workspace/internal/identity"
	"github.com/TBOHell/switchboard-workspace/internal/knowledge"
	"github.com/TBOHell/switchboard-workspace/internal/projectrecords"
)

// Owner window rehearsal. Only the lab accepts a user-selected text source
// for one verified copy. Never accept caller identities, grants or SQL.
func TestWindowRehearsal(t *testing.T) {
	if os.Getenv("SB_WINDOW_REHEARSAL") != "1" {
		t.Skip("run scripts/rehearse-library.py")
	}
	s, r, _, _ := referenceFixture(t)
	r.Source.Declaration.RelativePath = "notes.md"
	ctx := context.Background()
	base := t.TempDir()

	const sample = "Switchboard project notes\nProgressive Knowledge Enrichment preserves source links.\nThe Latitude 7420 is the deployment target.\nKeep the originals and verify recovery."
	r.Root.Path = filepath.Join(base, "Sample documents")
	requireReferenceOK(t, os.Mkdir(r.Root.Path, 0700))
	files := map[string]string{"Sample notes": "notes.md", "V1 roadmap": "roadmap.md", "Foundational principles": "foundational-principles.md"}
	samples := map[string]string{}
	for title, name := range files {
		data := []byte(sample)
		if name != "notes.md" {
			dir := "implementation"
			if name == "foundational-principles.md" {
				dir = "vision"
			}
			var err error
			data, err = os.ReadFile(filepath.Join("../../docs", dir, name))
			requireReferenceOK(t, err)
		}
		samples[title] = string(data)
		requireReferenceOK(t, os.WriteFile(filepath.Join(r.Root.Path, name), data, 0600))
	}
	imp, destinations, memory := windowStore(t, s, r, base)
	reg := imp.registry
	principal := fmt.Sprintf("uid:%d", os.Getuid())
	var selection *importSelection
	var shown importPrompt
	var owner *OwnerRead
	var prompt ReadPrompt
	var query healthipc.ReferenceQuery
	var retrieve healthipc.RetrievalFunc
	var approved bool
	defer func() {
		if owner != nil {
			owner.Revoke()
		}
	}()
	type request struct{ Action, Literal string }
	type option struct{ Label, Accept, Reject string }
	type excerpt struct {
		Line int
		Text string
	}
	type reply struct {
		Answer        *labAnswer                  `json:",omitempty"`
		Selection     *knowledge.SelectionRequest `json:",omitempty"`
		Topics        map[string][]string         `json:",omitempty"`
		Topic         string                      `json:",omitempty"`
		SummaryIssues map[string]string           `json:",omitempty"`
		SummaryTokens map[string]string           `json:",omitempty"`
		Descriptions  map[string]string           `json:",omitempty"`
		Excerpts      []excerpt                   `json:",omitempty"`
		Views         *labViews                   `json:",omitempty"`
		Revision      uint64                      `json:",omitempty"`
		Links         []option                    `json:",omitempty"`
		Forget        string                      `json:",omitempty"`
		Storage       *windowStorage              `json:",omitempty"`
		State, Text   string
		Line          int
		Choices       map[string]string `json:",omitempty"`
		Review        bool              `json:",omitempty"`
		Confirmation  string            `json:",omitempty"`
	}
	beginRead := func(asset string) reply {
		var err error
		owner, prompt, err = prepareRead(principal, destinations, r.ProjectID, asset, reg, &imp)
		if err != nil {
			return reply{State: "denied"}
		}
		retrieve = s.OwnerRetrieval(reg, owner.Resolve, int(projectrecords.MaxRecordBytes))
		query = healthipc.ReferenceQuery{Project: r.ProjectID, Source: asset}
		return reply{State: "pending", Text: prompt.Session}
	}
	var reader conceptReader
	selections := map[[32]byte][]byte{}
	check := func() reply {
		if !approved {
			return reply{State: "denied"}
		}
		state := s.checkOwnerDocument(ctx, owner)
		if state != "current" {
			reader = conceptReader{}
			selections = map[[32]byte][]byte{}
			query.Inspect = nil
		}
		return reply{State: state}
	}
	var compare *OwnerRead
	var comparison ReadPrompt
	var finish func([]byte) reply
	var reviewSummary func(string) reply
	// Use the existing revision-bound summary history. Never expose a hidden
	// summary or bypass unfinished journal recovery from the reader.
	summaries := func(asset string) (summaryList, bool) {
		choices, _, err := imp.managedChoices(principal, destinations, r.ProjectID)
		if err != nil || !imp.windowImportReady(r.ProjectID, choices) {
			return summaryList{}, false
		}
		for _, choice := range choices {
			if choice.ID == asset {
				return imp.summaryList(destinations, r.ProjectID, []ownerAsset{choice}, samples), true
			}
		}
		return summaryList{}, false
	}
	defer func() {
		if compare != nil {
			compare.Revoke()
		}
	}()
	var edit editReview
	var nonce string
	var actions map[string]memoryAction
	kate := kateController{identify: kateVersion, start: startKate}
	handle := func(req request) reply {
		if req.Action != "confirm-kate" {
			kate.reset()
		}
		pendingMemory := actions
		actions = nil
		pendingReview := reviewSummary
		reviewSummary = nil
		pendingAnswer := finish
		finish = nil
		other, consent := compare, comparison
		compare, comparison = nil, ReadPrompt{}
		if other != nil {
			defer func() {
				if compare != other {
					other.Revoke()
				}
			}()
		}
		pending, token := edit, nonce
		edit, nonce = editReview{}, ""
		switch req.Action {
		case "switch":
			if selection != nil {
				selection.cancel()
				selection = nil
			}
			if owner != nil {
				owner.Revoke()
				owner = nil
			}
			shown = importPrompt{}
			prompt = ReadPrompt{}
			query = healthipc.ReferenceQuery{}
			retrieve = nil
			reader = conceptReader{}
			selections = map[[32]byte][]byte{}
			approved = false
			return reply{State: "empty"}
		case "choices":
			bundled := map[string]string{}
			for title := range samples {
				bundled[title] = files[title]
			}
			topics := map[string][]string{}
			for _, concept := range knowledge.Concepts() {
				topics[concept.Label] = concept.Aliases
			}
			return reply{State: "choices", Text: r.Root.Path, Choices: bundled, Descriptions: sampleDescriptions, Topics: topics}
		case "resolve-topic":
			if memory != nil {
				return reply{State: "topic", Topic: knowledge.ResolveTopic(req.Literal)}
			}
		case "browse":
			var search struct{ Sample, Field, Query string }
			if memory == nil || json.Unmarshal([]byte(req.Literal), &search) != nil || strings.TrimSpace(search.Query) == "" ||
				(search.Field != "Everything" && search.Field != "Topics" && search.Field != "Contents") {
				return reply{State: "denied"}
			}
			var text string
			result := reply{State: "searched"}
			if search.Sample != "" {
				data, ok := samples[search.Sample]
				if !ok || owner != nil {
					return reply{State: "denied"}
				}
				text = data
			} else {
				if !approved || owner == nil {
					return reply{State: "denied"}
				}
				ref, session, _, err := owner.Resolve(ctx, owner.project, owner.asset)
				if err != nil {
					return reply{State: "unavailable"}
				}
				access := boundRead{owner.Resolve, owner.project, owner.asset, owner.resource, session.SessionID}
				rev, data, err := s.currentText(ctx, reg, ref, access, nil)
				if err != nil {
					return reply{State: "unavailable"}
				}
				text = string(data)
				result.Revision = rev.Sequence
			}
			if search.Field != "Contents" {
				n, err := knowledge.TopicLine(ctx, text, search.Query)
				if err != nil {
					return reply{State: "unavailable"}
				}
				if n > 0 {
					result.Topic = knowledge.ResolveTopic(search.Query)
					result.Line = n
				}
			}
			// Keep the browser's Unicode case folding for literal matching.
			if search.Field != "Topics" {
				result.Text = text
			}
			return result
		case "sample":
			if data, ok := samples[req.Literal]; ok && memory != nil && owner == nil {
				return reply{State: "sample", Text: data}
			}
		case "views", "organize", "new-project":
			if memory == nil || owner != nil {
				return reply{State: "denied"}
			}
			choices, _, err := imp.managedChoices(principal, destinations, r.ProjectID)
			if err != nil {
				return reply{State: "denied"}
			}
			views, err := labOrganize(destinations, choices, req.Action, req.Literal)
			if err == nil {
				return reply{State: "views", Views: &views}
			}
		case "drop":
			if memory == nil || owner != nil {
				return reply{State: "denied"}
			}
			if selection != nil {
				selection.cancel()
				selection = nil
			}
			path := req.Literal
			name := filepath.Base(path)
			if !labName(name) || overlapsRoot(filepath.Dir(destinations), path) {
				return reply{State: "denied"}
			}
			for title, file := range files {
				if strings.EqualFold(title, name) || strings.EqualFold(file, name) {
					return reply{State: "duplicate"}
				}
			}
			choices, _, err := imp.managedChoices(principal, destinations, r.ProjectID)
			if err != nil || !imp.windowImportReady(r.ProjectID, choices) {
				return reply{State: "review"}
			}
			for _, asset := range choices {
				if strings.EqualFold(filepath.Base(asset.Path), name) {
					return reply{State: "duplicate"}
				}
			}
			op := imp
			op.source.Root.Path = filepath.Dir(path)
			op.source.Source.Declaration.RelativePath = name
			selection, shown, err = op.selectDeclaredImport(ctx, principal, destinations, path)
			if err != nil {
				return reply{State: "denied"}
			}
			return reply{State: "preview", Confirmation: shown.Digest, Text: fmt.Sprintf("Project P • %s • %d bytes\nCopy to Library/%s\nThe original stays in place.", name, shown.Bytes, selection.plan.Location.RelativePath)}
		case "preview":
			if owner != nil {
				return reply{State: "duplicate"}
			}
			if selection != nil {
				selection.cancel()
				selection = nil
			}
			name, ok := files[req.Literal]
			if !ok {
				return reply{State: "denied"}
			}
			choices, _, err := imp.managedChoices(principal, destinations, r.ProjectID)
			if err != nil {
				return reply{State: "denied"}
			}
			for _, asset := range choices {
				if filepath.Base(asset.Path) == name {
					return beginRead(asset.ID)
				}
			}
			if _, sample := samples[req.Literal]; !sample {
				return reply{State: "denied"}
			}
			if !imp.windowImportReady(r.ProjectID, choices) {
				return reply{State: "review"}
			}
			imp.source.Source.Declaration.RelativePath = name
			selection, shown, err = imp.selectDeclaredImport(ctx, fmt.Sprintf("uid:%d", os.Getuid()), destinations, filepath.Join(r.Root.Path, name))
			if err != nil {
				return reply{State: "denied"}
			}
			return reply{State: "preview", Confirmation: shown.Digest, Text: fmt.Sprintf("Project P • %s • %d bytes\nCopy to Library/%s\nThe original stays in place.", name, shown.Bytes, selection.plan.Location.RelativePath)}
		case "cancel":
			if selection != nil {
				selection.cancel()
				selection = nil
			}
			return reply{State: "cancelled"}
		case "import":
			if owner != nil {
				return reply{State: "duplicate"}
			}
			if selection == nil || req.Literal != shown.Digest {
				if selection != nil {
					selection.cancel()
				}
				return reply{State: "denied"}
			}

			rev, err := selection.confirm(ctx, shown, false)
			selection = nil
			if err != nil {
				return reply{State: "denied"}
			}
			return beginRead(fmt.Sprintf("%x", rev.Asset))
		case "saved":
			choices, _, err := imp.managedChoices(principal, destinations, r.ProjectID)
			if err != nil {
				return reply{State: "denied"}
			}
			saved := map[string]string{}
			for _, asset := range choices {
				name := filepath.Base(asset.Path)
				if memory != nil && labName(name) {
					known := false
					for _, f := range files {
						if name == f {
							known = true
						}
					}
					if !known {
						files[name] = name
					}
				}
				for title, name := range files {
					if filepath.Base(asset.Path) == name {
						saved[title] = asset.ID
					}
				}
			}
			if !imp.windowImportReady(r.ProjectID, choices) {
				return reply{State: "saved", Choices: saved, Review: true}
			}
			result := reply{State: "saved", Choices: saved, Storage: imp.windowStorage(r.ProjectID, choices)}
			if memory != nil && owner == nil {
				list := imp.summaryList(destinations, r.ProjectID, choices, samples)
				result.Descriptions, result.SummaryTokens, result.SummaryIssues = list.Descriptions, list.Tokens, list.Issues
			}
			return result
		case "change-description":
			if memory != nil && owner == nil && selection == nil {
				choices, _, err := imp.managedChoices(principal, destinations, r.ProjectID)
				if err == nil && imp.windowImportReady(r.ProjectID, choices) && imp.summaryList(destinations, r.ProjectID, choices, samples).change(destinations, req.Literal) == nil {
					return reply{State: "updated"}
				}
			}
		case "save-description":
			if memory != nil && approved && owner != nil {
				ref, session, _, err := owner.Resolve(ctx, owner.project, owner.asset)
				if err == nil {
					access := boundRead{owner.Resolve, owner.project, owner.asset, owner.resource, session.SessionID}
					rev, data, err := s.currentText(ctx, reg, ref, access, nil)
					if err == nil && saveSummary(destinations, rev, knowledge.DescribeText(data)) == nil {
						return reply{State: "described"}
					}
				}
				return reply{State: "unavailable"}
			}
		case "approve":
			if owner != nil && !approved && owner.Approve(ctx, prompt) == nil {
				approved = true
				return reply{State: "ready"}
			}
		case "revoke":
			if owner != nil {
				owner.Revoke()
				reader = conceptReader{}
				selections = map[[32]byte][]byte{}
				approved = false
				query = healthipc.ReferenceQuery{}
				return reply{State: "ended"}
			}
		case "prepare-kate":
			if approved && owner != nil && memory != nil {
				challenge, description, err := kate.prepare(ctx, s, owner)
				if err == nil {
					return reply{State: "kate", Confirmation: challenge, Text: description}
				}
				return reply{State: "unavailable"}
			}
		case "confirm-kate":
			if approved && owner != nil && memory != nil && kate.confirm(ctx, s, owner, req.Literal) == nil {
				return reply{State: "started"}
			}
		case "review-revision":
			if approved {
				e, err := s.reviewEdit(ctx, owner)
				id, idErr := identity.New()
				if err == nil && idErr == nil {
					edit, nonce = e, identity.Text(id)
					old := e.Previous
					query.Inspect = nil
					return reply{State: "revision", Confirmation: nonce, Text: fmt.Sprintf("%s\nRevision %d • %d bytes • SHA-256\n%x\nNew copy • %d bytes • SHA-256\n%x", old.Observation.Location.RelativePath, old.Sequence, old.Observation.Size, old.Observation.SHA256, e.Size, e.SHA256)}
				}
			}
		case "confirm-revision":
			if approved && token != "" && req.Literal == token && s.confirmEdit(ctx, owner, pending) == nil {
				reader = conceptReader{}
				selections = map[[32]byte][]byte{}
				approved = false
				query.Inspect = nil
				return reply{State: "registered"}
			}
		case "accept-summary":
			if pendingReview != nil && approved && memory != nil {
				return pendingReview(req.Literal)
			}
		case "finish-librarian":
			if pendingAnswer != nil && len(req.Literal) <= 64 {
				return pendingAnswer([]byte(req.Literal))
			}
		case "librarian":
			var input struct {
				Question, Session string
				Qwen              bool
			}
			if !approved || memory == nil || json.Unmarshal([]byte(req.Literal), &input) != nil || !validQuestion(input.Question) ||
				(input.Session != "") != (other != nil) || other != nil && (input.Question == "" || consent.Session != input.Session || other.Approve(ctx, consent) != nil) {
				return reply{State: "denied"}
			}
			a, err := reader.load(ctx, s, owner)
			if err != nil {
				return reply{State: "unavailable"}
			}
			var second conceptReader
			var b *knowledge.Index
			l := &labSelection{scope: selectionScope(a)}
			if input.Qwen {
				l.cache = selections
			}
			if other != nil {
				b, err = second.load(ctx, s, other)
				if err != nil {
					return reply{State: "unavailable"}
				}
				l.scope += selectionScope(b)
			}
			current := func() bool {
				fresh, err := reader.load(ctx, s, owner)
				if err != nil || fresh.Revision != a.Revision {
					return false
				}
				if b == nil {
					return true
				}
				fresh, err = second.load(ctx, s, other)
				return err == nil && fresh.Revision == b.Revision
			}
			var data []byte
			if input.Question == "" {
				ref, session, _, err := owner.Resolve(ctx, owner.project, owner.asset)
				if err != nil {
					return reply{State: "unavailable"}
				}
				access := boundRead{owner.Resolve, owner.project, owner.asset, owner.resource, session.SessionID}
				rev, raw, err := s.currentText(ctx, reg, ref, access, nil)
				if err != nil || rev != a.Revision {
					return reply{State: "unavailable"}
				}
				data = raw
			}
			answer := func(raw []byte) reply {
				if !current() {
					return reply{State: "unavailable"}
				}
				l.raw = raw
				out := &labAnswer{}
				out.describe(a, b)
				if input.Question != "" {
					out.ask(ctx, a, b, input.Question, l)
				} else if h, err := knowledge.PickHighlights(ctx, a.Revision, data, knowledge.LocalSelector{Runtime: l}); err == nil {
					if h.SelectedByModel {
						l.selected()
					}
					for _, e := range h.Sentences {
						out.cite(e, false)
					}
				}
				out.Method = l.method
				if out.Method == "" {
					out.Method = "Source order"
					if input.Question != "" {
						out.Method = "Topic and keyword matches"
					}
				}
				result := reply{State: "answer", Answer: out}
				if input.Question != "" || len(out.Quotes) != 2 || (input.Qwen && l.request != nil && raw == nil && l.method == "") {
					return result
				}
				asset := fmt.Sprintf("%x", a.Revision.Asset)
				list, ok := summaries(asset)
				if !ok || !list.reviewable(asset) {
					return result
				}
				id, err := identity.New()
				if err != nil {
					return result
				}
				result.Confirmation = identity.Text(id)
				result.Text = list.Descriptions[asset]
				previous := list.Tokens[asset]
				reviewSummary = func(literal string) reply {
					var accepted struct{ Confirmation, Text string }
					if json.Unmarshal([]byte(literal), &accepted) != nil || accepted.Confirmation != result.Confirmation ||
						!validSummary(accepted.Text) || accepted.Text == result.Text {
						return reply{State: "denied"}
					}
					fresh, ok := summaries(asset)
					if !ok || !fresh.reviewable(asset) || fresh.Tokens[asset] != previous || !current() {
						return reply{State: "unavailable"}
					}
					var err error
					if previous == "" {
						err = saveSummary(destinations, a.Revision, accepted.Text)
					} else {
						change, _ := json.Marshal(summaryChange{Token: previous, Action: "edit", Text: accepted.Text})
						err = fresh.change(destinations, string(change))
					}
					if err != nil {
						return reply{State: "unavailable"}
					}
					return reply{State: "updated"}
				}
				return result
			}
			result := answer(nil)
			if input.Qwen && l.request != nil && l.method == "" {
				finish = answer
				compare = other
				return reply{State: "selection", Selection: l.request}
			}
			return result
		case "read-document":
			if approved {
				ref, session, _, err := owner.Resolve(ctx, owner.project, owner.asset)
				if err == nil {
					access := boundRead{owner.Resolve, owner.project, owner.asset, owner.resource, session.SessionID}
					rev, data, err := s.currentText(ctx, reg, ref, access, nil)
					if err == nil {
						result := reply{State: "document", Text: string(data), Revision: rev.Sequence}
						if highlights, err := knowledge.PickHighlights(ctx, rev, data, nil); err == nil {
							for _, quote := range highlights.Sentences {
								result.Excerpts = append(result.Excerpts, excerpt{quote.Line, quote.Text})
							}
						}
						return result
					}
				}
				return reply{State: "unavailable"}
			}
		case "check":
			return check()
		case "memory":
			if !approved || memory == nil {
				return reply{State: "denied"}
			}
			idx, err := reader.load(ctx, s, owner)
			if err != nil {
				return reply{State: "unavailable"}
			}
			a := memoryAction{owner: owner, index: idx, decision: "inspect"}
			saved, err := a.run(ctx, s, memory)
			if err != nil {
				return reply{State: "unavailable"}
			}
			a.set = saved.id
			actions = make(map[string]memoryAction)
			token := func(decision string, l savedLink) string {
				id, err := identity.New()
				if err != nil {
					return ""
				}
				copy := a
				copy.link, copy.decision = l, decision
				key := identity.Text(id)
				actions[key] = copy
				return key
			}
			if !identity.Valid(saved.id) {
				if idx.Skipped || len(idx.Search("")) == 0 {
					return reply{State: "no-concepts"}
				}
				return reply{State: "remember", Confirmation: token("remember", savedLink{}), Text: fmt.Sprintf("Project P • %s • revision %d\n%d matching lines", filepath.Base(prompt.RelativePath), idx.Revision.Sequence, len(idx.Search("")))}
			}
			result := reply{State: "remembered", Forget: token("forget", savedLink{})}
			events := 0
			for _, l := range saved.links {
				events += l.ordinal
				item := option{Label: fmt.Sprintf("Line %d • %s + %s • %s", l.line, knowledge.Label(l.first), knowledge.Label(l.second), l.state)}
				if l.state != "accepted" {
					item.Accept = token("accepted", l)
				}
				if l.state != "rejected" {
					item.Reject = token("rejected", l)
				}
				result.Links = append(result.Links, item)
			}
			result.Text = fmt.Sprintf("%s • revision %d\n%d matching lines, %d links, %d review events", filepath.Base(prompt.RelativePath), idx.Revision.Sequence, len(idx.Search("")), len(saved.links), events)
			return result
		case "confirm-memory":
			if a, ok := pendingMemory[req.Literal]; ok && approved && a.owner == owner {
				if _, err := a.run(ctx, s, memory); err == nil {
					return reply{State: "recorded", Text: a.decision}
				}
				return reply{State: "unavailable"}
			}
		case "prepare-comparison":
			if !approved || check().State != "current" {
				return reply{State: "denied"}
			}
			choices, _, err := imp.managedChoices(principal, destinations, r.ProjectID)
			if err != nil {
				return reply{State: "denied"}
			}
			for _, choice := range choices {
				if filepath.Base(choice.Path) == files[req.Literal] && choice.ID != prompt.Asset {
					compare, comparison, err = prepareRead(principal, destinations, r.ProjectID, choice.ID, reg, &imp)
					if err == nil {
						return reply{State: "comparison", Confirmation: comparison.Session}
					}
				}
			}
		case "compare":
			if !approved || other == nil || consent.Session != req.Literal || other.Approve(ctx, consent) != nil {
				return reply{State: "denied"}
			}
			a, err := reader.load(ctx, s, owner)
			if err != nil {
				return reply{State: "unavailable"}
			}
			var second conceptReader
			b, err := second.load(ctx, s, other)
			if err != nil {
				return reply{State: "unavailable"}
			}
			links := knowledge.Shared(a, b)
			var report []string
			for _, link := range links {
				report = append(report, fmt.Sprintf("%s  ·  lines %d and %d", knowledge.Label(link.Concept), link.Left.Line, link.Right.Line))
			}
			if check().State != "current" || s.checkOwnerDocument(ctx, other) != "current" {
				return reply{State: "unavailable"}
			}
			if len(links) == 0 {
				return reply{State: "no-concepts"}
			}
			if a.Skipped || b.Skipped {
				report = append(report, "Partial scan")
			}
			return reply{State: "shared", Text: strings.Join(report, "\n")}
		case "concepts", "evidence":
			if !approved {
				return reply{State: "denied"}
			}
			query.Inspect = nil
			idx, err := reader.load(ctx, s, owner)
			if err != nil {
				state := check()
				if state.State == "current" {
					return reply{State: "unavailable"}
				}
				return state
			}
			if req.Action == "concepts" {
				counts := map[knowledge.ID]int{}
				for _, e := range idx.Search("") {
					for _, id := range e.Mentions {
						counts[id]++
					}
				}
				var lines []string
				for _, concept := range knowledge.Concepts() {
					if n := counts[concept.ID]; n > 0 {
						lines = append(lines, fmt.Sprintf("%s  ·  %d", concept.Label, n))
					}
				}
				if idx.Skipped {
					lines = append(lines, "Partial scan. Some lines exceeded the preview limits.")
				}
				if len(lines) == 0 {
					return reply{State: "no-concepts"}
				}
				if state := check(); state.State != "current" {
					return state
				}
				return reply{State: "concepts", Text: strings.Join(lines, "\n")}
			}
			if strings.TrimSpace(req.Literal) == "" {
				return reply{State: "no-concepts"}
			}
			picked, err := idx.Select(ctx, req.Literal, nil)
			if err != nil {
				return reply{State: "no-concepts"}
			}
			e := picked.Evidence
			if reader.verify(ctx, s, e) != nil {
				return reply{State: "unavailable"}
			}
			var names []string
			for _, id := range e.Mentions {
				names = append(names, knowledge.Label(id))
			}
			return reply{State: "evidence", Line: e.Line, Text: fmt.Sprintf("Revision %d  ·  %s\n\n%s", e.Revision.Sequence, strings.Join(names, "  +  "), e.Text)}
		case "find":
			if approved {
				query.Literal = req.Literal
				query.Inspect = nil
				res, err := retrieve(ctx, query)
				if err != nil {
					if state := check(); state.State != "current" {
						return state
					}
					return reply{State: "invalid"}
				}
				if res.Match == nil {
					return reply{State: "miss"}
				}
				query.Inspect = res.Match
				return reply{State: "found", Line: res.Match.Line, Text: res.Match.SHA256}
			}
		case "open":
			if approved && query.Inspect != nil {
				res, err := retrieve(ctx, query)
				if err == nil {
					return reply{State: "opened", Line: res.Match.Line, Text: res.Excerpt}
				}
				query.Inspect = nil
				if state := check(); state.State != "current" {
					return state
				}
			}
		}
		return reply{State: "denied"}
	}
	dec := json.NewDecoder(os.Stdin)
	dec.DisallowUnknownFields()
	enc := json.NewEncoder(os.Stdout)
	for {
		var req request
		if err := dec.Decode(&req); err != nil || req.Action == "quit" {
			return
		}
		requireReferenceOK(t, enc.Encode(handle(req)))
	}
}
