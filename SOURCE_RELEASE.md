# Nightfall v1.1 source status

[Desktop source and build instructions](desktop/) · [Windows release](https://github.com/VR6A3/Nightfall/releases/tag/1.1.0)

The [editable UI](desktop/ui.html) includes the JavaScript, CSS, checklist data and save parser. [prepare.py](desktop/prepare.py) reads media from the verified v1.1 ZIP without executing the program. The reconstructed HTML matches the complete embedded index.html byte for byte.

The Go launcher comes from an earlier Nightfall source archive. Its dependency versions and function locations are consistent with the shipped program. The v1.1 release reused a compiled launcher. A full rebuild of the Windows executable, including its icon and manifest resources, remains unverified.

Use the desktop folder on **main**. The original 1.1.0 tag predates this source publication. Its automatic GitHub source archives do not include these files.

A standalone source distribution still needs independently distributable media or replacements, a reviewed resource build and a verified Windows build. See [credits](desktop/CREDITS.txt) and [third-party notices](desktop/NOTICES.txt).
