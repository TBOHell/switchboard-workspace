"""Visual tokens shared by the browser and the classic sample window."""
from pathlib import Path
import tkinter as tk
from tkinter import font, ttk

# The owner-supplied mark is used unchanged for the launcher and window.
ICON = Path(__file__).resolve().parents[1] / "assets" / "switchboard-rounded.png"
LIGHT = dict(bg="#f9faef", rail="#e9ede0", ink="#1e302d", sub="#384c45", edge="#b9c4b3",
             active="#cfdbbf", teal="#24463b", button="#304941", accent="#526c5b",
             fold="#a9bca2", paper="#f4fadf", mast="#293b38", wordmark="#f3f9da")
DARK = dict(bg="#273734", rail="#202e2c", ink="#f2f7df", sub="#d1dbc3", edge="#52645b",
            active="#445b50", teal="#e6f2c8", button="#dbe8bc", accent="#cad7b3",
            fold="#859881", paper="#2b4037", mast="#192825", wordmark="#f3f9da")


def install(root):
    # Fontconfig exposes the light face as a family on Linux.
    family = "Noto Serif Light"
    if "Noto Serif" not in font.families(root):
        family = "DejaVu Serif"
    for name in ("TkDefaultFont", "TkTextFont", "TkMenuFont", "TkHeadingFont"):
        font.nametofont(name, root=root).configure(family=family, size=11, weight="normal")
    root.option_add("*Font", (family, 11))
    root.option_add("*TCombobox*Listbox.font", (family, 11))
    root.mark = tk.PhotoImage(master=root, file=str(ICON))
    root.badge = root.mark.subsample(15)
    root.iconphoto(True, root.mark, root.badge)
    return family


def apply(root, palette, family):
    p = palette
    style = ttk.Style(root)
    if style.theme_use() != "clam":
        style.theme_use("clam")
    style.configure(".", background=p["rail"], foreground=p["ink"], font=(family, 11),
                    bordercolor=p["edge"], lightcolor=p["edge"], darkcolor=p["edge"],
                    focuscolor=p["accent"], troughcolor=p["rail"], arrowcolor=p["ink"])
    style.configure("TButton", background=p["active"], padding=(7, 5))
    style.map("TButton", background=[("active",p["edge"])], foreground=[("disabled",p["sub"])])
    for item in ("TCombobox","TEntry"):
        style.configure(item, fieldbackground=p["bg"], foreground=p["ink"],
                        insertcolor=p["ink"], padding=4, background=p["rail"])
        style.map(item, fieldbackground=[("readonly",p["bg"])],
                  foreground=[("readonly",p["ink"])], background=[("active",p["active"])],
                  selectbackground=[("readonly",p["bg"])], selectforeground=[("readonly",p["ink"])])
    style.configure("Vertical.TScrollbar", background=p["edge"], gripcount=0, arrowsize=12)
    style.map("Vertical.TScrollbar", background=[("active",p["accent"])])
    for name, key in (("background","bg"),("foreground","ink"),("selectBackground","active"),
                      ("selectForeground","ink"),("insertBackground","ink")):
        root.option_add("*"+name, p[key])
    root.configure(bg=p["rail"])
