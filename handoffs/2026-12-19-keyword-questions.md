# Broader questions in Ask Librarian

Branch `impl/cycle-0-integrated-foundations`. The packaged trial is `build/desktop-preview-37lVaSF6`. Use a disposable home with bundled or synthetic documents only.

- internal/knowledge/engine.go and question.go retain line references for the authorized reader session. Question ranks up to four hits by known topic overlap, then distinct whole words and finally source order. It uses the existing text and scan limits. Known topics require at least one alias match. A small English filler list suppresses generic question words. Keyword hits create no concepts or tags.
- internal/core/librarian_linux_amd64_test.go and window_linux_amd64_test.go interleave both authorized sources starting with the stronger match. scripts/lab-actions.py explains keyword support. One candidate skips inference even when Qwen is enabled.
- internal/knowledge/question_test.go, tests/verify_preview_restart.py and tests/verify_browser.py exercise Unicode, CRLF, ranking, limits, aliases, source checks and the unclassified heading in Sample notes. Try “Where are the project notes?” to go to line 1.

Offline verification, rehearsal vet, knowledge tests packaged restart tests and browser tests with and without Qwen passed on the development host. Race tests skipped with CGO disabled. govulncheck unavailable. No live documents, schema changes or production runtime choices.

Next evaluate distractors and multiword questions on independent documents. Partial word overlap can yield weak results. No semantic paraphrase matching. Reviewable persistent suggestions remain separate work requiring an approved retention design.

The extended GUI test exposed a missed click on the second citation after several answers. A single widget handler now looks up the clicked tag in the current results. The test verifies the target tag, opened document and highlighted quote.
