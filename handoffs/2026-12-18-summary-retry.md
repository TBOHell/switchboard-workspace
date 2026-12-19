# Interrupted summary saves

Concept Lab now distinguishes a missing summary, interrupted creation, interrupted change and unreadable records. Retry summary requires another explicit one-time read. Keep previous records an owner decision to continue from the last completed wording and visibility without reading the file. It cannot recover unsaved text from a digest. An incomplete JSON line or invalid chain requires independent review and is left intact.

Changed internal/core/window_summary_linux_amd64_test.go, internal/core/window_linux_amd64_test.go, scripts/library-browser.py and scripts/lab-actions.py. tests/verify_browser.py and tests/verify_preview_restart.py simulate interruptions with disposable data. They cover retry, expiry, cancellation, hidden state, stale choices, interrupted recovery, restarts and damaged journal refusal. Updated and validated only the Concept Lab desktop shortcut to build/desktop-preview-fKm5zXyH.

Offline verification, rehearsal vet, binary vulnerability scan and both SQLite race trials passed. Extended internal/core/recovery_trial_linux_amd64_test.go after the race runs to test the recovery decision through encrypted backup. The rebuilt offline kit passed six import and recovery runs in network-isolated smoke mode. build/latitude-trials-summaries.tar.gz has SHA-256 7f1006e91beebca7c0de6af1f06baaed4f6f909d24b1ccbd290297841d133b60.

Next check the kit on the actual Latitude 7420 when available. Physical laptop performance and external media recovery remain unverified. No live data, destructive repair or published changes.
