"""Check a packaged preview against a fresh private directory on local SSD."""
import contextlib
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile


@contextlib.contextmanager
def launch(kit, home):
    env = dict(os.environ, SB_WINDOW_REHEARSAL="1", SB_PREVIEW_HOME=str(home))
    with subprocess.Popen([str(kit / "preview-core"), "-test.run", "^TestWindowRehearsal$"],
                          cwd=kit / "internal/core", env=env, stdin=subprocess.PIPE,
                          stdout=subprocess.PIPE, text=True) as process:
        def call(action, expected, literal=""):
            process.stdin.write(json.dumps(dict(Action=action, Literal=literal)) + "\n")
            process.stdin.flush()
            line = process.stdout.readline()
            if not line.startswith("{"):
                raise RuntimeError(line + process.stdout.read())
            result = json.loads(line)
            if result["State"] != expected:
                raise RuntimeError((action, result))
            return result

        try:
            yield call
        finally:
            process.stdin.close()
            if process.wait(timeout=10):
                raise RuntimeError("Preview failed")


def verify(kit, base):
    home = base / "switchboard-bundled-preview"
    title = "V1 roadmap"
    with launch(kit, home) as call:
        assert not call("saved", "saved").get("Choices")
        preview = call("preview", "preview", title)
        call("import", "pending", preview["Confirmation"])
        saved = call("saved", "saved")["Choices"]
        assert list(saved) == [title]
        call("read-document", "denied")
        call("concepts", "denied")
        call("evidence", "denied", "Latitude")
        call("approve", "ready")
        assert "Latitude 7420" in call("concepts", "concepts")["Text"]
        hit = call("evidence", "evidence", "What is the target for 7420?")
        assert "Latitude" in hit["Text"] and hit["Line"] > 0
        call("find", "found", "Latitude")
        passage = call("open", "opened")
    manifest = home / "projects/p/project.json"
    evidence = home / "private/import.jsonl"
    before = manifest.read_bytes(), evidence.read_bytes()
    with launch(kit, home) as call:
        assert call("saved", "saved")["Choices"] == saved
        call("find", "denied", "Latitude")
        call("preview", "pending", title)
        call("open", "denied")
        call("read-document", "denied")
        call("concepts", "denied")
        call("evidence", "denied", "Latitude")
        call("approve", "ready")
        assert "Latitude 7420" in call("concepts", "concepts")["Text"]
        hit = call("evidence", "evidence", "What is the target for 7420?")
        assert "Latitude" in hit["Text"] and hit["Line"] > 0
        call("find", "found", "Latitude")
        assert call("open", "opened") == passage
        copy, = (home / "Library").glob("*/roadmap.md")
        original = copy.read_bytes()
        full = call("read-document", "document")
        assert full["Revision"] == 1 and full["Text"].encode() == original
        assert len(full["Excerpts"]) == 2
        for quote in full["Excerpts"]:
            assert quote["Text"] in full["Text"].split("\n")[quote["Line"]-1]
        copy.write_bytes(b"Changed outside Switchboard")
        stale = call("read-document", "unavailable")
        assert not stale["Text"] and "Excerpts" not in stale
        for action in ("open", "check", "find", "concepts", "evidence"):
            result = call(action, "changed", "Latitude")
            assert result["Text"] == "" and result["Line"] == 0
        assert copy.read_bytes() == b"Changed outside Switchboard"
        held = copy.with_suffix(".held")
        copy.rename(held)
        call("check", "missing")
        call("find", "missing", "Latitude")
        assert not copy.exists()
        copy.symlink_to(held)
        call("check", "unavailable")
        copy.rename(copy.with_suffix(".link"))
        copy.write_bytes(original)
        call("check", "current")
        call("open", "denied")
        call("find", "found", "Latitude")
        assert call("open", "opened") == passage
        call("revoke", "ended")
        call("check", "denied")
        call("read-document", "denied")
        call("concepts", "denied")
        call("open", "denied")
    assert before == (manifest.read_bytes(), evidence.read_bytes())
    assert len(list((home / "Library").iterdir())) == 1
    with launch(kit, home) as call:
        call("preview", "pending", title)
        call("approve", "ready")
        call("prepare-kate", "denied")
        call("review-revision", "denied")
        call("find", "found", "Latitude")
        copy.write_bytes(b"First edit")
        token = call("review-revision", "revision")["Confirmation"]
        copy.write_bytes(b"Second edit")
        call("confirm-revision", "denied", token)
        call("open", "denied")
        token = call("review-revision", "revision")["Confirmation"]
        call("check", "changed")
        call("confirm-revision", "denied", token)
        token = call("review-revision", "revision")["Confirmation"]
        call("confirm-revision", "registered", token)
        call("confirm-revision", "denied", token)
        call("find", "denied", "Second")
        assert copy.read_bytes() == b"Second edit"
    with launch(kit, home) as call:
        state = call("saved", "saved")
        assert state["Choices"] == saved and not state.get("Review")
        assert state["Storage"]["Documents"] == len(b"Second edit")
        assert state["Storage"]["Records"] >= (home / "catalog.db").stat().st_size
        call("preview", "pending", title)
        call("approve", "ready")
        call("check", "current")
        call("evidence", "no-concepts", "Latitude")
        assert call("read-document", "document")["Revision"] == 2
        call("find", "found", "Second")
        assert "Second edit" in call("open", "opened")["Text"]
    # Simulate a durable registry commit with only the intent journaled.
    journal = evidence.read_bytes()
    assert journal.startswith(before[1])
    evidence.rename(evidence.with_suffix(".complete"))
    evidence.write_bytes(b"".join(journal.splitlines(keepends=True)[:-1]))
    evidence.chmod(0o600)
    with launch(kit, home) as call:
        state = call("saved", "saved")
        assert state["Review"] and not state.get("Choices") and "Storage" not in state
        call("preview", "review", title)
        assert copy.read_bytes() == b"Second edit"
    evidence.rename(evidence.with_suffix(".held"))
    with launch(kit, home) as call:
        state = call("saved", "saved")
        assert state["Review"] and not state.get("Choices") and "Storage" not in state
        call("preview", "review", title)
        call("import", "denied")
    assert not evidence.exists()
    print("Six launches passed, including consent, changed and missing files, alias refusal and missing receipts.")


