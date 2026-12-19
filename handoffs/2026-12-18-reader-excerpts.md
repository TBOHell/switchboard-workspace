# Source excerpts in Concept Lab

On the task branch, internal/core/window_linux_amd64_test.go calls knowledge.PickHighlights without a model on the bytes already verified for an approved read. Only the first two qualifying distinct sentences and their line numbers accompany the existing document response. No extra read grant, index, inference or persistent summary is created.

scripts/library-browser.py shows the quotes when a saved document is open and clears them when leaving the document view. Clicking a line requests a fresh verified read before highlighting it. Short files fall back to topic guidance. This is a punctuation heuristic and can split prose at abbreviations.

tests/verify_preview_restart.py and tests/verify_browser.py cover exact source matches, citation navigation, changing the file before clicking and clearing quotes. Network-isolated restart checks, synthetic GUI checks at 1100 × 695 and 800 × 530, rehearsal vet, knowledge race tests and preview binary vulnerability scan passed. The packaged build is build/desktop-preview-nEbW9vUE. Preserve the earlier rounded build for the separate classic launcher.

Next check keyboard navigation and longer documents. Model choice and actual Latitude performance remain open. No live Library was tested.

Offline M0 verification passed. Updated and validated the Concept Lab desktop shortcut only. Existing sessions remain open.
