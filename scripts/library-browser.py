"""Replaceable browser for the isolated sample catalog. All reads go through Core."""
import runpy
from pathlib import Path
import tkinter as tk
from tkinter import ttk, messagebox

PAGES = ("All files", "Saved", "Recent", "Favorites", "Storage")
FILES = ("Sample notes", "V1 roadmap", "Foundational principles")
theme = runpy.run_path(str(Path(__file__).with_name("library-theme.py")))
LIGHT, DARK = theme["LIGHT"], theme["DARK"]

LabActions = runpy.run_path(str(Path(__file__).with_name("lab-actions.py")))["LabActions"]


class Browser(LabActions):
    def __init__(self, call, manage, compare):
        self.call, self.manage, self.compare = call, manage, compare
        self.root = tk.Tk(className="Switchboard")
        self.serif = theme["install"](self.root)
        self.root.title("Switchboard  ·  Concept Lab")
        self.root.minsize(760, 490)
        width = min(1100, self.root.winfo_screenwidth() - 32)
        height = min(695, self.root.winfo_screenheight() - 90)
        self.root.geometry(f"{width}x{height}")
        self.init_actions()
        self.bundled = FILES
        choices = self.call("choices")
        self.sample_descriptions = choices.get("Descriptions", {})
        self.topics = choices.get("Topics", {})
        self.p = LIGHT
        self.details = width >= 960
        self.grid = False
        self.page = PAGES[0]
        self.selected = FILES[0]
        self.previous, self.future, self.recent = [], [], []
        self.stars = set()
        self.active = None
        self.editor_file = None
        self.stale = set()
        self.root.bind("<FocusIn>", self.editor_focus)
        self.document = tk.StringVar()
        self.status = tk.StringVar()
        self.detail = tk.StringVar()
        self.term = tk.StringVar()
        self.term.trace_add("write", self.filter)
        self.root.bind("<Alt-Left>", lambda _: self.travel(-1))
        self.root.bind("<Alt-Right>", lambda _: self.travel(1))
        self.root.bind("<Alt-Up>", lambda _: self.go(self.page if self.active else PAGES[0]))
        self.root.bind("<Control-f>", lambda _: self.entry.focus_set())
        self.root.bind("<Button-4>", lambda event: self.scroll(event, -1))
        self.root.bind("<Button-5>", lambda event: self.scroll(event, 1))
        self.root.bind("<Escape>", self.escape)
        self.root.bind("<F5>", lambda _: self.reload())
        self.root.protocol("WM_DELETE_WINDOW", self.close)
        self.refresh()
        self.draw()

    def run(self):
        self.root.mainloop()

    def frame(self, parent, color=None, **kw):
        return tk.Frame(parent, bg=self.p[color] if color else parent["bg"], **kw)

    def label(self, parent, text="", size=10, color="ink", bold=False, **kw):
        return tk.Label(parent, text=text, bg=parent["bg"], fg=self.p[color], bd=0,
                        font=(self.serif, size + (2 if bold and size >= 13 else 1)), **kw)

    def button(self, parent, text, action, kind="", **kw):
        bg = self.p[{"primary":"button", "selected":"active"}.get(kind, "bg")] if kind else parent["bg"]
        fg = self.p["paper"] if kind == "primary" else self.p["teal" if kind == "selected" else "ink"]
        if bg == self.p["mast"]:
            fg = self.p["wordmark"]
        b = tk.Button(parent, text=text, command=action, bg=bg, fg=fg, activebackground=self.p["active"],
                      activeforeground=self.p["teal"], disabledforeground="#98aa9c" if bg == self.p["mast"] else self.p["sub"], bd=0,
                      relief="flat", highlightthickness=1, highlightbackground=parent["bg"],
                      highlightcolor=self.p["accent"], padx=9, pady=6, cursor="hand2",
                      font=(self.serif, 11), **kw)
        b.bind("<Return>", lambda _: b.invoke())
        return b

    def refresh(self):
        data = self.call("saved")
        if data["State"] != "saved":
            raise RuntimeError("Catalog unavailable")
        self.saved = data.get("Choices", {})
        self.summary_issues = data.get("SummaryIssues", {})
        self.summary_tokens = data.get("SummaryTokens", {})
        self.descriptions = data.get("Descriptions", {})
        for asset in self.stale:
            self.descriptions.pop(asset, None)
            self.summary_tokens.pop(asset, None)
            self.summary_issues[asset] = "changed"
        if not self.active:
            self.load_views()
        self.usage = data.get("Storage")
        self.blocked = data.get("Review", False)

    def release(self):
        if self.active:
            self.clear()
            self.status.set("")
            if self.call("switch")["State"] != "empty":
                self.root.destroy()
                raise RuntimeError("Could not end access")
            self.editor_file = None
            self.active = None
            self.sample = False

    def close(self):
        self.cancel_search()
        self.release()
        self.root.destroy()

    def go(self, page, record=True):
        if record:
            self.previous.append(self.location())
            self.future.clear()
        self.scope.set(self.scopes[0])
        self.go_to(page, "")

    def go_to(self, page, term):
        self.cancel_search()
        self.release()
        self.matches = None
        self.partial = False
        self.page = page
        self.term = tk.StringVar(value=term)
        self.term.trace_add("write", self.filter)
        self.refresh()
        self.draw()

    def location(self):
        return (self.page, self.selected, self.active, "" if self.active else self.term.get(),
                self.scope.get(), self.field.get())

    def travel(self, step):
        source, target = (self.previous, self.future) if step < 0 else (self.future, self.previous)
        if not source:
            return
        target.append(self.location())
        page, self.selected, title, query, scope, field = source.pop()
        self.scope.set(scope)
        self.field.set(field)
        self.go_to(page,query)
        if title and title in self.visible:
            self.selected = title
            self.open_file(record=False)

    def escape(self, _):
        if self.scan_job is not None:
            self.cancel_search()
        elif self.term.get():
            self.term.set("")
        elif self.active:
            self.leave_reader()

    def leave_reader(self):
        if self.previous and self.previous[-1][2] is None:
            self.travel(-1)
        else:
            self.go(self.page, False)

    def reload(self):
        self.cancel_search()
        self.refresh()
        self.matches = None
        if self.active:
            self.check()
        else:
            self.render_files()

    def toggle(self, setting):
        self.cancel_search()
        if setting == "theme":
            self.p = DARK if self.p is LIGHT else LIGHT
        else:
            setattr(self, setting, not getattr(self, setting))
        self.draw()

    def draw(self):
        # Keep the shell mapped. Replace only the content panes, and retire
        # old panes after the replacement has finished its geometry pass.
        if getattr(self,"palette",None) is self.p:
            self.draw_body()
            return
        self.palette = self.p
        for w in self.root.winfo_children():
            w.destroy()
        p = self.p
        root = self.root
        theme["apply"](root,p,self.serif)
        root.configure(bg=p["edge"])
        root.grid_columnconfigure(1, weight=1)
        root.grid_rowconfigure(1, weight=1)
        top = self.frame(root, "mast", padx=12, pady=9)
        top.grid(row=0, column=0, columnspan=3, sticky="ew", pady=(0,1))
        brand = self.frame(top)
        brand.pack(side="left", padx=(0,10))
        self.label(brand, image=root.badge).pack(side="left")
        self.label(brand, "Switchboard", 15, "wordmark", True).pack(side="left",padx=9)
        self.arrows = []
        for name, direction, stack in [("←",-1,self.previous),("→",1,self.future)]:
            b = self.button(top, name, lambda n=direction: self.travel(n))
            self.arrows.append(b)
            b.configure(state="normal" if stack else "disabled", font=(self.serif, 14))
            b.pack(side="left")
        self.button(top, "↑", lambda: self.go(self.page if self.active else PAGES[0])).pack(side="left")
        self.details_button = self.button(top, "Hide details", lambda: self.toggle("details"))
        self.details_button.pack(side="right")
        self.button(top, "Dark" if p is LIGHT else "Light",
                    lambda: self.toggle("theme")).pack(side="right", padx=3)
        field = self.frame(top, "rail", padx=9, pady=7)
        field.pack(side="left", fill="x", expand=True, padx=8)

        style = ttk.Style(root)

        style.configure("Browser.TEntry", fieldbackground=p["bg"], foreground=p["ink"],
                        insertcolor=p["ink"], bordercolor=p["edge"], padding=3)
        self.field_box = ttk.Combobox(field,width=10,state="readonly",textvariable=self.field,
                                      values=("Everything","Names","Tags","Projects","Contents","Topics","Summaries"))
        self.field_box.bind("<<ComboboxSelected>>",lambda _:self.filter())
        self.field_box.pack(side="left",padx=(0,5))
        self.submit = self.button(field,"Search",self.search_files,"primary")
        self.submit.pack(side="right",padx=(5,0))
        self.entry = ttk.Entry(field, textvariable=self.term, width=10, font=(self.serif, 11), style="Browser.TEntry")
        self.entry.pack(side="left", fill="x", expand=True)
        self.entry.bind("<Return>", lambda _: self.search_files())
        self.entry.bind("<Down>", lambda _: self.move(1))

        rail = self.frame(root, "rail", padx=10)
        rail.grid(row=1, column=0, sticky="ns", padx=(0,1))
        self.nav = {}
        for title, group in (("LIBRARY", PAGES[:4]), ("SYSTEM", PAGES[4:])):
            self.label(rail, title, 9, "sub", True).pack(anchor="w", padx=10, pady=(22,8))
            for page in group:
                mark = ("▤", "▣", "◷", "☆", "▥")[PAGES.index(page)]
                self.nav[page] = self.button(rail, f"{mark}   {page}", lambda v=page: self.go(v),
                            "selected" if page == self.page else "", anchor="w", width=13)
                self.nav[page].pack(fill="x",pady=2)
        self.new = self.button(rail, "+ New / import", lambda: self.new_popup_at_button(), "selected")
        self.new.pack(fill="x",pady=10)
        self.label(rail, "Concept Lab\nTest files only", 9, "sub", justify="left").pack(side="bottom", anchor="w", padx=9, pady=16)
        bottom = self.frame(root, "rail", padx=12, pady=6)
        bottom.grid(row=2, column=0, columnspan=3, sticky="ew", pady=(1,0))
        self.label(bottom, "●  Offline", 9, "teal", True).pack(side="left")
        self.summary = self.label(bottom, size=9, color="sub")
        self.summary.pack(side="left", padx=18)
        self.label(bottom, "Local test library    ·    AI unavailable", 9, "sub").pack(side="right")
        self.center = self.sidebar = None
        self.draw_body()

    def new_popup_at_button(self):
        menu=tk.Menu(self.root,tearoff=False)
        self.new_menu(menu)
        menu.tk_popup(self.new.winfo_rootx(),self.new.winfo_rooty()+self.new.winfo_height())

    def draw_body(self):
        root = self.root
        old = (self.center,self.sidebar)
        for b, stack in zip(self.arrows,(self.previous,self.future)):
            b.configure(state="normal" if stack else "disabled")
        for name,b in self.nav.items():
            selected = name==self.page
            b.configure(bg=self.p["active" if selected else "rail"],fg=self.p["teal" if selected else "ink"])
        self.details_button.configure(text="Hide details" if self.details else "Show details")
        self.new.configure(state="disabled" if self.active else "normal")
        self.entry.configure(textvariable=self.term,state="normal")
        self.submit.configure(text="Find" if self.active else "Search")
        if self.active:
            self.field_box.pack_forget()
        elif not self.field_box.winfo_manager():
            self.field_box.pack(side="left",before=self.entry,padx=(0,5))
        self.center = self.frame(root, "bg", padx=15, pady=10)
        self.center.grid(row=1, column=1, sticky="nsew")
        self.side = self.frame(root, "rail", width=246, padx=15, pady=16)
        if self.details:
            self.side.grid(row=1, column=2, sticky="nsew", padx=(1,0))
            self.side.pack_propagate(False)
            self.side.configure(width=202 if 1 < root.winfo_width() < 900 else 246)
        self.sidebar = self.side
        if self.details and not self.active:
            self.scrollable_details()
        path = self.frame(self.center)
        path.pack(fill="x")
        self.button(path, "Library", lambda: self.go(PAGES[0])).pack(side="left")
        self.label(path, "›", 12, "sub").pack(side="left")
        self.button(path, self.page, lambda: self.go(self.page)).pack(side="left")
        if self.active:
            self.label(path, "›    Document", 10, "sub").pack(side="left")
            self.reader()
        else:
            self.files = self.frame(self.center)
            self.files.pack(fill="both", expand=True)
            self.render_files()
        for w in old:
            if w and w.winfo_exists():
                root.after_idle(w.destroy)

    def filter(self, *_):
        self.cancel_search()
        self.matches = None
        self.partial = False
        if self.active:
            self.status.set("Press Enter to find exact text, or choose Evidence for topics.")
        elif hasattr(self, "files") and self.files.winfo_exists():
            if self.page == "Storage" and self.term.get():
                self.page = "All files"
                self.draw()
                self.entry.focus_set()
            else:
                self.render_files()

    def move(self, delta):
        if self.active or not self.visible:
            return
        i = self.visible.index(self.selected)
        self.selected = self.visible[max(0, min(len(self.visible)-1, i+delta))]
        self.select(self.selected)
        tile = self.tiles[self.selected]
        height = tile.master.winfo_height()
        top, bottom = self.canvas.yview()
        if tile.winfo_y() < top*height:
            self.canvas.yview_moveto(tile.winfo_y()/height)
        elif tile.winfo_y()+tile.winfo_height() > bottom*height:
            self.canvas.yview_moveto((tile.winfo_y()+tile.winfo_height())/height-(bottom-top))

    def favorite(self):
        if self.selected:
            self.stars.symmetric_difference_update({self.selected})
            self.render_files()

    def file_icon(self, parent, large):
        scale = 2 if large else 1
        c = tk.Canvas(parent, width=26*scale, height=32*scale, bg=parent["bg"], highlightthickness=0)
        c.create_polygon(*[n*scale for n in (2,1,16,1,24,9,24,31,2,31)], fill=self.p["accent"])
        c.create_polygon(*[n*scale for n in (16,1,16,9,24,9)], fill=self.p["fold"])
        for y, end in [(14,20),(18,20),(22,15)]:
            c.create_line(6*scale,y*scale,end*scale,y*scale,fill=self.p["paper"],width=scale)
        return c

    def pick_topic(self):
        menu = tk.Menu(self.root, tearoff=False)
        for name, aliases in sorted(self.topics.items()):
            suffix = "  ·  " + ", ".join(aliases) if aliases else ""
            menu.add_command(label=name+suffix, command=lambda value=name: self.choose_topic(value))
        menu.bind("<Unmap>", lambda _: self.root.after_idle(menu.destroy))
        menu.tk_popup(self.entry.winfo_rootx(), self.entry.winfo_rooty()+self.entry.winfo_height())

    def choose_topic(self, name):
        self.term.set(name)
        self.entry.focus_set()

    def render_files(self):
        # Reuse the outer panel, including during search and selection.
        for area in (self.files,self.side):
            for w in area.winfo_children():
                w.destroy()
        area = self.files
        area.unbind("<Configure>")
        area.bind("<Button-3>",self.new_popup)
        self.visible = []
        self.files.bind("<Right>", lambda _: self.move(1))
        self.files.bind("<Left>", lambda _: self.move(-1))
        self.files.bind("<Down>", lambda _: self.move(1))
        self.files.bind("<Up>", lambda _: self.move(-1))
        self.files.bind("<Return>", lambda _: self.open_file())
        self.files.bind("<Menu>", lambda _: self.context())
        title = self.frame(area)
        title.pack(fill="x", pady=(8,6))
        self.label(title, self.page, 17, bold=True).pack(side="left")
        if self.page == "Storage":
            self.summary.configure(text="Local storage")
            text = "Usage unavailable. Check Library records."
            if self.usage:
                text = (f"Registered documents     {self.usage['Documents']:,} bytes\n\n"
                        f"Catalog and records         {self.usage['Records']:,} bytes\n\n"
                        "These are logical file sizes. Disk allocation may differ.")
            self.label(area, text, 11, justify="left", wraplength=350).pack(anchor="w", pady=22)
            self.label(area, "File history is off. No disaster backup is configured.", color="sub",
                       wraplength=340, justify="left").pack(anchor="w")
            self.info("Local storage", "Only the Concept Lab sample catalog is shown. Your other Library is separate.")
            return
        for name, mode in (("Grid",True),("List",False)):
            self.button(title,name,lambda m=mode: self.toggle("grid") if self.grid != m else None,
                        "selected" if self.grid == mode else "").pack(side="right")
        scopes = self.frame(area)
        scopes.pack(fill="x",pady=(0,5))
        if self.field.get()=="Topics":
            self.button(scopes,"Choose topic ▾",self.pick_topic,"selected").pack(side="right",padx=(4,0))
        self.label(scopes,"Within",9,"sub").pack(side="left", padx=(0,6))
        scope = ttk.Combobox(scopes,values=self.scopes,textvariable=self.scope,state="readonly")
        scope.pack(side="left",fill="x",expand=True)
        scope.bind("<<ComboboxSelected>>",lambda _:self.filter())
        self.visible = [n for n in self.candidates() if self.metadata_match(n) or n in (self.matches or ())]
        if self.selected not in self.visible:
            self.selected = self.visible[0] if self.visible else None
        self.summary.configure(text=f"{len(self.visible)} shown    ·    {len(self.saved)} saved")
        hint = "Open grants a read until you close the file. Right-click for more."
        if self.page in ("Recent","Favorites"):
            hint = "Recent and favorite lists last for this session."
        if not self.saved and self.page == "All files":
            hint = "Double-click a sample to read it. Save a copy to organize it."
        if self.term.get() and self.field.get() in ("Contents","Everything","Topics"):
            hint = ("Search reads files in this scope once. Press Enter to include text."
                    if self.matches is None else "Search complete." if not self.partial else "Some files could not be verified.")
        if self.field.get()=="Topics" and self.matches is None:
            hint = "Search one topic or alias, such as PKE or Recovery. Enter reads this scope once."
        if self.blocked:
            hint = "New imports paused. Library records need review."
        tip = self.label(area, hint, color="sub", wraplength=340, justify="left")
        tip.pack(anchor="w", pady=(0,12))
        area.bind("<Configure>", lambda event: tip.configure(wraplength=max(180,event.width-10)))
        if not self.visible:
            pending = self.term.get() and self.matches is None and self.field.get() in ("Everything","Contents","Topics")
            empty = "Press Enter to search text" if pending else ("No matches" if self.term.get() else "No documents here yet")
            if self.field.get()=="Topics" and self.term.get() and not pending and not self.call("resolve-topic",self.term.get()).get("Topic"):
                empty = "Unknown topic. Try Contents for exact words."
            self.label(area, empty, 12, bold=True, wraplength=300).pack(pady=20)
            self.button(area, "Show all files", lambda:self.go("All files"), "selected").pack()
            self.info("Details", "Select a document to see its details.")
            return
        self.bar = self.frame(area)
        self.bar.pack(side="bottom",fill="x",pady=(8,0))
        canvas = tk.Canvas(area,bg=self.p["bg"],borderwidth=0,highlightthickness=0,height=30,width=1)
        scroll=ttk.Scrollbar(area,command=canvas.yview)
        canvas.configure(yscrollcommand=scroll.set)
        scroll.pack(side="right",fill="y")
        canvas.pack(fill="both",expand=True)
        canvas.bind("<Button-3>",self.new_popup)
        body = self.frame(canvas)
        item = canvas.create_window(0,0,anchor="nw",window=body)
        canvas.bind("<Configure>",lambda e:canvas.itemconfigure(item,width=e.width))
        body.bind("<Configure>",lambda _:canvas.configure(scrollregion=canvas.bbox("all")))
        body.bind("<Button-3>", self.new_popup)
        self.canvas=canvas
        self.tiles = {}
        for i, name in enumerate(self.visible):
            tile = self.frame(body, "active" if name == self.selected else "bg", padx=7, pady=9)
            self.tiles[name] = tile
            if self.grid:
                body.columnconfigure(i%3,weight=1,uniform="file")
                tile.grid(row=i//3,column=i%3,sticky="nsew",padx=2)
            else:
                tile.pack(fill="x",pady=2)
            icon = self.file_icon(tile,self.grid)
            icon.pack(side="top" if self.grid else "left",padx=4,pady=4)
            caption = ("★ " if name in self.stars else "") + name
            label = self.label(tile,caption,10,bold=True,wraplength=98 if self.grid else 195)
            label.pack(side="top" if self.grid else "left",padx=5,pady=5)
            self.label(tile, "Saved" if name in self.saved else "Sample", 9, "sub").pack(
                side="bottom" if self.grid else "right",padx=4)
            for w in (tile,*tile.winfo_children()):
                w.configure(cursor="hand2")
                w.bind("<Button-1>",lambda e,n=name: self.select(n))
                w.bind("<Double-Button-1>",lambda e,n=name: self.activate(n))
                w.bind("<Button-3>",lambda e,n=name: self.context(n,e))
        self.selection_info()

    def scrollable_details(self):
        shell = self.sidebar
        shell.configure(padx=0, pady=0)
        canvas = tk.Canvas(shell, bg=self.p["rail"], bd=0, highlightthickness=0, width=1, height=1)
        self.detail_canvas = canvas
        scrollbar = ttk.Scrollbar(shell, command=canvas.yview)
        canvas.pack(side="left", fill="both", expand=True)
        self.side = self.frame(canvas, "rail", padx=12, pady=16)
        item = canvas.create_window(0, 0, anchor="nw", window=self.side)
        def resize(event):
            if event.widget is canvas:
                canvas.itemconfigure(item, width=event.width)
            bounds = canvas.bbox("all")
            canvas.configure(scrollregion=bounds)
            if bounds and bounds[3] > canvas.winfo_height():
                scrollbar.pack(side="right", fill="y")
            else:
                scrollbar.pack_forget()
        canvas.configure(yscrollcommand=scrollbar.set)
        canvas.bind("<Configure>", resize)
        self.side.bind("<Configure>", resize)

    def scroll(self,event,step):
        if not self.active and self.details and str(event.widget).startswith(str(self.sidebar)+"."):
            self.detail_canvas.yview_scroll(step, "units")
            return
        if not self.active and hasattr(self,"canvas") and self.canvas.winfo_exists():
            self.canvas.yview_scroll(step,"units")

    def selection_info(self):
        if self.details:
            self.detail_canvas.yview_moveto(0)
        bar = self.bar
        for parent in (bar,self.side):
            for w in parent.winfo_children():
                w.destroy()
        self.button(bar,"Open",self.open_file,"primary").pack(side="left")
        if self.selected not in self.saved:
            self.button(bar,"Save copy…",self.save_sample).pack(side="left")
        self.button(bar,"★ Unfavorite" if self.selected in self.stars else "☆ Favorite",self.favorite).pack(side="left",padx=4)
        saved = self.selected in self.saved
        self.info(self.selected, "Text document  ·  Read only" if saved else "Bundled sample")
        heading = self.frame(self.side)
        heading.pack(fill="x", pady=(2,5))
        self.label(heading,"LIBRARIAN",9,"sub",True).pack(side="left")
        token = self.summary_tokens.get(self.saved.get(self.selected))
        sentence = (self.descriptions.get(self.saved[self.selected]) if saved
                    else self.sample_descriptions.get(self.selected))
        if token and sentence:
            for text, action in [("Hide", "hide"), ("Edit", "edit")]:
                link = self.button(heading, text, lambda a=action: self.change_description(a))
                link.configure(padx=3, pady=1, fg=self.p["teal"], font=(self.serif, 10, "underline"))
                link.pack(side="right")
        fallback = "Summary hidden." if token else "No saved summary."
        issue = self.summary_issues.get(self.saved.get(self.selected))
        if saved and self.blocked:
            issue = "unavailable"
        messages = {
            "stale": "Summary out of date. Refresh to summarize the registered revision.",
            "changed": "Summary out of date. Open the file to check its revision.",
            "interrupted": "A summary change was interrupted. You can keep the last saved wording.",
            "interrupted-hidden": "A summary change was interrupted. The previous summary stays hidden.",
            "unfinished": "The first summary save was interrupted. Retry with a one-time read.",
            "unavailable": "Summary records need review. No changes made.",
        }
        self.preview_summary = self.label(self.side, messages.get(issue, sentence or fallback),
                                          wraplength=195 if self.sidebar.winfo_reqwidth() >= 240 else 155,
                                          justify="left")
        self.preview_summary.pack(anchor="w",pady=(0,8))
        match = (self.matches or {}).get(self.selected)
        if match:
            line, label, _ = match
            self.label(self.side, label, color="sub", wraplength=150, justify="left").pack(anchor="w")
            self.detail_link(f"Open line {line}  ›", self.open_match)
        if saved:
            if issue in ("interrupted", "interrupted-hidden"):
                self.button(self.side,"Keep previous…",lambda:self.change_description("keep-previous"),"selected").pack(anchor="w")
            elif issue == "stale":
                self.button(self.side,"Refresh summary…",self.create_description,"selected").pack(anchor="w")
            elif issue == "unfinished":
                self.button(self.side,"Retry summary…",self.create_description,"selected").pack(anchor="w")
            elif token and not sentence:
                self.button(self.side,"Restore summary",lambda:self.change_description("restore"),"selected").pack(anchor="w")
            elif not sentence and not issue:
                self.button(self.side,"Create summary…",self.create_description,"selected").pack(anchor="w")
            self.detail_link("Saved locally  ›",lambda:self.show_scope(self.scopes[0],"Saved"))
            for value in self.memberships(self.selected):
                self.detail_link(value.removeprefix("Project · ")+"  ›",lambda v=value:self.show_scope(v))
            self.detail_link("+ Add tag",lambda:self.organize("tag"))
        if self.dnd:
            self.label(self.side,"Drop a test .txt or .md file here to copy it.",wraplength=155,justify="left",
                       color="teal").pack(anchor="w",pady=12)

    def info(self, title, description):
        self.label(self.side,"DETAILS",9,"sub",True).pack(anchor="w",pady=(6,16))
        self.label(self.side,title,13,bold=True,wraplength=158,justify="left").pack(anchor="w")
        self.label(self.side,description,wraplength=156,justify="left",color="sub").pack(anchor="w",pady=12)

    def select(self,name):
        self.selected = name
        self.files.focus_set()
        for key,tile in self.tiles.items():
            for item in (tile,*tile.winfo_children()):
                item.configure(bg=self.p["active" if key == name else "bg"])
        self.selection_info()

    def activate(self,name):
        self.selected = name
        self.open_file()

    def context(self,name=None,event=None):
        if name:
            self.select(name)
        if self.selected not in self.visible:
            return
        menu = tk.Menu(self.root,tearoff=False)
        menu.add_command(label="Open",command=self.open_file)
        if self.selected in (self.matches or {}):
            menu.add_command(label="Open matching line",command=self.open_match)
        if self.selected in self.saved:
            menu.add_command(label="Edit in Kate…",command=self.edit_in_kate)
            menu.add_command(label="Add tag…",command=lambda:self.organize("tag"))
            projects=tk.Menu(menu,tearoff=False)
            for name in self.projects:
                if name!="Project P":
                    projects.add_command(label=name,command=lambda n=name:self.organize("project",n))
            projects.add_command(label="New project and link…",command=self.create_and_link)
            menu.add_cascade(label="Link to project",menu=projects)
        else:
            menu.add_command(label="Save copy…",command=self.save_sample)
        self.new_menu(menu)
        menu.add_command(label="Remove favorite" if self.selected in self.stars else "Add favorite",command=self.favorite)
        menu.tk_popup(event.x_root if event else self.files.winfo_rootx(),event.y_root if event else self.files.winfo_rooty())

    def save_sample(self):
        self.cancel_search()
        title=self.selected
        if title in self.saved or self.active:
            return
        result=self.call("preview",title)
        if result["State"]=="preview" and messagebox.askokcancel("Save a local copy?",result["Text"],parent=self.root):
            result=self.call("import",result["Confirmation"])
        else:
            self.call("cancel")
            self.call("switch")
            return
        self.call("switch")
        if result["State"]!="pending":
            messagebox.showwarning("Unable to save","Check the Library records.",parent=self.root)
        self.reload()

    def open_file(self,record=True):
        self.cancel_search()
        title = self.selected
        if not title or self.active or self.page == "Storage":
            return
        self.sample = title not in self.saved
        if self.sample:
            if self.call("sample",title)["State"]!="sample":
                return
        else:
            # Explicit Open activates the exact one-document read. No persisted grant.
            result=self.call("preview",title)
            if result["State"]!="pending" or self.call("approve")["State"]!="ready":
                self.call("switch")
                self.summary.configure(text="File unavailable. Refresh and retry.")
                return
        if record:
            self.previous.append(self.location())
            self.future.clear()
        self.active = title
        self.document.set(title)
        self.recent = [title]+[n for n in self.recent if n!=title]
        self.term.set("")
        self.refresh()
        self.draw()

    def edit_in_kate(self):
        if not self.active:
            self.open_file()
        if not self.active or self.sample or self.reader_revision is None:
            return
        plan = self.call("prepare-kate")
        if plan["State"] != "kate":
            self.check()
            if self.reader_revision is not None:
                self.status.set("Kate unavailable. Check the editor version and file permissions.")
            return
        if not messagebox.askokcancel("Edit in Kate?", plan["Text"], parent=self.root, default="cancel"):
            self.call("cancel")
            return
        if self.call("confirm-kate",plan["Confirmation"])["State"] != "started":
            self.check()
            if self.reader_revision is not None:
                self.status.set("Kate could not start. Check the file and editor before retrying.")
            return
        self.editor_file = self.active
        self.status.set("Kate started. Save there, then return here to review changes.")

    def editor_focus(self, event):
        if event.widget is self.root and self.editor_file and self.active == self.editor_file:
            self.root.after_idle(self.check_editor_return)

    def check_editor_return(self):
        if self.editor_file and self.active == self.editor_file and self.reader_revision is not None:
            if self.root.grab_current() is None and self.call("check")["State"] != "current":
                self.check()

    def reader(self):
        self.summary.configure(text="Bundled sample" if self.sample else "Read access until close")
        footer = self.frame(self.center)
        footer.pack(side="bottom",fill="x",pady=(4,0))
        self.button(footer, "Close document", self.leave_reader).pack(side="right")
        self.label(self.center,self.active,15,bold=True).pack(anchor="w",pady=(6,0))
        self.label(self.center,textvariable=self.status,wraplength=345,justify="left",color="sub").pack(anchor="w",pady=6)
        tools = self.frame(self.center)
        tools.pack(fill="x",pady=(0,5))
        self.button(tools,"Document",self.check).pack(side="left")
        if not self.sample:
            self.button(tools,"Topics",lambda:self.explore("concepts")).pack(side="left")
            self.button(tools,"Evidence",lambda:self.explore("evidence")).pack(side="left")
        panel = self.frame(self.center,"rail")
        panel.pack(fill="both",expand=True)
        self.text = tk.Text(panel,width=1,height=2,wrap="word",font=(self.serif,12),relief="flat",
                            padx=14,pady=12,bg=self.p["rail"],fg=self.p["ink"],spacing2=3,spacing3=3)
        scrollbar=ttk.Scrollbar(panel,command=self.text.yview)
        scrollbar.pack(side="right",fill="y")
        self.text.configure(yscrollcommand=scrollbar.set)
        self.text.pack(fill="both",expand=True)
        self.detail = tk.StringVar()
        self.detail.trace_add("write",self.paint)
        if self.sample:
            self.info(self.active,"Bundled sample. Save a copy to explore topics and add tags.")
            self.button(self.side,"Save copy…",self.save_open_sample,"primary").pack(anchor="w")
            self.check()
            return
        self.label(self.side,"LIBRARIAN",9,"sub",True).pack(anchor="w",pady=(6,10))
        self.help_text = self.label(self.side, "Choose Document to return to the full text. Use Evidence to find a topic in this file.",
                                    wraplength=157, justify="left", color="sub")
        self.excerpts = self.frame(self.side)
        self.excerpts.pack(fill="both", expand=True)
        self.extra = []
        for label,action in [
                ("Ask Librarian…",self.ask_librarian),
                ("Compare",lambda:self.compare(self.root,self.call,self.clear,self.check,self.entry,self.status,self.detail,self.document)),
                ("Remember / review",lambda:self.manage(self.root,self.call,self.clear,self.check,self.refresh,self.entry,self.status))]:
            b = self.button(self.side,label,action,"selected")
            b.pack(fill="x",pady=3)
            self.extra.append(b)
        self.button(self.side,"Check document",self.check).pack(fill="x",pady=(12,2))
        self.editor = self.button(footer, "Edit in Kate…", self.edit_in_kate, "selected")
        self.review = self.button(footer,"Review change",self.revision,"primary")
        self.check()

    def paint(self,*_):
        if not self.text.winfo_exists():
            return
        self.text.configure(state="normal")
        self.text.delete("1.0","end")
        self.text.insert("1.0",self.detail.get())
        self.text.configure(state="disabled")

    def clear(self):
        self.detail.set("")
        panel = getattr(self, "excerpts", None)
        if panel is not None and panel.winfo_exists():
            self.help_text.pack(before=panel, anchor="w")
            for child in panel.winfo_children():
                child.destroy()

    def show_excerpts(self, response):
        self.help_text.pack_forget()
        quotes = response.get("Excerpts", [])
        if not quotes:
            self.label(self.excerpts, "Type a topic in the search box, then choose Evidence to see a matching line.",
                       wraplength=157, justify="left", color="sub").pack(anchor="w")
            return
        self.label(self.excerpts, "From the file", 13, bold=True).pack(anchor="w")
        box = tk.Text(self.excerpts, width=1, height=1, wrap="word", relief="flat",
                      bg=self.p["rail"], fg=self.p["ink"], font=(self.serif, 11),
                      highlightthickness=0, spacing1=4, spacing3=3)
        scroll = ttk.Scrollbar(self.excerpts, command=box.yview)
        box.configure(yscrollcommand=scroll.set)
        scroll.pack(side="right", fill="y")
        box.pack(fill="both", expand=True)
        for i, quote in enumerate(quotes):
            tag = f"source{i}"
            box.insert("end", quote["Text"] + "\n")
            box.insert("end", f"Line {quote['Line']}", tag)
            box.insert("end", "\n")
            box.tag_configure(tag, foreground=self.p["teal"], underline=True)
            box.tag_bind(tag, "<Enter>", lambda _: box.configure(cursor="hand2"))
            box.tag_bind(tag, "<Leave>", lambda _: box.configure(cursor=""))
            box.tag_bind(tag, "<Button-1>", lambda _, q=quote: self.jump_to_quote(q))
        box.configure(state="disabled")

    def jump_to_quote(self, quote):
        self.check()
        line = quote["Line"]
        start = self.text.search(quote["Text"], f"{line}.0", stopindex=f"{line}.end", exact=True)
        if start:
            self.text.tag_configure("source", background=self.p["active"])
            self.text.tag_add("source", start, f"{start} + {len(quote['Text'])} chars")
            self.text.see(start)


    def save_open_sample(self):
        title=self.active
        self.leave_reader()
        self.selected=title
        self.save_sample()
        self.open_file()

    def check(self):
        self.reader_revision = None
        self.clear()
        if self.sample:
            self.status.set("Sample    ·    Read only")
            self.detail.set(self.call("sample",self.active)["Text"])
            return
        self.review.pack_forget()
        self.editor.pack_forget()
        response = self.call("read-document")
        ok = response["State"]=="document"
        self.entry.configure(state="normal" if ok else "disabled")
        for b in self.extra:
            b.configure(state="normal" if ok else "disabled")
        if ok:
            self.stale.discard(self.saved.get(self.active))
            self.editor.pack(side="left")
            self.reader_revision = response["Revision"]
            self.status.set(f"Revision {response['Revision']}    ·    Read only")
            self.detail.set(response["Text"])
            self.show_excerpts(response)
            return
        self.help_text.pack_forget()
        state = self.call("check")["State"]
        self.stale.add(self.saved.get(self.active))
        if state=="changed":
            self.review.pack(side="left")
            self.status.set("Saved copy changed. Review the change to update the Library.")
        elif state=="missing":
            self.status.set("The saved copy is missing. Restore the file to its original location.")
        else:
            self.status.set("Access or file verification failed. Close and reopen this document.")

    def revision(self):
        result = self.call("review-revision")
        if result["State"]!="revision":
            self.check()
            return
        if not messagebox.askyesno("Register this revision?",result["Text"]+
                "\n\nConfirm this is the same document. Earlier results will become stale. "
                "The file is unchanged and earlier contents cannot be restored here. "
                "Register and end access?",default="no",parent=self.root):
            self.check()
            return
        result = self.call("confirm-revision",result["Confirmation"])
        if result["State"]=="registered":
            self.stale.discard(self.saved.get(self.active))
        self.go(self.page,False)
        if result["State"]!="registered":
            messagebox.showwarning("Revision unconfirmed","Reopen and check the document.",parent=self.root)

    def search(self):
        if not self.term.get().strip():
            self.check()
            self.entry.focus_set()
            return
        self.clear()
        if self.sample:
            for line, text in enumerate(self.call("sample",self.active)["Text"].splitlines(),1):
                if self.term.get() in text:
                    self.detail.set(text)
                    self.status.set(f"Line {line}    ·    First exact match")
                    return
            self.status.set("No exact match.")
            return
        result = self.call("find",self.term.get())
        if result["State"]=="found":
            hit = self.call("open")
            if hit["State"]=="opened":
                self.detail.set(hit["Text"])
                self.status.set(f"Line {hit['Line']}    ·    First exact match")
                return
        if result["State"] in ("invalid","miss"):
            self.status.set("No exact match. Try a topic with Evidence.")
        else:
            self.check()

    def explore(self,action):
        self.clear()
        result = self.call(action,self.term.get())
        state=result["State"]
        if state in ("concepts","evidence"):
            self.status.set("Topic mentions by line count" if state=="concepts" else f"Line {result['Line']}    ·    Source excerpt")
            self.detail.set(result["Text"])
        elif state=="no-concepts":
            self.status.set("No matching topics. Try Topics to see the available terms.")
        else:
            self.check()
