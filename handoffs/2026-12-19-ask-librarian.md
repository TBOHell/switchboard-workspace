# Ask Librarian in the disposable Concept Lab

Branch `impl/cycle-0-integrated-foundations`. Use synthetic data only. No installed launcher, live library, production runtime, schema, or persistent permission changes.

## Try it

Build with `bash scripts/build-library-preview.sh`. Keep the kit under build beside the [verified trial](2026-12-19-qwen-trial.md) directory. Run the new kit's `start --concept-lab` in a disposable desktop home. Save bundled Sample notes and V1 roadmap. Open saved Sample notes and choose **Ask Librarian**. Leave the question empty for two highlights or ask “What is the Latitude target?” with V1 roadmap as the second source. Click a document title in the result to inspect the cited line. Enable the Qwen checkbox and approve the prompt to try local selection.

## Changes and limits

- internal/core/window_linux_amd64_test.go and librarian_linux_amd64_test.go implement a single pending selection, two independent reads, revision rechecks, numeric validation through knowledge.LocalSelector and a bounded reader-session cache. The request fingerprint includes revision identities and digests. Any intervening command discards pending results. The second read ends on completion or cancellation. Opening a second citation starts a new reader session.
- scripts/library-browser.py and lab-actions.py add the dialog, consent, cancellation and source navigation. Existing concept aliases bound question coverage. Results use up to four matching passages or two of up to sixteen sentences. Qwen selects the leading passage. The other source contributes its first matching passage. Shared mentions and suggested tags use deterministic evidence. Review and persistence remain separate owner actions. No general chat, background inference, or automatic classification writes.
- scripts/build-library-preview.sh packages scripts/lab-selector.py and qwen-trial.py. The GUI launches Bubblewrap on demand with namespace isolation, library and interpreter mounts and read-only trial inputs. Missing or failed selection falls back to deterministic results. Prompt transport now uses a Linux anonymous memory file. The pinned CLI strips a trailing newline so the adapter supplies an extra one. The earlier trial's argv note is historical. Running the standalone scoring adapter still lacks the GUI's filesystem isolation.
- tests/verify_preview_restart.py checks refusal before approval, malformed choices, replay, cache lifetime and mutation of either source during selection. tests/verify_browser.py exercises the dialog with optional real model runs via SB_TEST_QWEN=1.

## Evidence and next action

Steam Deck, packaged kit build/desktop-preview-Wcwa0b7P. Offline repository verification, rehearsal go vet, diff whitespace check, packaged restart checks and browser checks with and without Qwen passed. Real Qwen selected highlights, reused a selection and ranked two-source evidence. Clicking the second citation opened and highlighted its source. Standalone synthetic model scoring passed four cases after correcting the newline, 6.2–7.3 seconds each and roughly 5.2 GiB peak RSS. Earlier file transport failed two passage cases. Race checks skipped with CGO disabled. govulncheck unavailable.

Validate independent questions, cancellation under load, runtime integrity and isolation on the Latitude before expanding access. Seed coverage, response quality, resource limits and production runtime approval remain open. Never use live documents for these trials.
