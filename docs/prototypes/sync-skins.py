"""Embed the three shipped skins in both the offline prototype and live dashboard."""
from pathlib import Path
import json
import sys

root = Path(__file__).resolve().parent
skins = [(root / "skins" / (name + ".yaml")).read_text(encoding="utf-8")
         for name in ("enterprise", "homelab", "operator")]
start, end = "/* skins:start */", "/* skins:end */"
payload = json.dumps(skins, indent=2).replace("<", r"\u003c")
for page in (root / "dashboard.html", root.parents[1] / "internal/httpapi/web/skins.js"):
    html = page.read_text(encoding="utf-8")
    prefix, rest = html.split(start)
    _, suffix = rest.split(end)
    updated = prefix + start + "\n" + payload + "\n" + end + suffix
    if "--check" in sys.argv:
        if updated != html:
            raise SystemExit("Embedded skins are stale. Run sync-skins.py.")
    else:
        page.write_text(updated, encoding="utf-8")