def compare_documents(kit, base):
    home = base / "switchboard-bundled-preview"
    with launch(kit, home) as call:
        for title in ("Sample notes", "V1 roadmap"):
            preview = call("preview", "preview", title)
            call("import", "pending", preview["Confirmation"])
            if title == "Sample notes":
                call("switch", "empty")
        call("prepare-comparison", "denied", "Sample notes")
        call("approve", "ready")
        call("prepare-comparison", "denied", "V1 roadmap")

        def prepare():
            return call("prepare-comparison", "comparison", "Sample notes")["Confirmation"]

        token = prepare()
        call("check", "current")
        call("compare", "denied", token)
        call("compare", "denied", "invented")
        token = prepare()
        assert "Latitude 7420" in call("compare", "shared", token)["Text"]
        call("compare", "denied", token)
        token = prepare()
        second, = (home / "Library").glob("*/notes.md")
        second.write_bytes(b"Changed outside Switchboard")
        assert not call("compare", "unavailable", token)["Text"]
        call("check", "current")
        token = prepare()
        call("revoke", "ended")
        call("compare", "denied", token)
    print("Comparison passed, including separate consent, cancellation, replay and stale evidence.")


def remember(kit,base):
    home = base / "switchboard-concepts-lab"
    title = "Sample notes"
    with launch(kit,home) as call:
        proposal = call("preview", "preview", title)
        call("import","pending",proposal["Confirmation"])
        call("memory","denied")
        call("approve","ready")
        stale = call("memory","remember")["Confirmation"]
        call("check","current")
        call("confirm-memory","denied",stale)
        save = call("memory","remember")["Confirmation"]
        call("confirm-memory","recorded",save)
        call("confirm-memory","denied",save)
        link, = call("memory","remembered")["Links"]
        assert "proposed" in link["Label"]
        call("confirm-memory","recorded",link["Accept"])
        call("revoke","ended")
        call("memory","denied")
    with launch(kit,home) as call:
        call("preview","pending",title)
        call("approve","ready")
        link, = call("memory","remembered")["Links"]
        assert "accepted" in link["Label"]
        call("confirm-memory","recorded",link["Reject"])
    with launch(kit,home) as call:
        call("preview","pending",title)
        call("approve","ready")
        state = call("memory","remembered")
        assert "rejected" in state["Links"][0]["Label"] and "2 review events" in state["Text"]
        copy, = (home / "Library").glob("*/notes.md")
        original = copy.read_bytes()
        copy.write_bytes(b"New revision with backup and recovery.")
        call("confirm-memory","unavailable",state["Forget"])
        call("memory","unavailable")
        copy.write_bytes(original)
        state = call("memory","remembered")
        call("confirm-memory","recorded",state["Forget"])
        call("memory","remember")
        assert original == copy.read_bytes()
        copy.write_bytes(b"Second edit with backup and recovery.")
        token = call("review-revision", "revision")["Confirmation"]
        call("confirm-revision", "registered", token)
        call("save-description", "denied")
    with launch(kit, home) as call:
        state = call("saved", "saved")
        asset = state["Choices"][title]
        assert state["SummaryIssues"][asset] == "stale"
        assert asset not in state.get("Descriptions", {})
        assert asset not in state.get("SummaryTokens", {})
        call("save-description", "denied")
        call("preview","pending",title)
        call("approve","ready")
        call("find","found","Second")
        call("memory","remember")
        copy.write_bytes(b"Unregistered third edit")
        call("save-description", "unavailable")
        copy.write_bytes(b"Second edit with backup and recovery.")
        call("save-description", "described")
        call("switch", "empty")
        call("read-document", "denied")
    with launch(kit, home) as call:
        assert "Second" in call("saved", "saved")["Descriptions"][asset]
    print("Concept lab passed save, cancellation, restart, correction, stale refusal and forget.")


