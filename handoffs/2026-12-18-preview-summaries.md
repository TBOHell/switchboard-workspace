# One-sentence Library previews

Concept Lab shows a one-sentence Librarian description for the selected file. The three included examples use written descriptions for bundled content and matching registered digests. User imports and new notes use a local rule that extracts short headings or ranks terms from the first 256 lines. A short file can lack useful topics. No model runs.

The confirmation includes a one-time read of the managed copy and retention of owner-visible metadata. The browser ends the read before returning to Saved. Existing unmatched files offer Create summary on explicit consent. Selecting a row uses cached metadata and does not open the document. The private summaries.jsonl journal binds descriptions to asset, revision and digest. Registration of a different revision hides the old description. An unregistered external change cannot be detected from selection alone. Summaries can reveal sensitive terms and the lab journal retains earlier entries. No live data or deployment migration.

Implementation touches internal/knowledge/description.go and its test, the Linux amd64 window, window_summary, window_recovery and recovery_trial tests in internal/core, scripts/library-browser.py, scripts/lab-actions.py, tests/verify_browser.py and tests/verify_preview_restart.py. The synthetic encrypted recovery drill includes the summary journal and rejects an omitted journal.

Packaged restart and consent tests passed with networking disabled. GUI tests with disposable homes covered single selection, a synthetic drop, read expiry and manual creation after revision change. Inspected the saved roadmap at 1100 × 695 and 800 × 530. Knowledge race tests, rehearsal vet and the packaged binary vulnerability scan passed. Build is build/desktop-preview-KikwAEyB.

Next evaluate summary usefulness on varied test documents and decide how to support correcting and forgetting descriptions before production. Local model and Latitude performance remain open.

Both SQLite race trials passed with six import and recovery runs. An interrupted offline run passed on retry. The Concept Lab desktop shortcut was updated and validated.
