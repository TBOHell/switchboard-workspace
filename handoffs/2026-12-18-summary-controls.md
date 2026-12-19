# Summary corrections in Concept Lab

The selected saved file now has Edit and Hide beside Librarian. Restore summary brings back the latest wording. The owner can supply one line of up to 180 characters. Hidden text stays in local history and may be included in snapshots. These actions do not erase data. Only the preview metadata changes. Unregistered external edits remain undetectable from selection alone.

internal/core/window_summary_linux_amd64_test.go and window_linux_amd64_test.go in the same directory implement revision-specific correction records, visible-only replies and stale action refusal. Completed changes are chained in the existing private summary journal. Invalid or interrupted chains suppress the affected preview pending independent review. scripts/library-browser.py and scripts/lab-actions.py expose the controls and an independently scrolling details panel.

tests/verify_preview_restart.py and tests/verify_browser.py exercised restart, stale tokens, invalid input, cancellation, correction, hiding, restoring, source integrity, access expiry and compact scrolling using synthetic files. Inspected 1100 × 695 and 800 × 530 layouts. internal/core/recovery_trial_linux_amd64_test.go verifies the edited summary after encrypted recovery. Both race-enabled driver trials passed across six recovery runs.

Build is build/desktop-preview-ulNz6wtg. Outstanding work includes explaining unavailable summaries after interrupted writes and checking physical Latitude scaling. Permanent erasure and backup retention decisions remain open. No live data used.

Offline verification, rehearsal vet and the binary vulnerability scan passed. Updated and validated the Concept Lab desktop shortcut only.