def organize(kit,base):
    home = base / "switchboard-concepts-lab"
    sources = base/"drop"
    sources.mkdir()
    path = sources/"test document.txt"
    path.write_text("test material")
    alias = sources/"alias.txt"
    alias.symlink_to(path)
    with launch(kit,home) as call:
        call("drop","denied",str(alias))
        call("drop","denied",str(sources))
        first = call("drop","preview",str(path))
        path.write_text("edited material")
        call("import","denied",first["Confirmation"])
        token = call("drop","preview",str(path))["Confirmation"]
        call("import","pending",token)
        call("read-document","denied")
        call("switch","empty")
        saved = call("saved","saved")["Choices"]
        asset = saved[path.name]
        call("save-description","denied")
        call("preview","pending",path.name)
        call("save-description","denied")
        call("prepare-kate","denied")
        request = json.dumps(dict(Field="Topics",Query="restore"))
        call("browse","denied",request)
        call("approve","ready")
        assert not call("browse","searched",request)["Text"]
        call("save-description","described")
        call("switch","empty")
        call("read-document","denied")
        listing = call("saved","saved")
        assert "edited" in listing["Descriptions"][asset]
        def change(action, text="", state="updated", token=None):
            if token is None:
                token = call("saved","saved")["SummaryTokens"][asset]
            call("change-description",state,json.dumps(dict(Token=token,Action=action,Text=text)))
        original_token = listing["SummaryTokens"][asset]
        for invalid in ("", "   ", "ab\nc", "a"*181, "a\u202eb"):
            change("edit",invalid,"denied")
        change("restore",state="denied")
        change("edit","These are material test notes.")
        change("hide",state="denied",token=original_token)
        change("hide")
        change("edit","Blocked.","denied")
        assert asset not in call("saved","saved").get("Descriptions",{})
        call("read-document","denied")
        call("drop","duplicate",str(path))
        call("new-project","views",json.dumps(dict(Name="Cooling")))
        call("new-project","denied",json.dumps(dict(Name="cooling")))
        call("organize","denied",json.dumps(dict(Kind="tag",Name="Test",Asset="unknown")))
        for kind,name in [("project","Cooling"),("tag","Thermal")]:
            value = json.dumps(dict(Kind=kind,Name=name,Asset=asset))
            call("organize","views",value)
            call("organize","views",value)
        assert path.read_text()=="edited material"
    with launch(kit,home) as call:
        assert call("saved","saved")["Choices"]==saved
        assert asset not in call("saved","saved").get("Descriptions",{})
        change("restore")
        assert call("saved","saved")["Descriptions"][asset] == "These are material test notes."
        views=call("views","views")["Views"]
        assert len(views["Links"])==2 and views["Tags"]==["Thermal"]
        assert views["Projects"]["Cooling"].startswith("lab-")
        call("preview","pending",path.name)
        call("read-document","denied")
        call("approve","ready")
        assert call("read-document","document")["Text"]=="edited material"
        assert call("browse","searched",json.dumps(dict(Field="Contents",Query="edited")))["Text"]=="edited material"
        call("browse","denied",json.dumps(dict(Field="Topics",Query="PKE",Sample="Sample notes")))
        saved_copy, = (home / "Library").glob("*/test document.txt")
        saved_copy.write_text("PKE")
        stale = call("browse","unavailable",json.dumps(dict(Field="Topics", Query="PKE")))
        assert not stale["Text"] and not stale.get("Topic") and not stale["Line"]
        call("switch","empty")
        call("read-document","denied")
    print("Verified import refusal, unchanged originals, project and tag persistence and access expiry.")


