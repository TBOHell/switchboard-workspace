"""Run only in the throwaway KWin session created by verify-kate.sh."""
import hashlib
import json
import os
import shutil
import sqlite3
from pathlib import Path
import runpy
import subprocess
import sys
import time
import tkinter as tk
from tkinter import messagebox

home = Path.home()
if (not home.name.startswith("sb-virtual-") or home.parent != Path("/var/tmp")
        or os.environ.get("XDG_RUNTIME_DIR") != str(home/"runtime")
        or "WAYLAND_DISPLAY" in os.environ or not (home/"isolated").is_file()):
    raise RuntimeError("Requires a fresh private virtual session")
kit = Path(sys.argv[1]).resolve()
app = runpy.run_path(str(kit/"scripts/rehearse-library.py"))
ui = runpy.run_path(str(kit/"scripts/library-browser.py"))
(home/".local/share").mkdir(parents=True,exist_ok=True)
suffix = sys.argv[2]
assert suffix in ("md","txt")
source = home/"Downloads"/("Test #1 & 50%."+suffix)
source.parent.mkdir(exist_ok=True)
source.write_text("Original text for a disposable test.")

def xdo(*args):
    return subprocess.check_output(["xdotool",*args],text=True,timeout=5).strip()

def exercise(browser):
    root = browser.root
    errors = []
    root.report_callback_exception = lambda kind, value, trace: errors.append(value)

    def wait_for(predicate):
        end = time.monotonic()+10
        while time.monotonic()<end:
            root.update()
            if errors:
                raise errors[0]
            if predicate():
                return
            time.sleep(0.08)
        raise AssertionError((predicate.__name__,browser.status.get(),xdo("getactivewindow","getwindowname")))

    root.update()
    assert browser.import_one(source)
    browser.select(source.name)
    original_id = browser.saved[source.name]
    browser.organize("tag","Trial")
    browser.select(source.name)
    root.update()
    app_window = xdo("search","--onlyvisible","--name","Switchboard").splitlines()[-1]
    xdo("windowactivate","--sync",app_window)
    messagebox.askokcancel = lambda *a,**kw:False
    browser.edit_in_kate()
    assert browser.active == source.name and not browser.editor_file
    challenge = browser.call("prepare-kate")
    assert challenge["State"]=="kate"
    browser.call("cancel")
    assert browser.call("confirm-kate",challenge["Confirmation"])["State"]=="denied"
    def confirm(title, text, **kw):
        assert title=="Edit in Kate?" and source.name in text and "revision 1" in text
        return True
    messagebox.askokcancel=confirm
    browser.editor.invoke()
    assert browser.editor_file == source.name, browser.status.get()
    wait_for(lambda: source.name in xdo("getactivewindow","getwindowname"))
    window=xdo("getactivewindow")
    title=xdo("getwindowname",window)
    print("Editor",title,flush=True)
    assert source.name in title
    pid=xdo("getwindowpid",window)
    process=Path("/proc")/pid
    assert (process/"exe").resolve()==Path("/usr/bin/kate")
    assert b"SB_PREVIEW_HOME=" not in (process/"environ").read_bytes()
    for fd in (process/"fd").iterdir():
        try:
            name=os.readlink(fd)
        except FileNotFoundError:
            continue
        assert "catalog.db" not in name and "/private/" not in name and not name.endswith("switchboard-concepts-lab")
    copy,=(home/".local/share/switchboard-concepts-lab/Library").glob("*/*."+suffix)
    assert copy.name==source.name and copy.read_bytes()==source.read_bytes()
    assert xdo("getactivewindow")==window
    xdo("key","ctrl+a")
    xdo("type","--delay","12","Updated notes for review.")
    xdo("key","ctrl+s")
    wait_for(lambda: copy.read_text().strip()=="Updated notes for review.")
    print("Saved",flush=True)
    xdo("windowactivate","--sync",app_window)
    wait_for(lambda: browser.review.winfo_ismapped())
    assert not browser.detail.get() and not browser.excerpts.winfo_children()
    assert browser.call("check")["State"]=="changed"
    messagebox.askyesno=lambda *a,**kw:False
    browser.review.invoke()
    assert browser.call("check")["State"]=="changed"
    assert browser.call("prepare-kate")["State"]=="unavailable"
    browser.leave_reader()
    browser.select(source.name)
    assert "out of date" in browser.preview_summary["text"]
    browser.activate(source.name)
    messagebox.askyesno=lambda *a,**kw:True
    browser.review.invoke()
    assert not browser.active and browser.saved[source.name]==original_id
    assert "Tag · Trial" in browser.memberships(source.name)
    assert browser.call("read-document")["State"]=="denied"
    browser.activate(source.name)
    assert browser.reader_revision==2 and browser.detail.get().strip()=="Updated notes for review."
    assert source.read_text()=="Original text for a disposable test."
    browser.close()
    xdo("windowactivate","--sync",window)
    xdo("key","ctrl+q")
    for _ in range(100):
        if not process.exists():
            break
        time.sleep(0.05)
    assert not process.exists(), "Kate did not exit cleanly"
    print("Kate save, focus return, review refusal, revision 2, identity, tag and unchanged original.",flush=True)

ui["Browser"].run=exercise
runpy.run_path=lambda *a,**kw:ui
messagebox.askokcancel=lambda *a,**kw:True
messagebox.showwarning=lambda *a,**kw: (_ for _ in ()).throw(AssertionError(a))
sys.argv=["rehearse-library.py","--concept-lab"]
app["main"]()

# Both applications are closed. Verify an independent, isolated copy with
# standard library readers only. This is a synthetic same-disk drill.
lab=home/".local/share/switchboard-concepts-lab"
assert not (lab/"catalog.db-wal").exists()
restored=shutil.copytree(lab,home/"recovery",symlinks=True)
assert not any(item.is_symlink() for item in restored.rglob("*"))
with sqlite3.connect((restored/"catalog.db").as_uri()+"?mode=ro&immutable=1",uri=True) as db:
    assert db.execute("PRAGMA integrity_check").fetchone()==("ok",)
    rows=db.execute("SELECT asset_id, previous_sequence, relative_path, sha256 FROM asset_registrations ORDER BY position").fetchall()
    first,second=rows
    assert first[0]==second[0] and first[1]==0 and second[1]==1
    item,=(restored/"Library").glob("*/*."+suffix)
    assert item.relative_to(restored/"Library").as_posix()==second[2]
    assert hashlib.sha256(item.read_bytes()).digest()==second[3]
    assert hashlib.sha256(source.read_bytes()).digest()==first[3]
    receipt=json.loads((restored/"private/import.jsonl").read_text().splitlines()[-1])["result"]["Registered"]
    assert bytes(receipt["Asset"])==second[0] and receipt["Sequence"]==2
    tag=json.loads((restored/"private/organization.jsonl").read_text().splitlines()[-1])["result"]
    assert tag["Asset"]==second[0].hex() and tag["Name"]=="Trial"
print("PASS Kate save and independent recovery for "+suffix)
