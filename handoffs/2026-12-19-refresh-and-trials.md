# Revision refresh and target trials

Branch impl/cycle-0-integrated-foundations. The new local build is build/desktop-preview-5D7SAWor/start --concept-lab. The existing launcher is unchanged.

## Revision refresh

internal/core/window_summary_linux_amd64_test.go checks exclusive registration history for prior saved or bundled summaries when a new revision has no summary. scripts/library-browser.py and scripts/lab-actions.py show the stale status and a separate Refresh summary action. Registration ends access. Refresh asks for a fresh read, verifies current bytes, saves deterministic wording under the new revision and closes access. Earlier text and controls stay out of the current listing. Search, excerpts and concept inspection already read current evidence on demand. Remembering links still needs separate review. No background grants or inference.

tests/verify_preview_restart.py and tests/verify_browser.py passed offline with synthetic data, including cancellation, another edit before saving, expired access and restart. Rehearsal vet, model_trial vet, git diff --check and scripts/verify-offline.sh passed. The restricted environment blocked socket setup so the offline suite ran outside it in a network namespace. No C compiler for race tests or govulncheck on PATH.

## Local model evidence still needed

internal/knowledge/latitude_linux_test.go is an optional cold-process selector trial. Build with go test -c -trimpath -tags model_trial -o build/selection-trial ./internal/knowledge. The local build is build/selection-trial-5D7SAWor. Synthetic scoring, isolated process transport and adapter fault tests passed. The target test refused this Galileo host as intended.

On the Latitude, identify and verify an approved local runtime, model and executable adapter first. Record versions, hashes, prompt, CPU settings and host inventory. Run the binary with -test.v -test.run '^TestLatitudeSelection$' -selection-adapter /absolute/path/to/adapter. The executable must accept one SelectionRequest JSON object on stdin and return only a JSON array of zero-based indexes on stdout. It needs absolute local model paths and gets a temporary HOME. The network namespace does not isolate the host filesystem. Only run trusted code. The trial checks three passage choices and one highlight pair with elapsed time, CPU and peak RSS. Still measure sustained use, thermals, battery, concurrent responsiveness and broader evidence quality separately. No real model result or runtime selection.

## Physical recovery still needed

build/latitude-trials-topics/run.sh --smoke passed via Bash in a network namespace using /var/tmp on the internal SSD. Six encrypted synthetic recoveries across two SQLite drivers included wrong-key, altered, truncated and trailing-data rejection. No external device was visible. The smoke kit uses temporary directories and disposable keys. It cannot establish independent custody or physical coverage.

Follow ADR-0048. Obtain owner binding for the intended encrypted SSD, verify identity and capacity and test absent and swapped media before writing. Use a separate recovery reader with independently available key and authenticated inventory, an isolated empty restore destination and the original machine unavailable. Confirm interrupted writes do not replace a valid snapshot. Compare all restored files, journals, revisions, relationships and summary visibility to the inventory. Keep secrets out of arguments and logs. No live protection claimed.