def interrupted_summary(kit, base):
    home = base / "switchboard-concepts-lab"
    (base / "source").mkdir()
    path = base / "source/project.txt"
    path.write_text("# Cooling system")
    journal = home / "private/summaries.jsonl"

    def interrupt():
        # Disposable fixture only. Simulate exit between Begin and Complete.
        lines = journal.read_bytes().splitlines(keepends=True)
        assert json.loads(lines[-2])["state"] == "pending"
        assert json.loads(lines[-1])["state"] == "completed"
        journal.write_bytes(b"".join(lines[:-1]))

    def change(action, expected="updated", token=None):
        token = token or call("saved","saved")["SummaryTokens"][asset]
        call("change-description",expected,json.dumps(dict(Token=token,Action=action)))

    with launch(kit,home) as call:
        call("import","pending",call("drop","preview",str(path))["Confirmation"])
        call("approve","ready")
        call("save-description","described")
        call("switch","empty")
        asset = call("saved","saved")["Choices"][path.name]
    interrupt()
    with launch(kit,home) as call:
        assert call("saved","saved")["SummaryIssues"][asset] == "unfinished"
        call("save-description","denied")
        call("preview","pending",path.name)
        call("approve","ready")
        call("save-description","described")
        call("switch","empty")
        change("hide")
        change("restore")
    interrupt()
    with launch(kit,home) as call:
        listing = call("saved","saved")
        assert listing["SummaryIssues"][asset] == "interrupted-hidden"
        assert asset not in listing.get("Descriptions",{})
        old = listing["SummaryTokens"][asset]
        change("restore","denied")
        change("keep-previous")
    interrupt()
    with launch(kit,home) as call:
        change("keep-previous")
        change("keep-previous","denied",old)
        assert asset not in call("saved","saved").get("Descriptions",{})
        change("restore")
        call("read-document","denied")
    with launch(kit,home) as call:
        assert "Cooling system" in call("saved","saved")["Descriptions"][asset]
    damaged = journal.read_bytes()+b"{"
    journal.write_bytes(damaged)
    with launch(kit,home) as call:
        listing = call("saved","saved")
        assert listing["SummaryIssues"][asset] == "unavailable"
        assert not listing.get("SummaryTokens") and not listing.get("Descriptions")
        change("keep-previous","denied",old)
    assert journal.read_bytes() == damaged and path.read_text()=="# Cooling system"
    print("Summary retry, recovery interruption, visibility and damaged records passed.")


def librarian(kit, base):
    home = base / "switchboard-concepts-lab"
    with launch(kit, home) as call:
        for title in ("V1 roadmap", "Sample notes"):
            preview = call("preview", "preview", title)
            call("import", "pending", preview["Confirmation"])
            if title == "V1 roadmap":
                call("switch", "empty")
        summary = json.dumps(dict(Qwen=True))
        call("librarian", "denied", summary)
        call("approve", "ready")
        call("librarian", "denied", json.dumps(dict(Question="a"*513)))
        empty = call("librarian", "answer", json.dumps(dict(Question="zzzzz", Qwen=True)))
        assert not empty["Answer"]["Quotes"]
        keyword = json.dumps(dict(Question="Where are the project notes?", Qwen=True))
        single = call("librarian", "answer", keyword)["Answer"]
        assert single["Quotes"] == [dict(Line=1, Revision=1, Second=False, Text="Switchboard project notes")]
        assert single["Method"] == "Topic and keyword matches"
        assert not call("librarian", "answer", json.dumps(dict(Question="What is the?")))["Answer"]["Quotes"]
        selection = call("librarian", "selection", summary)["Selection"]
        assert selection["Task"] == "highlights" and len(selection["Candidates"]) == 3
        fallback = call("finish-librarian", "answer", "[2,2]")["Answer"]
        assert fallback["Method"] == "Source order"
        assert [q["Line"] for q in fallback["Quotes"]] == [2, 3]
        call("finish-librarian", "denied", "[0,2]")
        call("librarian", "selection", summary)
        picked = call("finish-librarian", "answer", "[2,0]")["Answer"]
        assert [q["Line"] for q in picked["Quotes"]] == [2, 4]
        assert "Reused" in call("librarian", "answer", summary)["Answer"]["Method"]
        call("revoke", "ended")
        call("switch", "empty")
        call("preview", "pending", "Sample notes")
        call("approve", "ready")
        call("librarian", "selection", summary)
        call("check", "current")
        call("finish-librarian", "denied", "[0,2]")

        def pair(question):
            token = call("prepare-comparison", "comparison", "V1 roadmap")["Confirmation"]
            return json.dumps(dict(Question=question, Session=token, Qwen=True))

        query = pair("Latitude")
        call("librarian", "selection", query)
        report = call("finish-librarian", "answer", "[1]")["Answer"]
        assert report["Shared"] and [q["Second"] for q in report["Quotes"]] == [True, False]
        call("librarian", "denied", query)
        call("librarian", "selection", pair("What is the Latitude target?"))
        second, = (home / "Library").glob("*/roadmap.md")
        second.write_text("Externally changed")
        call("finish-librarian", "unavailable", "[0]")
        call("librarian", "selection", summary)
        first, = (home / "Library").glob("*/notes.md")
        first.write_text("Externally changed")
        call("finish-librarian", "unavailable", "[0,1]")
    print("Librarian consent, fallback, reuse, replay and both revision checks passed.")


