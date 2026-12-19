"""Exercise packaged browser events in a temporary home on a local test disk."""
import json
import os
from unittest.mock import patch
from pathlib import Path
import runpy
import sys
import tempfile
import tkinter as tk
from tkinter import messagebox, simpledialog


def exercise(browser):
    root = browser.root
    root.attributes("-alpha", 0.0)
    assert root.badge.width() == root.badge.height() == 48
    assert all(root.mark.transparency_get(x, y) for x in (0, 719) for y in (0, 719))
    assert not root.mark.transparency_get(360, 360)
    assert browser.serif in ("Noto Serif Light", "DejaVu Serif")
    light_background = browser.p["bg"]
    errors = []
    root.report_callback_exception = lambda kind, value, trace: errors.append(value)

    def update():
        root.update()
        if errors:
            raise errors[0]

    def click(name):
        def walk(parent):
            for child in parent.winfo_children():
                yield child
                yield from walk(child)
        button, = [w for w in walk(root) if isinstance(w, tk.Button) and w["text"] == name]
        button.invoke()
        update()

    def double(name):
        tile = browser.tiles[name]
        for _ in range(2):
            tile.event_generate("<ButtonPress-1>", x=12, y=12)
            if not tile.winfo_exists():
                update()
                break
            tile.event_generate("<ButtonRelease-1>", x=12, y=12)
            update()

    update()
    assert browser.selected == "Sample notes"
    assert "recovery" in browser.preview_summary["text"]
    browser.select("V1 roadmap")
    assert "roadmap" in browser.preview_summary["text"] and not browser.active
    shell = browser.entry
    browser.field.set("Topics")
    assert "PKE" in browser.topics["Progressive Knowledge Enrichment"]
    browser.choose_topic("Recovery")
    assert browser.matches is None
    browser.term.set("PKE")
    click("Search")
    assert "Sample notes" in browser.visible
    browser.select("Sample notes")
    click("Open line 2  ›")
    assert "Progressive Knowledge" in browser.text.get("source.first","source.last")
    click("Close document")
    browser.field.set("Everything")
    browser.term.set("")
    click("Grid")
    assert browser.grid
    double("V1 roadmap")
    assert browser.active == "V1 roadmap" and "Latitude" in browser.detail.get()
    assert browser.sample and browser.entry is shell
    click("Save copy…")
    click("Close document")
    click("List")
    browser.term.set("notes")
    update()
    assert browser.visible == ["Sample notes"]
    click("☆ Favorite")
    click("Save copy…")
    click("Open")
    assert "Progressive Knowledge" in browser.detail.get()
    quotes, = [w for w in browser.excerpts.winfo_children() if isinstance(w, tk.Text)]
    assert "Line 2" in quotes.get("1.0","end") and "Line 3" in quotes.get("1.0","end")
    x, y, *_ = quotes.bbox(quotes.tag_ranges("source1")[0])
    quotes.event_generate("<Motion>", x=x+1, y=y+1)
    quotes.event_generate("<Button-1>", x=x+1, y=y+1)
    update()
    assert browser.text.get("source.first","source.last") == "The Latitude 7420 is the deployment target."
    click("Ask Librarian…")
    dialog = root.grab_current()
    widgets = dialog.winfo_children()
    answer, = [w for w in widgets if isinstance(w, tk.Text)]
    click("Find evidence")
    assert "Source order" in answer.get("1.0", "end")
    assert "revision 1 · line 2" in answer.get("1.0", "end")
    assert "Suggested tags" in answer.get("1.0", "end")
    if os.getenv("SB_TEST_QWEN") == "1":
        import time
        toggle, = [w for w in widgets if w.winfo_class() == "TCheckbutton"]
        toggle.invoke()
        click("Find evidence")
        deadline = time.monotonic() + 125
        while "Selecting evidence" in answer.get("1.0", "end") and time.monotonic() < deadline:
            time.sleep(.05)
            update()
        print(answer.get("1.0", "end"))
        assert "Qwen suggestion" in answer.get("1.0", "end")
        click("Find evidence")
        assert "Reused Qwen" in answer.get("1.0", "end")
    reviewed = "Reviewed recovery and enrichment notes."
    with patch.object(simpledialog, "askstring", return_value=None) as edit:
        click("Highlight 1…")
        assert edit.call_args.kwargs["initialvalue"] in answer.get("1.0", "end")
    with patch.object(simpledialog, "askstring", return_value=reviewed):
        with patch.object(messagebox, "askokcancel", return_value=False) as confirm:
            click("Highlight 2…")
            assert reviewed in confirm.call_args.args[1]
        click("Highlight 2…")
    entry, = [w for w in widgets if w.winfo_class() == "TEntry"]
    entry.insert(0, "Where are the project notes?")
    click("Find evidence")
    assert "revision 1 · line 1" in answer.get("1.0", "end")
    assert "Switchboard project notes" in answer.get("1.0", "end")
    entry.delete(0, "end")
    entry.insert(0, "What is the Latitude target?")
    combo, = [w for w in widgets if w.winfo_class() == "TCombobox"]
    combo.set("V1 roadmap")
    click("Find evidence")
    if os.getenv("SB_TEST_QWEN") == "1":
        deadline = time.monotonic() + 125
        while "Selecting evidence" in answer.get("1.0", "end") and time.monotonic() < deadline:
            time.sleep(.05)
            update()
        assert "Qwen suggestion" in answer.get("1.0", "end"), answer.get("1.0", "end")
    report = answer.get("1.0", "end")
    assert "Shared mentions" in report and "V1 roadmap · revision" in report, report
    tag = next(tag for tag in ("quote0", "quote1")
               if answer.get(*answer.tag_ranges(tag)).strip().startswith("V1 roadmap"))
    title_index = str(answer.tag_ranges(tag)[0]) + " +2c"
    answer.yview(title_index)
    update()
    x, y, width, height = answer.bbox(title_index)
    x, y = x + width // 2, y + height // 2
    assert tag in answer.tag_names(f"@{x+1},{y+1}"), (tag, x, y, report)
    answer.event_generate("<Motion>", x=x+1, y=y+1)
    update()
    assert tag in answer.tag_names("current"), (answer.index("current"), tag, answer.tag_names("current"), report)
    answer.event_generate("<Button-1>", x=x+1, y=y+1)
    update()
    assert root.grab_current() is None
    assert browser.active == "V1 roadmap"
    assert browser.text.get("source.first", "source.last") in report
    click("Close document")
    browser.activate("Sample notes")
    update()
    click("Topics")
    assert not browser.excerpts.winfo_children()
    assert "Source links" in browser.detail.get()
    browser.term.set("PKE")
    click("Evidence")
    assert "Progressive Knowledge" in browser.detail.get()
    browser.term.set("Latitude")
    click("Find")
    assert "7420" in browser.detail.get()
    click("Compare")
    assert "lines" in browser.detail.get()
    click("Remember / review")
    assert "saved" in browser.status.get()
    click("Dark")
    assert browser.p["bg"] != light_background and root.badge.width() == 48
    root.geometry("800x530")
    update()
    click("Hide details")
    click("Show details")
    click("Close document")
    browser.go("Recent")
    assert browser.visible == ["Sample notes","V1 roadmap"]
    browser.go("Favorites")
    assert browser.visible == ["Sample notes"]
    browser.go("Storage")
    click("←")
    assert browser.page == "Favorites"
    click("→")
    assert browser.page == "Storage"
    browser.go("Saved")
    update()
    browser.select("Sample notes")
    assert browser.preview_summary["text"] == reviewed
    click("Saved locally  ›")
    click("Project P  ›")
    assert browser.scope.get()=="Project · Project P"
    browser.organize("new", "Cooling")
    assert "Cooling" in browser.projects
    browser.go("Saved")
    browser.selected = "Sample notes"
    browser.organize("project", "Cooling")
    assert browser.visible == ["Sample notes"]
    browser.organize("tag", "Thermal")
    assert browser.visible == ["Sample notes"]
    for field, term in [("Topics","PKE"),("Everything","restore"),("Summaries","recovery"),("Projects", "cool"), ("Tags", "Thermal"), ("Everything", "enrichment"), ("Contents", "7420")]:
        browser.field.set(field)
        browser.term.set(term)
        click("Search")
        assert browser.visible == ["Sample notes"], field
        assert browser.call("read-document")["State"]=="denied"
    browser.go("Saved")
    update()
    browser.field.set("Everything")
    browser.term.set("PKE")
    checked = []
    actual = browser.search_one
    def observe(*args):
        data = actual(*args)
        checked.append(args[0])
        assert browser.call("read-document")["State"] == "denied"
        root.after_idle(browser.submit.invoke)
        return data
    browser.search_one = observe
    click("Search")
    assert len(checked) == 1 and browser.matches is None and browser.scan_job is None
    browser.search_one = actual
    browser.search_files()
    browser.term.set("Recovery")
    update()
    assert browser.scan_job is None and browser.matches is None
    browser.show_scope("Tag · Thermal")
    with patch.object(browser,"search_one",wraps=browser.search_one) as reads:
        browser.field.set("Summaries")
        browser.term.set("reviewed recovery")
        click("Search")
        assert not reads.called and browser.visible == ["Sample notes"]
        browser.field.set("Topics")
        browser.term.set("PKE")
        click("Search")
        reads.assert_called_once_with("Sample notes","pke","Topics")
    browser.field.set("Contents")
    browser.term.set("PKE")
    click("Search")
    assert browser.visible == []
    browser.field.set("Topics")
    click("Search")
    assert browser.visible == ["Sample notes"]
    click("Open line 2  ›")
    assert "Progressive Knowledge" in browser.text.get("source.first","source.last")
    click("Close document")
    browser.go("Saved")
    browser.field.set("Everything")
    assert browser.dnd
    drop = Path.home() / "Downloads" / "fresh file.txt"
    drop.parent.mkdir()
    drop.write_text("An independent new document")
    # Feed the registered native TkDND handlers a synthetic, already decoded
    # file list. No pointer automation or live file manager is needed.
    invoke = root.tk.call
    target = str(browser.canvas)
    invoke("::tkdnd::generic::SetDroppedData", (str(drop),))
    invoke("::tkdnd::generic::HandleEnter",target,1234,"text/uri-list","text/uri-list","copy","")
    invoke("::tkdnd::generic::HandlePosition",target,1234,"",30,40)
    assert invoke("::tkdnd::generic::HandleDrop",target,1234,"",30,40,0)=="copy"
    update()
    assert drop.name in browser.saved and drop.read_text()=="An independent new document"
    browser.select(drop.name)
    assert "independent" in browser.preview_summary["text"]
    journal = Path.home()/".local/share/switchboard-concepts-lab/private/summaries.jsonl"
    initial = journal.read_bytes().splitlines(keepends=True)
    assert json.loads(initial[-2])["state"] == "pending"
    journal.write_bytes(b"".join(initial[:-1]))
    browser.reload()
    update()
    assert "first summary save" in browser.preview_summary["text"]
    click("Retry summary…")
    assert "independent" in browser.preview_summary["text"]
    assert browser.call("read-document")["State"] == "denied"
    with patch("tkinter.simpledialog.askstring",return_value=None):
        click("Edit")
    assert "independent" in browser.preview_summary["text"]
    with patch("tkinter.simpledialog.askstring",return_value="My project outline."):
        click("Edit")
    assert browser.preview_summary["text"] == "My project outline."
    click("Hide")
    assert browser.preview_summary["text"] == "Summary hidden."
    browser.field.set("Summaries")
    browser.term.set("outline")
    click("Search")
    assert drop.name not in browser.visible
    browser.term.set("")
    browser.select(drop.name)
    click("Restore summary")
    assert browser.preview_summary["text"] == "My project outline."
    # Simulate a failed hide in this temporary lab.
    click("Hide")
    pending = b"".join(journal.read_bytes().splitlines(keepends=True)[:-1])
    journal.write_bytes(pending)
    browser.reload()
    update()
    assert "interrupted" in browser.preview_summary["text"]
    with patch("tkinter.messagebox.askokcancel",return_value=False):
        click("Keep previous…")
    assert journal.read_bytes()==pending
    click("Keep previous…")
    assert browser.preview_summary["text"] == "My project outline."
    assert journal.read_bytes().startswith(pending)
    assert drop.read_text()=="An independent new document"
    with patch("tkinter.simpledialog.askstring",return_value="Long " * 35 + "end."):
        click("Edit")
    assert browser.detail_canvas.yview()[1] < 1
    browser.preview_summary.event_generate("<Button-5>")
    update()
    assert browser.detail_canvas.yview()[0] > 0
    browser.select("Sample notes")
    update()
    assert browser.detail_canvas.yview()[0] == 0
    assert browser.call("read-document")["State"]=="denied"
    browser.new_file()
    update()
    from tkinter import ttk
    dialog, = [w for w in root.winfo_children() if isinstance(w,tk.Toplevel)]
    for w in dialog.winfo_children():
        if isinstance(w,ttk.Entry):
            w.insert(0,"New note")
        if isinstance(w,tk.Text):
            w.insert("end","test content")
        if isinstance(w,ttk.Button) and w["text"]=="Create…":
            w.invoke()
            break
    update()
    assert "New note.txt" in browser.saved
    def no_dialog(*a, **k):
        raise AssertionError("unexpected dialog")
    messagebox.askyesno = messagebox.askokcancel = no_dialog
    old_edit = json.dumps(dict(Token=browser.summary_tokens[browser.saved["Sample notes"]], Action="hide"))
    double("Sample notes")
    assert browser.active=="Sample notes"
    click("Close document")
    assert not browser.active and browser.call("read-document")["State"] == "denied"
    messagebox.askyesno = messagebox.askokcancel = lambda *a, **k: True
    browser.activate("Sample notes")
    doc, = (Path.home()/".local/share/switchboard-concepts-lab/Library").glob("*/notes.md")
    doc.write_text("External revision")
    browser.jump_to_quote({"Line": 2, "Text": "Progressive Knowledge Enrichment preserves source links."})
    update()
    assert not browser.excerpts.winfo_children() and not browser.text.tag_ranges("source")
    assert not browser.detail.get() and browser.entry.instate(["disabled"])
    click("Review change")
    browser.activate("Sample notes")
    assert browser.detail.get() == "External revision"
    click("Close document")
    browser.select("Sample notes")
    assert "out of date" in browser.preview_summary["text"]
    with patch.object(messagebox, "askokcancel", return_value=False):
        click("Refresh summary…")
    assert "out of date" in browser.preview_summary["text"]
    click("Refresh summary…")
    assert "External" in browser.preview_summary["text"]
    assert browser.call("change-description", old_edit)["State"] == "denied"
    browser.close()
    print("Browser navigation, consent, review, comparison and freshness passed.")


if __name__ == "__main__":
    kit = Path(sys.argv[1]).resolve()
    app = runpy.run_path(str(kit / "scripts/rehearse-library.py"))
    ui = runpy.run_path(str(kit / "scripts/library-browser.py"))
    ui["Browser"].run = exercise
    runpy.run_path = lambda *args, **kw: ui
    messagebox.showwarning = lambda *args,**kw: (_ for _ in ()).throw(AssertionError(args))
    messagebox.askyesno = messagebox.askokcancel = messagebox.askyesnocancel = lambda *a, **kw: True
    with tempfile.TemporaryDirectory(dir="/var/tmp") as home:
        os.environ["HOME"] = home
        (Path(home)/".local/share").mkdir(parents=True)
        sys.argv = ["rehearse-library.py", "--concept-lab"]
        app["main"]()
