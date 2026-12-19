# Review a highlight as a summary

Branch `impl/cycle-0-integrated-foundations`. Preview kit `build/desktop-preview-iKXuuP36` for disposable homes and synthetic documents only.

- In Ask Librarian, use Find evidence with one document and an empty question. Pick either highlight, edit the proposed wording and confirm the text. Details and summary search use the saved version. The existing private summary journal keeps versions by asset and revision, including edits that may be backed up. The review saves no separate suggestion, model attribution or line citation.
- `scripts/lab-actions.py` shows the source location and current wording and clears review controls on a new request. `internal/core/window_linux_amd64_test.go` and `internal/core/librarian_linux_amd64_test.go` restrict review to the next command, check reader approval, revision, content and summary state again, and use the existing save and edit operations. Hidden and interrupted summaries require the existing controls first.
- `tests/verify_preview_restart.py` exercises initial creation, invalid text, replay, restart, edit, hide, restore and source mutation. `tests/verify_browser.py` covers cancelling both prompts, confirming an edit and finding the new wording without reading contents.

Offline verification, rehearsal Core vet, git diff checks, packaged restart and desktop tests with and without local Qwen in an isolated network namespace passed on the development host. Browser tests automate prompt responses. CGO disabled, race tests skipped. govulncheck unavailable. No target Latitude measurement, live data, launcher changes or production model selection.

Next test multiword questions with distractors in independent synthetic documents. Persisting proposals or additional provenance would need a retention decision.
