"""Owner actions for the separate lab. Document bytes and writes go through Core."""
import json
import runpy
import threading
from queue import SimpleQueue
from pathlib import Path
import tempfile
import tkinter as tk
from tkinter import ttk, messagebox, simpledialog, filedialog


KIT = Path(__file__).resolve().parents[1]
SELECTOR = runpy.run_path(str(KIT / "scripts/lab-selector.py"))


class LabActions:
    def init_actions(self):
        self.field = tk.StringVar(value="Everything")
        self.scope = tk.StringVar(value="All projects and tags")
        self.scan_job = None
        self.matches = None
        self.partial = False
        self.sample = False
        self.dnd = False
        package = Path(__file__).resolve().parent.parent / "tkdnd"
        if package.is_dir():
            try:
                self.root.tk.call("lappend", "auto_path", str(package))
                self.root.tk.call("package", "require", "tkdnd", "2.9.4")
                self.root.tk.call("tkdnd::drop_target", "register", ".", "DND_Files")
                callback = self.root.register(self.drop)
                self.root.tk.call("bind", ".", "<<Drop:DND_Files>>", callback + " %D")
                self.root.tk.call("bind", ".", "<<DropEnter>>", "list copy")
                self.dnd = True
            except tk.TclError:
                pass

    def drop(self, data):
        paths = self.root.tk.splitlist(data)
        if self.active or len(paths) != 1 or not Path(paths[0]).is_absolute():
            self.summary.configure(text="Drop one .md or .txt file in the file list.")
            return "refuse_drop"
        self.root.after_idle(lambda: self.import_one(paths[0]))
        return "copy"

    def import_one(self, path=None, new=False):
        self.cancel_search()
        if self.active:
            return
        if not path:
            path = filedialog.askopenfilename(parent=self.root, title="Copy a text file into the lab",
                                              filetypes=[("Plain text or Markdown", "*.txt *.md")])
        if not path:
            return
        result = self.call("drop", str(path))
        if result["State"] != "preview":
            reason = ("That filename already exists. Choose another name." if result["State"] == "duplicate"
                      else "Use one plain UTF-8 .txt or .md file up to 1 MiB, outside Git and the lab. Links are excluded.")
            messagebox.showwarning("File not added", reason, parent=self.root)
            return
        text = result["Text"] if not new else result["Text"].split("\nThe original")[0]
        if not messagebox.askokcancel("Create file?" if new else "Copy to the lab?",
                text+"\n\nRead the saved copy once and keep a local one-sentence preview with headings or topic words visible in Details.\n\nUse test files only. This lab has no disaster backup.", parent=self.root):
            self.call("cancel")
            return
        added = self.call("import", result["Confirmation"])
        if added["State"] == "pending":
            self.describe_pending()
        else:
            self.call("switch")
        if added["State"] != "pending":
            messagebox.showwarning("Copy unconfirmed", "Check Saved before retrying.", parent=self.root)
            return
        self.selected = Path(path).name
        self.show_scope("All projects and tags", "Saved")
        return True

    def describe_pending(self):
        try:
            ok = (self.call("approve")["State"] == "ready" and
                  self.call("save-description")["State"] == "described")
        finally:
            if self.call("switch")["State"] != "empty":
                self.root.destroy()
                raise RuntimeError("Could not end preview read")
        if not ok:
            messagebox.showwarning("No summary saved", "Check the saved document before trying again.", parent=self.root)

    def change_description(self, action):
        self.cancel_search()
        asset = self.saved.get(self.selected)
        token = self.summary_tokens.get(asset)
        if self.active or not token:
            return
        change = dict(Token=token, Action=action)
        if action == "keep-previous":
            visibility = ("stay hidden" if self.summary_issues.get(asset) == "interrupted-hidden"
                          else "appear in Details")
            if not messagebox.askokcancel("Keep the previous summary?",
                    f"The interrupted change could not be saved. The last saved summary for {self.selected} will {visibility}. "
                    "The document and its history will stay unchanged.", parent=self.root):
                return
        if action == "edit":
            previous = self.descriptions[asset]
            text = simpledialog.askstring("Edit summary",
                    f"{self.selected}\nOne sentence, up to 180 characters. Earlier versions stay in local history.",
                    initialvalue=previous, parent=self.root)
            if text is None or text.strip() == previous:
                return
            change["Text"] = text.strip()
            if not change["Text"] or len(change["Text"]) > 180:
                messagebox.showwarning("Summary unchanged", "Enter 1 to 180 characters.", parent=self.root)
                return
        if self.call("change-description", json.dumps(change))["State"] != "updated":
            messagebox.showwarning("Summary unchanged", "Refresh and check the selected revision before retrying.",
                                   parent=self.root)
        self.reload()

    def create_description(self):
        self.cancel_search()
        stale = self.summary_issues.get(self.saved.get(self.selected)) == "stale"
        if not messagebox.askokcancel("Refresh summary for this revision?" if stale else "Create a summary?",
                f"Read {self.selected} once and save a local one-sentence preview with headings or topic words visible in Details.",
                parent=self.root):
            return
        if self.call("preview", self.selected)["State"] == "pending":
            self.describe_pending()
        else:
            self.call("switch")
        self.reload()

    def new_file(self):
        self.cancel_search()
        dialog = tk.Toplevel(self.root)
        dialog.title("New text file in Project P")
        dialog.transient(self.root)
        ttk.Label(dialog, text="Filename (.txt or .md)").pack(anchor="w", padx=16, pady=(14,4))
        name = ttk.Entry(dialog)
        name.pack(fill="x", padx=16)
        name.focus_set()
        body = tk.Text(dialog, wrap="word", width=52, height=10)
        body.pack(padx=16, pady=14)
        def create():
            title = name.get().strip()
            if not Path(title).suffix:
                title += ".txt"
            if not title or title.startswith(".") or Path(title).name != title or Path(title).suffix.lower() not in (".md", ".txt") or len(title.encode()) > 72:
                messagebox.showwarning("Invalid name", "Enter a short filename without folders.", parent=dialog)
                return
            data = body.get("1.0", "end-1c").encode()
            if len(data) > 1048576:
                messagebox.showwarning("File too large", "The lab supports up to 1 MiB.", parent=dialog)
                return
            with tempfile.TemporaryDirectory() as folder:
                source = Path(folder)/title
                source.write_bytes(data)
                created = self.import_one(source, True)
            if created:
                dialog.destroy()
        ttk.Button(dialog, text="Create…", command=create).pack(side="right", padx=16, pady=(0,12))
        ttk.Button(dialog, text="Cancel", command=dialog.destroy).pack(side="right", pady=(0,12))
        dialog.grab_set()

    def organize(self, kind, name=None):
        self.cancel_search()
        if name is None:
            name = simpledialog.askstring("New project" if kind == "new" else "Add tag",
                  "Project name" if kind == "new" else "Tag for "+self.selected, parent=self.root)
        if not name or not name.strip():
            return
        name = name.strip()
        payload = dict(Name=name, Kind=kind, Asset=self.saved.get(self.selected, ""))
        result = self.call("new-project" if kind == "new" else "organize", json.dumps(payload))
        if result["State"] != "views":
            messagebox.showwarning("Could not save", "Choose a short, unique name without slashes.", parent=self.root)
            return
        self.show_scope(("Tag · " if kind == "tag" else "Project · ") + name)

    def create_and_link(self):
        title = self.selected
        name = simpledialog.askstring("New project", "Create a project and link "+title, parent=self.root)
        if not name or not name.strip():
            return
        name = name.strip()
        if self.call("new-project",json.dumps(dict(Name=name)))["State"]!="views":
            messagebox.showwarning("Could not create project","Choose a short, unique name.",parent=self.root)
            return
        self.organize("project",name)

    def new_menu(self, menu):
        menu.add_command(label="New text file…", command=self.new_file)
        menu.add_command(label="New project…", command=lambda: self.organize("new"))
        menu.add_command(label="Import file…", command=self.import_one)

    def new_popup(self, event):
        if self.active:
            return
        menu = tk.Menu(self.root, tearoff=False)
        self.new_menu(menu)
        menu.tk_popup(event.x_root, event.y_root)

    def load_views(self):
        result = self.call("views")
        self.groups = result.get("Views") or {}
        self.projects = self.groups.get("Projects") or {"Project P":"p"}
        self.scopes = ["All projects and tags"] + ["Project · "+p for p in sorted(self.projects)] + [
            "Tag · "+t for t in sorted(self.groups.get("Tags") or [])]
        if self.scope.get() not in self.scopes:
            self.scope.set(self.scopes[0])

    def memberships(self, name):
        result = []
        if name in self.saved:
            result.append("Project · Project P")
            for link in self.groups.get("Links") or []:
                if link["Asset"] != self.saved[name]:
                    continue
                if link["Kind"] == "tag":
                    result.append("Tag · "+link["Name"])
                elif link["Kind"] == "project":
                    result.extend("Project · "+k for k,v in self.projects.items() if v == link["Name"])
        return result

    def show_scope(self, value, page="All files"):
        self.previous.append(self.location())
        self.future.clear()
        self.scope.set(value)
        self.field.set("Everything")
        self.go_to(page, "")

    def candidates(self):
        names = list(dict.fromkeys([*self.bundled, *self.saved]))
        choices = {"All files":names, "Saved":list(self.saved), "Recent":self.recent,
                   "Favorites":[n for n in names if n in self.stars]}.get(self.page, [])
        return [n for n in choices if self.scope.get()==self.scopes[0] or self.scope.get() in self.memberships(n)]

    def metadata_match(self, name):
        query = self.term.get().strip().casefold()
        field = self.field.get()
        if not query:
            return True
        if field in ("Everything","Names") and query in name.casefold():
            return True
        if field in ("Everything", "Summaries"):
            summary = (self.descriptions.get(self.saved[name], "") if name in self.saved
                       else self.sample_descriptions.get(name, ""))
            if query in summary.casefold():
                return True
        return any(field in ("Everything", prefix+"s") and query in value.casefold()
                   for prefix, value in (s.split(" · ",1) for s in self.memberships(name)))

    def cancel_search(self):
        if self.scan_job is not None:
            self.root.after_cancel(self.scan_job)
            self.scan_job = None
            self.submit.configure(text="Search")
            self.summary.configure(text="Search cancelled")

    def search_files(self):
        if self.scan_job is not None:
            self.cancel_search()
            return
        if self.active:
            self.search()
            return
        if self.page == "Storage":
            return
        query = self.term.get().strip().casefold()
        field = self.field.get()
        self.matches = None
        self.partial = False
        if (not query or field not in ("Everything","Contents","Topics") or
                field == "Topics" and not self.call("resolve-topic", query).get("Topic")):
            self.matches = {}
            self.render_files()
            return
        names = self.candidates()
        results = {}
        self.render_files()
        self.submit.configure(text="Cancel")
        self.summary.configure(text=f"Searching 0 of {len(names)}")

        def step(i):
            # Finish each read before returning control to the event loop.
            self.scan_job = None
            if i == len(names):
                self.matches = results
                self.submit.configure(text="Search")
                self.render_files()
                return
            name = names[i]
            try:
                data = self.search_one(name, query, field)
            except Exception:
                if self.root.winfo_exists():
                    self.submit.configure(text="Search")
                    self.summary.configure(text="Search stopped")
                raise
            if data["State"] != "searched":
                self.partial = True
            else:
                text = data["Text"].casefold()
                offset = text.find(query)
                if offset >= 0:
                    results[name] = (text.count("\n", 0, offset)+1, "Contents", data.get("Revision"))
                elif data.get("Topic"):
                    results[name] = (data["Line"], data["Topic"], data.get("Revision"))
            self.summary.configure(text=f"Searching {i+1} of {len(names)}")
            self.scan_job = self.root.after_idle(step, i+1)

        self.scan_job = self.root.after_idle(step, 0)

    def search_one(self, name, query, field):
        saved = name in self.saved
        request = json.dumps(dict(Query=query, Field=field, Sample="" if saved else name))
        try:
            if saved:
                pending = self.call("preview", name)
                if pending["State"] != "pending" or self.call("approve")["State"] != "ready":
                    return {"State":"unavailable"}
            return self.call("browse", request)
        finally:
            if saved and self.call("switch")["State"] != "empty":
                self.root.destroy()
                raise RuntimeError("Could not end search read")

    def open_match(self):
        match = (self.matches or {}).get(self.selected)
        if not match:
            return
        line, label, revision = match
        self.open_file()
        if not self.active or not self.detail.get():
            return
        if self.reader_revision != revision:
            self.status.set("The revision changed. Search again to locate the match.")
            return
        start = f"{line}.0"
        self.text.tag_configure("source", background=self.p["active"])
        self.text.tag_add("source", start, f"{line}.end")
        self.text.see(start)
        self.status.set(f"{label}    ·    Line {line}")

    def detail_link(self, text, fn):
        link = self.button(self.side, text, fn, anchor="w", wraplength=150)
        link.configure(fg=self.p["teal"], justify="left", padx=0, pady=2)
        link.bind("<Enter>", lambda _: link.configure(font=(self.serif,11,"underline"), bg=self.p["active"]))
        link.bind("<Leave>", lambda _: link.configure(font=(self.serif,11), bg=self.p["rail"]))
        link.pack(anchor="w", fill="x")

    def ask_librarian(self):
        first = self.active
        dialog = tk.Toplevel(self.root, bg=self.p["bg"], padx=18, pady=14)
        dialog.title("Ask Librarian")
        dialog.transient(self.root)
        dialog.grab_set()
        self.label(dialog, first, 14, bold=True).pack(anchor="w")
        self.label(dialog, "Ask using topics or words from the text, or leave blank for highlights.", color="sub").pack(anchor="w")
        question = ttk.Entry(dialog, width=60)
        question.pack(fill="x", pady=6)
        question.focus_set()
        self.label(dialog, "Optional second source for a question").pack(anchor="w")
        second = ttk.Combobox(dialog, state="readonly", values=[""] + sorted(set(self.saved)-{first}))
        second.pack(fill="x", pady=4)
        ai = tk.BooleanVar(dialog, False)
        ttk.Checkbutton(dialog, text="Try local Qwen 4B on synthetic documents only", variable=ai).pack(anchor="w")
        actions = self.frame(dialog)
        actions.pack(fill="x", pady=6)
        result = tk.Text(dialog, wrap="word", width=62, height=13, padx=10, pady=8,
                         bg=self.p["paper"], fg=self.p["ink"], relief="flat", state="disabled")
        result.pack(fill="both", expand=True)
        result.tag_configure("link", foreground=self.p["teal"], underline=True)
        process = None

        citations = {}
        reviews = self.frame(dialog)
        reviews.pack(fill="x", pady=(6, 0))

        def clear_reviews():
            for child in reviews.winfo_children():
                child.destroy()

        def review(reply, quote):
            current = reply["Text"] or "(no current summary)"
            source = f"{first} · revision {quote['Revision']} · line {quote['Line']}"
            text = simpledialog.askstring("Review summary",
                    f"{source}\nCurrent summary\n{current}\n\n"
                    "Edit the selected highlight into one sentence, up to 180 characters.",
                    initialvalue=quote["Text"], parent=dialog)
            if text is None:
                return
            text = text.strip()
            if not 1 <= len(text) <= 180 or text == reply["Text"]:
                messagebox.showwarning("Summary unchanged", "Enter new wording of 1 to 180 characters.", parent=dialog)
                return
            if not messagebox.askokcancel("Save reviewed summary?",
                    f"{source}\n\n{text}\n\nThis becomes the searchable summary in Details. "
                    "Versions stay in local history and may appear in backups. The document stays unchanged.",
                    parent=dialog):
                return
            change = json.dumps(dict(Confirmation=reply["Confirmation"], Text=text))
            saved = self.call("accept-summary", change)["State"] == "updated"
            clear_reviews()
            if saved:
                self.label(reviews, "Summary saved in Details.", color="teal").pack(anchor="w")
            else:
                show("Could not verify the summary change. Check the document and try again.")
                self.check()


        def follow(event):
            for tag in result.tag_names(f"@{event.x},{event.y}"):
                if tag in citations:
                    jump(*citations[tag])
                    return "break"

        result.bind("<Button-1>", follow)

        def show(text):
            clear_reviews()
            citations.clear()
            result.configure(state="normal")
            result.delete("1.0", "end")
            result.insert("end", text)
            result.configure(state="disabled")

        def close():
            if process is not None:
                process.kill()
            self.call("check")  # Discard pending selections and review tokens.
            dialog.destroy()

        def jump(title, quote):
            close()
            if title != self.active:
                self.leave_reader()
                self.activate(title)
            if self.active == title:
                self.check()
                if self.reader_revision == quote["Revision"]:
                    self.jump_to_quote(quote)

        def display(reply, other, requested):
            if reply["State"] != "answer":
                show("Source unavailable. Check the documents and try again.")
                self.check()
                return
            answer = reply["Answer"]
            method = answer["Method"]
            if requested and method != "Qwen suggestion":
                method = "Qwen unavailable or invalid · showing verified excerpts"
            show(method + (" · Partial scan" if answer["Partial"] else "") + "\n")
            result.configure(state="normal")
            if not answer["Quotes"]:
                result.insert("end", "\nNo matching evidence. Try a word or phrase from the document.\n")
            for n, quote in enumerate(answer["Quotes"] or []):
                title = other if quote["Second"] else first
                tag = f"quote{n}"
                result.insert("end", f"\n{title} · revision {quote['Revision']} · line {quote['Line']}\n", ("link", tag))
                citations[tag] = title, quote
                result.insert("end", quote["Text"] + "\n")
            if answer["Topics"]:
                result.insert("end", "\nSuggested tags for " + first + "\n" + ", ".join(answer["Topics"]))
            if answer["Shared"]:
                result.insert("end", "\n\nShared mentions in source order\n" + "\n".join(answer["Shared"]))
            result.configure(state="disabled")

            if reply.get("Confirmation"):
                self.label(reviews, "Review as summary", color="sub").pack(side="left")
                for n, quote in enumerate(answer["Quotes"], 1):
                    self.button(reviews, f"Highlight {n}…", lambda q=quote: review(reply, q),
                                "selected").pack(side="left", padx=4)

        def ask():
            nonlocal process
            q, other = question.get().strip(), second.get()
            show("")
            if len(q.encode()) > 512 or (other and not q):
                show("Enter a question of up to 512 bytes for two sources.")
                return
            token = ""
            if other:
                prompt = self.call("prepare-comparison", other)
                if prompt["State"] != "comparison":
                    show("Second source unavailable.")
                    return
                token = prompt["Confirmation"]
                if not messagebox.askokcancel("Read a second source?",
                        f"Allow one read of {other} with {first} for this question?\nSession {token}", parent=dialog):
                    self.call("check")
                    return
            reply = self.call("librarian", json.dumps(dict(Question=q, Session=token, Qwen=ai.get())))
            if reply["State"] != "selection":
                display(reply, other, False)
                return
            request = reply["Selection"]
            sources = first + (" and " + other if other else "")
            if not messagebox.askokcancel("Run local Qwen once?",
                    f"Send the question and {len(request['Candidates'])} excerpts from {sources} to the local trial? "
                    "Use synthetic data only. Cancel keeps the standard results.", parent=dialog):
                display(self.call("finish-librarian"), other, False)
                return
            try:
                process = SELECTOR["start_selection"](KIT)
            except OSError:
                display(self.call("finish-librarian"), other, True)
                return
            run.configure(state="disabled")
            question.configure(state="disabled")
            second.configure(state="disabled")
            show("Selecting evidence locally… Close to cancel.")
            responses = SimpleQueue()

            def work():
                responses.put(SELECTOR["select"](process, request))

            def poll():
                nonlocal process
                if responses.empty():
                    dialog.after(80, poll)
                    return
                process = None
                run.configure(state="normal")
                question.configure(state="normal")
                second.configure(state="readonly")
                display(self.call("finish-librarian", responses.get()), other, True)

            threading.Thread(target=work, daemon=True).start()
            poll()

        run = self.button(actions, "Find evidence", ask, "primary")
        run.pack(side="left")
        self.button(actions, "Close", close).pack(side="right")
        dialog.protocol("WM_DELETE_WINDOW", close)
        dialog.bind("<Escape>", lambda _: close())
