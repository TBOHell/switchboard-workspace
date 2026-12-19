# Edit a saved test file in Kate

Open **Switchboard Concept Lab** and use a disposable plain text or Markdown copy. Right-click the saved file and choose **Edit in Kate…**. The same action appears below an open saved document. Double-click still opens the read-only viewer. Unsaved bundled samples must first be copied to the lab.

1. Check the project, revision and saved path. Confirm only if you want Kate to edit that copy. Cancelling leaves the reader open.
2. Save in Kate with Ctrl+S. Keep the same filename and location. Save As creates a separate file outside this workflow.
3. Return to the open Switchboard reader. If needed, choose **Check document** or press F5. If you closed the reader, open the saved document again.
4. Choose **Review change** and confirm only when the edited file is the same document. Review records a revision and ends read access. Declining leaves the edit on disk. It does not undo a save.
5. Reopen to read the new revision. The asset ID, tags and project links remain. Earlier summaries and remembered evidence do not automatically transfer. **Create summary…** can describe the new revision.

Kate is a native desktop application with your user permissions. It can run plugins, remember paths, create backups and stay open after Switchboard closes. Use test documents only. The lab does not provide disaster backup or undo for file contents.

## Launch contract and evidence

[ADR-0050](../../decisions/accepted/ADR-0050-concept-lab-kate.md) covers one confirmed launch for the local owner. No agent interface, automatic document write, agent staging, network grant or external service is involved. Core consumes a fresh challenge and rechecks the authenticated session, exclusive managed registration, authority version, file location, file version, digest and editor identity. The request cannot supply an executable or arguments. Core starts an anonymous Kate instance with a single escaped file URL and UTF-8 encoding. Only desktop connection and basic user/locale environment variables and a fixed system PATH are supplied. The working directory is the filesystem root. Core reaps the child if still running and reports start separately from revision review.

This trial is pinned to KDE Kate 26.04.3-1 on the SteamOS development host, installed by pacman and marked signature-validated. The package lists GPL-2.0-or-later, LGPL-2.0-or-later and local KDE/Qt dependencies. The 101112-byte /usr/bin/kate executable matched the installed package manifest SHA-256 of 5ae0f6eb1a081400435d08d8e601f6c4aa54ca7c1b8b2804234f90340cbc4b8b. The package check also reported 1592 differences under documentation, translations and manuals. Executable matching does not verify plugins or all dependencies.

Launch is unavailable after an unrecognized editor update. Keep the internal reader usable. Reverify provenance, executable identity, compatibility, permissions and trial results before approving a replacement. The prior browser build remains available locally. Existing Kate instances are not controlled by Switchboard. Filesystem races after final validation, independent changes after reader closure, editor settings, plugins, network use and session recovery remain native desktop concerns. Successful process creation does not guarantee a successful save.

## Reproduction

Run the rehearsal-tagged TestKateLaunch in internal/core for the recording adapter. On an approved matching KDE host, run scripts/verify-kate.sh through Bash with the packaged lab path and either md or txt. This uses KWin's virtual framebuffer, Xwayland, a private home and a dedicated session bus. It requires xdotool and a functioning local KDE installation. The test starts the real editor, drives a save, checks cancellation and registration, then examines an isolated copy with independent SQLite and file readers after shutdown. All data is synthetic. This same-disk check does not demonstrate separate-media recovery, physical laptop performance, general native application isolation or native Wayland editor behavior.
