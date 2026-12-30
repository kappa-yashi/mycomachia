"""Builds dist/Mycomachia.html: the whole game in one file that opens from the disk.
The rules, opponent and models (WebAssembly), pictures, music and fonts all go inside; nothing is loaded from outside.

python web/build.py            the game
python web/build.py --test     the same with the hooks that tests use, as dist/test.html
"""
import base64, os, re, sys

here = os.path.dirname(os.path.abspath(__file__))
root = os.path.dirname(here)
test = "--test" in sys.argv


def b(path):
    with open(os.path.join(here, path), "rb") as f:
        return base64.b64encode(f.read()).decode()


with open(os.path.join(here, "game.html"), encoding="utf-8") as f:
    s = f.read()


def swap(old, new):
    global s
    if s.count(old) != 1:
        sys.exit(f"game.html changed; expected once: {old[:70]}")
    s = s.replace(old, new)


swap("@@WASM@@", b("../blood/kinoko.wasm"))
if not test:
    s = re.sub(r"/\*TEST\*/.*?/\*END\*/", "", s, flags=re.S)
    s = s.replace("&&!window.__hold", "").replace("window.__ready=true;", "").replace("window.__pic=true", "")

# fonts
s, n = re.subn(r'<link rel="stylesheet" href="https://fonts[^>]*>', "", s)
face = lambda name, weight, file: "@font-face{font-family:'%s';font-weight:%d;src:url(data:font/woff2;base64,%s) format('woff2')}" % (name, weight, b("fonts/" + file))
s = s.replace("<style>", "<style>\n" + face("Alegreya", 500, "alegreya-latin-500-normal.woff2") + face("Alegreya", 700, "alegreya-latin-700-normal.woff2") + face("Alegreya SC", 700, "alegreya-sc-latin-700-normal.woff2") + "\n", 1)

# the large pieces wait as text until they are needed
packs = "".join(f'<script type="text/plain" id="k-{i}">{b(p)}</script>\n' for i, p in (("day", "img/day.webp"), ("night", "img/night.webp"), ("forest", "music/forest-ambience.mp3"), ("sirens", "music/sirens-in-darkness.mp3")))
i = s.index('<canvas id="c"')
s = s[:i] + packs + s[i:]
swap("const r=await fetch(`img/${n}${phone?'-small':''}.webp`);if(!r.ok)throw Error('img');return picture(await r.blob())", "return picture(unpack(n,'image/webp'))")
swap("const wood=", "const unpack=(n,type)=>new Blob([Uint8Array.from(atob($('k-'+n).textContent),c=>c.charCodeAt(0))],{type});\nconst wood=")
swap("new Audio(SONG[k])", "new Audio(SONG[k]=SONG[k].startsWith('blob:')?SONG[k]:URL.createObjectURL(unpack(k,'audio/mpeg')))")
s = re.sub(r"img/([a-z-]+)\.webp", lambda m: "data:image/webp;base64," + b(m[0]), s)

os.makedirs(os.path.join(root, "dist"), exist_ok=True)
out = os.path.join(root, "dist", "test.html" if test else "Mycomachia.html")
with open(out, "w", encoding="utf-8", newline="\n") as f:
    f.write(s)
print(out, len(s) // 1000, "KB")
