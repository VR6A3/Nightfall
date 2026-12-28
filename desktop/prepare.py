"""Verify the published v1.1 archive and assemble the editable Nightfall UI."""
from hashlib import sha256
from io import BytesIO
from pathlib import Path
import re
import sys
from zipfile import ZipFile, ZIP_DEFLATED

RELEASE = '0985373d4779b784b1f7c6c302f9b47dfd06b3f463541f68582c8129dcf2c07f'
UI = '835ebd5de0a378e91fbe427c0ee163c7ad4aade0c88acfdaec194f01fa8e37d1'
root = Path(__file__).resolve().parent
archive = Path(sys.argv[1]).read_bytes()
if sha256(archive).hexdigest() != RELEASE:
    raise SystemExit('Expected Nightfallv1.1.zip from release 1.1.0')
exe = ZipFile(BytesIO(archive)).read('Nightfall.exe')
# v1.1 embeds a single ZIP with an empty end-record comment.
start = 2939616
end = exe.index(b'PK\x05\x06', start) + 22
original = ZipFile(BytesIO(exe[start:end])).read('index.html')
if sha256(original).hexdigest() != UI:
    raise SystemExit('Unexpected embedded UI')
media = re.search(rb'(<script type="application/octet-stream" id="nf-media-0">.*?</script>)(?=\s*<script>)', original, re.S)
if not media:
    raise SystemExit('Embedded media missing')
marker = b'<!-- NIGHTFALL_MEDIA -->'
template = (root / 'ui.html').read_bytes().replace(b'\r\n', b'\n')
if template.count(marker) != 1:
    raise SystemExit('Expected one media marker')
html = template.replace(marker, media[1])
print('Exact v1.1 UI match' if html == original else 'Modified UI')
with ZipFile(root / 'app.zip', 'w', ZIP_DEFLATED) as bundle:
    bundle.writestr('index.html', html)
(root / 'ui').mkdir(exist_ok=True)
(root / 'ui' / 'index.html').write_bytes(html)
