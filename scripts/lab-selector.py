"""Optional Linux trial. Only the bounded request crosses into the sandbox."""
import json
from pathlib import Path
import subprocess
import sys


def start_selection(kit):
    trial = kit.parent / "qwen-trial"
    python = Path(sys.executable).resolve()
    return subprocess.Popen([
        "/usr/bin/bwrap", "--die-with-parent", "--unshare-all", "--new-session",
        "--ro-bind", "/usr/lib", "/usr/lib", "--symlink", "usr/lib", "/lib",
        "--symlink", "usr/lib", "/lib64", "--ro-bind", python, python,
        "--proc", "/proc", "--dev", "/dev", "--tmpfs", "/tmp",
        "--ro-bind", trial / "runtime", "/build/qwen-trial/runtime",
        "--ro-bind", trial / "model.gguf", "/build/qwen-trial/model.gguf",
        "--ro-bind", kit / "scripts/qwen-trial.py", "/scripts/qwen-trial.py",
        python, "-I", "/scripts/qwen-trial.py"],
        env={"LC_ALL": "C.UTF-8", "HOME": "/tmp"}, stdin=subprocess.PIPE,
        stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)


def select(process, request):
    try:
        raw, _ = process.communicate(json.dumps(request).encode(), timeout=115)
        if process.returncode == 0 and len(raw) <= 64:
            return raw.decode("ascii")
    except (OSError, UnicodeError, subprocess.TimeoutExpired):
        process.kill()
        process.wait()
    return ""
