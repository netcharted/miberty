"""Embed the three shipped skins for file:// use, without a server or build tools."""
from pathlib import Path
import json
import sys

root = Path(__file__).resolve().parent
page = root / "dashboard.html"
html = page.read_text(encoding="utf-8")
skins = [(root / "skins" / (name + ".yaml")).read_text(encoding="utf-8")
         for name in ("enterprise", "homelab", "operator")]
start, end = "/* skins:start */", "/* skins:end */"
prefix, rest = html.split(start)
_, suffix = rest.split(end)
payload = json.dumps(skins, indent=2).replace("<", r"\u003c")
updated = prefix + start + "\n" + payload + "\n" + end + suffix
if "--check" in sys.argv:
    if updated != html:
        raise SystemExit("Embedded skins are stale. Run sync-skins.py.")
else:
    page.write_text(updated, encoding="utf-8")
