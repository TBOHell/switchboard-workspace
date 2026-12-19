# Topic search, evidence navigation and local adapter trial

Task branch impl/cycle-0-integrated-foundations. The validated Concept Lab shortcut points to build/desktop-preview-RiTIN83Y. Reopen the lab to use these changes. Keep the separate classic installation intact.

## Scope

- C2.2 and C2.5. internal/knowledge/topic.go and internal/core/window_linux_amd64_test.go implement explicit alias lookup across authorized saved documents and bundled samples. Topics returns a canonical topic and the first supporting line without document bytes. Everything includes exact names, tags, projects, visible summaries, literal content and whole-query aliases. Contents retains the browser's Unicode case folding. Everything and Contents still transfer document text to the local browser during an authorized scan.
- scripts/lab-actions.py and scripts/library-browser.py add the topic menu and summary filter, project and tag scoping, a line link and a matching context action. The link opens a fresh reader and checks the revision before highlighting. Results are transient. Returning to a query may need Enter again. Scans yield between documents, show progress and support cancellation. A single document can still block the UI. This is foreground search only.
- C2.3. internal/knowledge/adapter.go provides an optional selection interface for passage and two-sentence extraction. The trial accepts bounded candidate indexes, preserves source coordinates in Core and never starts a runtime. Source text and questions can contain sensitive data. A real connector requires independent authorization, transport and isolation checks, cancellation enforcement and hardware evaluation.

## Evidence

internal/knowledge/topic_test.go and adapter_test.go cover aliases, boundaries, cancellation, malformed responses, hostile text, mutation attempts and two simulated model choices. tests/verify_browser.py and tests/verify_preview_restart.py exercise saved and bundled line links, summary visibility, tag scope, no reads for summary search, cancellation between reads, expiry, stale files and denial. Verified using temporary homes only. Rehearsal vet, knowledge race tests, offline verification, document validation and the preview binary vulnerability scan passed.

The new build/latitude-trials-topics.tar.gz has SHA-256 e162f0d6ec888824e9df0129e5a893f498b8ef9707ef0981ab9bdcbb31fd0a04. Network-isolated smoke checks passed with both simulated adapter tests and six encrypted recovery runs. No physical Latitude performance, real model quality, external media or native editor claim follows.

## Next decision

[ADR-0050](../decisions/accepted/ADR-0050-concept-lab-kate.md) proposes a separate native Kate action under explicit one-time confirmation. The proposal index, open questions and decision register record pending status. ADR-0042 excludes native launch. Await owner decision before implementation. If accepted, start with a recording adapter and disposable documents. Double-click remains the internal read-only reader. Full Cycle 1 and Cycle 2 acceptance remains open.
