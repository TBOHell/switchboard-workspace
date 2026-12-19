"""Disposable Linux amd64 design rehearsal. No access to live Switchboard data."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]


def send(process, action, literal=""):
    process.stdin.write(json.dumps({"Action": action, "Literal": literal}) + "\n")
    process.stdin.flush()
    return json.loads(process.stdout.readline())


def exercise(call):
    confirmation = ""
    for action, literal, expected in [
        ("find", "Latitude", "denied"),
        ("import", "", "denied"),
        ("preview", "unlisted", "denied"),
        ("preview", "V1 roadmap", "preview"),
        ("cancel", "", "cancelled"),
        ("import", "", "denied"),
        ("preview", "Sample notes", "preview"),
        ("import", "", "pending"),
        ("import", "", "duplicate"),
        ("check", "", "denied"),
        ("find", "Latitude", "denied"),
        ("approve", "", "ready"),
        ("check", "", "current"),
        ("find", "Latitude", "found"),
        ("open", "", "opened"),
        ("find", "unknown", "miss"),
        ("open", "", "denied"),
        ("find", "recovery", "found"),
        ("revoke", "", "ended"),
        ("check", "", "denied"),
        ("open", "", "denied"),
        ("approve", "", "denied"),
        ("find", "recovery", "denied"),
        ("switch", "", "empty"),
        ("import", "", "denied"),
        ("open", "", "denied"),
        ("preview", "Foundational principles", "preview"),
        ("import", "", "pending"),
        ("find", "Latitude", "denied"),
        ("approve", "", "ready"),
        ("check", "", "current"),
        ("find", "Latitude", "found"),
        ("switch", "", "empty"),
        ("open", "", "denied"),
    ]:
        response = call(action, confirmation if action == "import" else literal)
        if response["State"] == "preview":
            confirmation = response["Confirmation"]
        if response["State"] != expected:
            raise RuntimeError((action, response))
        if action == "open" and expected == "opened":
            if response["Line"] != 3 or "Latitude 7420" not in response["Text"]:
                raise RuntimeError("Citation mismatch")
    print("Synthetic import, consent, search, inspection and revocation passed.")


def manage_concepts(root, call, clear, check, refresh, entry, status):
    import tkinter as tk
    from tkinter import ttk, messagebox
    clear()
    preview = call("memory")
    state = preview["State"]
    token = None
    if state == "remember":
        if messagebox.askyesno("Remember concepts?", preview["Text"] +
                "\n\nSave topics, aliases, source references and suggested links in this local sample catalog?"
                "\nTopics may reveal sensitive information. No passages or questions are copied."
                "\nOnly this revision will be saved.", parent=root, default="no"):
            token = preview["Confirmation"]
    elif state == "remembered":
        dialog = tk.Toplevel(root)
        dialog.title("Review saved links")
        dialog.transient(root)
        pane = ttk.Frame(dialog, padding=18)
        pane.pack(fill="both", expand=True)
        ttk.Label(pane, text=preview["Text"]).pack(anchor="w")
        ttk.Label(pane, text="Links indicate terms on one line. Select one to review.").pack(anchor="w", pady=8)
        links = preview.get("Links", [])
        box = tk.Listbox(pane, width=68, height=min(8, max(2, len(links))), exportselection=False)
        for link in links:
            box.insert("end", link["Label"])
        box.pack(fill="both", expand=True)
        controls = ttk.Frame(pane)
        controls.pack(fill="x", pady=(12, 0))

        def select(*_):
            for key, button in buttons.items():
                enabled = box.curselection() and links[box.curselection()[0]][key]
                button.configure(state="normal" if enabled else "disabled")

        def decide(key):
            nonlocal token
            if key == "Forget":
                if not messagebox.askyesno("Forget this revision?", preview["Text"] +
                        "\n\nRemove these topics, links and reviews from this catalog?"
                        "\nThe document stays in place. Older backups may still contain these records.",
                        default="no", parent=dialog):
                    return
                token = preview["Forget"]
            else:
                token = links[box.curselection()[0]][key]
            dialog.destroy()

        buttons = {}
        for key in ("Accept", "Reject", "Forget"):
            button = ttk.Button(controls, text=key, command=lambda key=key: decide(key))
            button.pack(side="left", padx=3)
            if key != "Forget":
                buttons[key] = button
        ttk.Button(controls, text="Close", command=dialog.destroy).pack(side="right")
        box.bind("<<ListboxSelect>>", select)
        select()
        dialog.grab_set()
        root.wait_window(dialog)
    elif state == "no-concepts":
        status.set("Nothing saved. This revision has no matches or exceeds the preview limits.")
        return
    else:
        check()
        if not entry.instate(["disabled"]):
            status.set("Saved concepts unavailable. No changes made.")
        return
    if not token:
        check()
        return
    result = call("confirm-memory", token)
    refresh()
    check()
    if entry.instate(["disabled"]):
        return
    if result["State"] == "recorded":
        status.set({"remember": "Concepts saved. Choose Remember / review to inspect suggested links.",
                    "accepted": "Link accepted.", "rejected": "Link rejected.",
                    "forget": "Saved concepts and reviews removed for this revision."}[result["Text"]])
    else:
        status.set("Could not confirm the change. Check the saved concepts again.")


def compare_saved(root, call, clear, check, entry, status, detail, document):
    from tkinter import messagebox
    clear()
    saved_result = call("saved")
    others = [title for title in sorted(saved_result.get("Choices", {})) if title != document.get()]
    if not others:
        status.set("Import another bundled document first, then reopen either one.")
        return
    for title in others:
        prompt = call("prepare-comparison", title)
        if prompt["State"] != "comparison":
            check()
            return
        token = prompt["Confirmation"]
        choice = messagebox.askyesnocancel(
            "Compare saved documents?",
            f"Compare {document.get()} with {title} in Project P?\n\n"
            f"Allow read access to the file, asset and knowledge for {title} to find shared topics. "
            "Access to the second document ends after this comparison.\n\n"
            f"Session {token}\nNo skips this document. Cancel stops comparison.",
            default="cancel", parent=root)
        if not choice:
            check()
            if choice is None or entry.instate(["disabled"]):
                return
            continue
        result = call("compare", token)
        if result["State"] == "shared":
            status.set("Shared mentions only. Line numbers follow document order.")
            detail.set(f"{document.get()}   /   {title}\n\n{result['Text']}")
        elif result["State"] == "no-concepts":
            status.set("No shared preview concepts found.")
        else:
            check()
            if not entry.instate(["disabled"]):
                status.set("Comparison unavailable. Reopen the second document to check its revision.")
        return


def window(call, persistent, lab=False):
    import tkinter as tk
    from tkinter import ttk, messagebox, filedialog

    import runpy
    theme = runpy.run_path(str(ROOT / "scripts/library-theme.py"))
    root = tk.Tk(className="Switchboard")
    serif = theme["install"](root)
    theme["apply"](root,theme["LIGHT"],serif)
    root.title("Switchboard · Concept lab" if lab else "Switchboard Preview · Project library")
    root.minsize(660, 450)
    frame = ttk.Frame(root, padding=28)
    frame.pack(fill="both", expand=True)
    frame.columnconfigure(0, weight=1)
    frame.rowconfigure(6, weight=1)
    ttk.Label(frame, text="SWITCHBOARD   /   PROJECT P     ·     CONCEPT LAB" if lab else "SWITCHBOARD   /   PROJECT P     ·     BUNDLED PREVIEW",
              image=root.badge, compound="left", foreground=theme["LIGHT"]["teal"]).grid(row=0, column=0, sticky="w")
    ttk.Label(frame, text="Project library", font=(serif, 22)).grid(
        row=1, column=0, sticky="w", pady=(12, 4))
    ttk.Label(frame, text="Offline   ·   Librarian unavailable   ·   Text and concepts").grid(
        row=2, column=0, sticky="w")
    status = tk.StringVar(value="Select a bundled document to import or reopen.")
    saved = tk.StringVar()
    ttk.Label(frame, textvariable=saved, wraplength=550).grid(
        row=8, column=0, columnspan=2, sticky="w", pady=(10, 0))
    storage = tk.StringVar()
    if persistent:
        ttk.Label(frame, textvariable=storage, wraplength=570).grid(
            row=9, column=0, columnspan=2, sticky="w", pady=(5, 0))
    document = tk.StringVar(value="V1 roadmap")
    picker = ttk.Combobox(frame, textvariable=document, state="readonly",
                          values=("V1 roadmap", "Foundational principles", "Sample notes"))
    picker.grid(row=1, column=1, sticky="ew")
    query = tk.StringVar(value="Latitude")
    entry = ttk.Entry(frame, textvariable=query, font=(serif, 13), state="disabled")
    entry.grid(row=3, column=0, sticky="ew", pady=(24, 12), ipady=5)
    ttk.Label(frame, textvariable=status, wraplength=570).grid(
        row=4, column=0, columnspan=2, sticky="w", pady=8)
    panel = ttk.LabelFrame(frame, text=" Source inspector ", padding=18)
    panel.grid(row=6, column=0, columnspan=2, sticky="nsew", pady=10)
    detail = tk.StringVar()
    passage = tk.Text(panel, height=6, width=60, wrap="word", font=(serif, 12),
                      relief="flat", padx=10, pady=8, state="disabled")
    scroll = ttk.Scrollbar(panel, command=passage.yview)
    passage.configure(yscrollcommand=scroll.set)
    scroll.pack(side="right", fill="y")
    passage.pack(fill="both", expand=True)

    def update_passage(*_):
        passage.configure(state="normal")
        passage.delete("1.0", "end")
        passage.insert("end", detail.get())
        passage.configure(state="disabled")

    detail.trace_add("write", update_passage)

    def clear(*_):
        detail.set("")
        inspect.configure(state="disabled")

    def browse():
        choices = call("choices")
        folder = Path(choices["Text"])
        selected = filedialog.askopenfilename(
            parent=root, title="Select a bundled document", initialdir=str(folder),
            filetypes=[("Preview documents", "*.md")])
        if not selected:
            return
        allowed = {str(folder / filename): title for title, filename in choices["Choices"].items()}
        if selected not in allowed:
            status.set("This preview only accepts bundled documents. No file was imported.")
            return
        document.set(allowed[selected])
        begin()

    def refresh(*_):
        result = call("saved")
        if result["State"] != "saved":
            raise RuntimeError("Library unavailable")
        usage = result.get("Storage")
        storage.set("Storage estimate unavailable" if not usage else
                    f"Registered documents {usage['Documents']:,} B   ·   Catalog and records {usage['Records']:,} B"
                    "\nFile history off   ·   No disaster backup configured")
        titles = result.get("Choices", {})
        label = "Saved on this computer" if persistent else "This session only"
        saved.set(label + "  ·  " + (", ".join(sorted(titles)) or "No documents yet"))
        if result.get("Review"):
            saved.set("Library needs review. New imports paused. Verified documents can still reopen.")
        add.configure(text="Reopen" if document.get() in titles else "Import")

    def begin():
        preview = call("preview", document.get())
        if preview["State"] == "review":
            status.set("Incomplete Library records. Keep the files in place for recovery.")
            return
        if preview["State"] == "pending":
            response = preview
        elif preview["State"] == "preview":
            if not messagebox.askokcancel("Copy bundled document?", preview["Text"], parent=root):
                call("cancel")
                return
            response = call("import", preview["Confirmation"])
            if response["State"] == "pending":
                refresh()
        else:
            status.set("Preview unavailable. No file was imported.")
            return
        if response["State"] != "pending":
            status.set("Import unavailable. Select the document again to review a fresh preview.")
            return
        switch.configure(state="normal")
        browse_button.configure(state="disabled")
        add.configure(state="disabled")
        picker.configure(state="disabled")
        ok = messagebox.askyesno("Read this document?",
            f"Allow the local owner in Project P to read {document.get()}, see its identity and revisions, "
            "and search and view passages?\n\nOnly this session. No editing or sharing.\n\n"
            "Session " + response["Text"], parent=root)
        if not ok or call("approve")["State"] != "ready":
            end()
            return
        for widget in (revoke, recheck):
            widget.configure(state="normal")
        check()

    def review_change():
        preview = call("review-revision")
        if preview["State"] != "revision":
            check()
            status.set("Change could not be verified. Check the document again.")
            return
        if not messagebox.askyesno(
                "Register a new revision?", preview["Text"] +
                "\n\nConfirm this is the same document. Earlier results will become stale."
                "\nThe file stays untouched. Previous contents cannot be restored here."
                "\n\nRegister this change and end read access?", default="no", parent=root):
            check()
            return
        result = call("confirm-revision", preview["Confirmation"])
        change()
        refresh()
        status.set("Revision registered. Reopen to grant read access." if result["State"] == "registered"
                   else "Registration unconfirmed. Reopen and check before trying again.")

    def withhold(state):
        clear()
        entry.configure(state="disabled")
        for widget in (find, concepts, evidence, compare, memory):
            widget.configure(state="disabled")
        review.configure(state="normal" if state == "changed" else "disabled")
        messages = {
            "changed": "Saved copy changed. Search is paused. Review the change to register a revision.",
            "missing": "Saved copy missing. Check again when the file is back in its original location.",
        }
        status.set(messages.get(state, "Unable to verify access or contents. Check again or switch documents."))

    def check():
        review.configure(state="disabled")
        clear()
        result = call("check")
        if result["State"] != "current":
            withhold(result["State"])
            return
        for widget in (entry, concepts, evidence, compare, memory, find):
            widget.configure(state="normal")
        status.set(f"{document.get()} verified. Find exact text or explore Concepts.")
        entry.focus_set()
        entry.selection_range(0, "end")

    def explore(action):
        clear()
        result = call(action, query.get())
        state = result["State"]
        if state == "concepts":
            status.set("Matching line counts. Enter a concept or question and choose Evidence.")
            detail.set(result["Text"])
        elif state == "evidence":
            status.set(f"{document.get()}   ·   Line {result['Line']}   ·   Source excerpt")
            detail.set(result["Text"])
        elif state == "no-concepts":
            status.set("No matching preview concepts. Try Concepts or use Find for exact text.")
        else:
            withhold(state)

    def search(*_):
        if entry.instate(["disabled"]):
            return
        clear()
        response = call("find", query.get())
        if response["State"] == "found":
            status.set(f"{document.get()}   ·   Line {response['Line']}")
            detail.set("SHA-256  " + response["Text"])
            inspect.configure(state="normal")
        else:
            if response["State"] in ("miss", "invalid"):
                status.set("No exact match." if response["State"] == "miss" else "Enter a single line of text.")
            else:
                withhold(response["State"])

    def show():
        result = call("open")
        if result["State"] == "opened":
            detail.set(f"{document.get()}   ·   Line {result['Line']}\n\n{result['Text']}")
        else:
            withhold(result["State"])

    def end():
        call("revoke")
        query.set("")
        for widget in (entry, concepts, evidence, compare, memory, find, revoke, review, recheck):
            widget.configure(state="disabled")
        status.set("Session ended. Choose Switch document to start a new session.")

    def change():
        clear()
        query.set("")
        for widget in (entry, concepts, evidence, compare, memory, find, revoke, review, recheck, switch):
            widget.configure(state="disabled")
        if call("switch")["State"] != "empty":
            status.set("Session unavailable. Please reopen the preview.")
            return
        picker.configure(state="readonly")
        add.configure(state="normal")
        browse_button.configure(state="normal")
        query.set("Latitude")
        status.set("Previous session ended. Choose another bundled document.")
        picker.focus_set()


    controls = ttk.Frame(frame)
    controls.grid(row=2, column=1, sticky="ew", pady=5)
    browse_button = ttk.Button(controls, text="Browse…", command=browse)
    browse_button.pack(side="left")
    add = ttk.Button(controls, text="Import", command=begin)
    add.pack(side="right")
    actions = ttk.Frame(frame)
    actions.grid(row=3, column=1, padx=(12, 0), pady=(24, 12), sticky="ew")
    find = ttk.Button(actions, text="Find", command=search, state="disabled")
    concepts = ttk.Button(actions, text="Concepts", command=lambda: explore("concepts"), state="disabled")
    evidence = ttk.Button(actions, text="Evidence", command=lambda: explore("evidence"), state="disabled")
    for button in (find, concepts, evidence):
        button.pack(side="left", expand=True, fill="x")
    inspect = ttk.Button(frame, text="Open passage", command=show, state="disabled")
    inspect.grid(row=5, column=0, sticky="w")
    review = ttk.Button(frame, text="Review change", command=review_change, state="disabled")
    review.grid(row=5, column=0, sticky="e")
    recheck = ttk.Button(frame, text="Check document", command=check, state="disabled")
    recheck.grid(row=5, column=1, sticky="e")
    memory = ttk.Button(frame, text="Remember / review", command=lambda: manage_concepts(root, call, clear, check, refresh, entry, status), state="disabled")
    if lab:
        memory.grid(row=0, column=1, sticky="e")
    compare = ttk.Button(frame, text="Compare", command=lambda: compare_saved(root, call, clear, check, entry, status, detail, document), state="disabled")
    compare.grid(row=7, column=0, sticky="e")
    switch = ttk.Button(frame, text="Switch document", command=change, state="disabled")
    switch.grid(row=7, column=0, sticky="w")
    revoke = ttk.Button(frame, text="Revoke access", command=end, state="disabled")
    revoke.grid(row=7, column=1, sticky="e")
    document.trace_add("write", refresh)
    refresh()
    query.trace_add("write", clear)
    entry.bind("<Return>", search)
    root.mainloop()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--self-test", action="store_true")
    parser.add_argument("--concept-lab", action="store_true")
    parser.add_argument("--classic", action="store_true")
    args = parser.parse_args()
    bundled_binary = ROOT / "preview-core"
    with tempfile.TemporaryDirectory() as directory:
        binary = Path(directory) / "rehearsal"
        env = dict(os.environ, GOPROXY="off", GOWORK="off", SB_WINDOW_REHEARSAL="1")
        env.pop("SB_PREVIEW_HOME", None)
        bundled = bundled_binary.is_file() and ROOT.name.startswith("desktop-preview-")
        persistent = bundled and not args.self_test
        if persistent:
            folder = "switchboard-concepts-lab" if args.concept_lab else "switchboard-bundled-preview"
            env["SB_PREVIEW_HOME"] = str(Path.home() / ".local/share" / folder)
        if bundled:
            binary = bundled_binary
        else:
            subprocess.run(["go", "test", "-tags", "rehearsal", "-c", "-o", str(binary),
                        "./internal/core"], cwd=ROOT, env=env, check=True)
        with subprocess.Popen([str(binary), "-test.run", "^TestWindowRehearsal$"],
                              cwd=ROOT / "internal/core", env=env, text=True,
                              stdin=subprocess.PIPE, stdout=subprocess.PIPE) as process:
            try:
                def call(*a):
                    return send(process, *a)
                if args.self_test:
                    exercise(call)
                elif persistent and args.concept_lab and not args.classic:
                    import runpy
                    browser = runpy.run_path(str(ROOT / "scripts/library-browser.py"))
                    browser["Browser"](call, manage_concepts, compare_saved).run()
                else:
                    window(call, persistent, persistent and args.concept_lab)
            finally:
                process.stdin.close()
                if process.wait(timeout=10):
                    raise RuntimeError("Rehearsal stopped early")


if __name__ == "__main__":
    main()