def reviewed_summary(kit, base):
    home = base / "switchboard-concepts-lab"
    src = base / "source/review.txt"
    src.parent.mkdir()
    original = "The moon is blue.\nRecovery needs testing.\nKeep original files."
    src.write_text(original)
    journal = home / "private/summaries.jsonl"

    def request(answer, text="Review recovery."):
        return json.dumps(dict(Confirmation=answer["Confirmation"], Text=text))

    with launch(kit, home) as call:
        token = call("drop", "preview", str(src))["Confirmation"]
        call("import", "pending", token)
        call("approve", "ready")
        draft = call("librarian", "answer", "{}")
        assert not draft["Text"]
        assert not call("librarian", "answer", '{"Question":"Recovery"}').get("Confirmation")
        call("accept-summary", "denied", request(draft))
        draft = call("librarian", "answer", "{}")
        call("accept-summary", "denied", request(draft, "bad\ntext"))
        call("accept-summary", "denied", request(draft))
        call("librarian", "selection", '{"Qwen":true}')
        draft = call("finish-librarian", "answer", "[0,2]")
        assert not draft["Text"]
        call("accept-summary", "updated", request(draft))
        call("accept-summary", "denied", request(draft))
    with launch(kit, home) as call:
        listing = call("saved", "saved")
        asset = listing["Choices"][src.name]
        assert listing["Descriptions"][asset] == "Review recovery."

        def open_review():
            call("preview", "pending", src.name)
            call("approve", "ready")
            return call("librarian", "answer", "{}")

        def visibility(action):
            call("switch", "empty")
            listing = call("saved", "saved")
            token = listing["SummaryTokens"][asset]
            call("change-description", "updated", json.dumps(dict(Token=token, Action=action)))

        draft = open_review()
        assert draft["Text"] == "Review recovery."
        call("accept-summary", "updated", request(draft, "Keep the originals."))
        visibility("hide")
        assert not open_review().get("Confirmation")
        visibility("restore")
        draft = open_review()
        assert draft["Text"] == "Keep the originals."
        before = journal.read_bytes()
        managed, = (home / "Library").glob("*/review.txt")
        assert managed.read_text() == original
        managed.write_text("Changed during review.")
        call("accept-summary", "unavailable", request(draft))
        assert journal.read_bytes() == before and src.read_text() == original
    print("Verified reviewed highlights, restart, replay, visibility and changed source.")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory(dir="/var/tmp") as temp:
        reviewed_summary(Path(sys.argv[1]).resolve(), Path(temp))
    with tempfile.TemporaryDirectory(dir="/var/tmp") as temp:
        librarian(Path(sys.argv[1]).resolve(), Path(temp))
    with tempfile.TemporaryDirectory(dir="/var/tmp") as temp:
        interrupted_summary(Path(sys.argv[1]).resolve(), Path(temp))
    with tempfile.TemporaryDirectory(dir="/var/tmp") as temp:
        verify(Path(sys.argv[1]).resolve(), Path(temp))
    with tempfile.TemporaryDirectory(dir="/var/tmp") as temp:
        compare_documents(Path(sys.argv[1]).resolve(), Path(temp))
    with tempfile.TemporaryDirectory(dir="/var/tmp") as temp:
        remember(Path(sys.argv[1]).resolve(), Path(temp))
    with tempfile.TemporaryDirectory(dir="/var/tmp") as temp:
        organize(Path(sys.argv[1]).resolve(), Path(temp))
