# Nightfall v1.1 desktop source

The editable interface, checklist data, map logic and read-only save parser live in [ui.html](ui.html). Search for `cupBossRows`, `cupCard` or `indexedDB`. The [Windows host](main_windows.go) uses WebView2 and [checks the cached guide](cache.go) against the embedded bundle before opening it.

## Rebuild on Windows x64

Install Go 1.24.5 (the release toolchain), Python 3 and the Microsoft Edge WebView2 runtime. Download [Nightfallv1.1.zip](https://github.com/VR6A3/Nightfall/releases/download/1.1.0/Nightfallv1.1.zip) into this directory. Leave it zipped. Run in PowerShell from this directory.

```powershell
python prepare.py .\Nightfallv1.1.zip
go mod download
go mod verify
go test ./...
$env:CGO_ENABLED = '0'
go build -buildvcs=false -ldflags="-H=windowsgui" -o Nightfall.exe .
```

The preparation script checks the release hash, reads the bundled HTML without launching the EXE, and copies only the media block into the local template. It writes ui/index.html and app.zip. Edit ui.html and rerun the commands to rebuild. The generated files are overwritten. The first Go build needs internet access to fetch dependencies.

## What matches the release?

The unmodified template reconstructs the exact HTML embedded in the published Windows app. Its SHA-256 is `835ebd5de0a378e91fbe427c0ee163c7ad4aade0c88acfdaec194f01fa8e37d1`. The script reports whether the result matches.

The Go host comes from an earlier project source archive. Its dependencies and function locations match the release metadata. The original v1.1 packaging reused a compiled host. A fresh Windows build has not been verified as identical. The commands above omit the custom Windows icon and manifest resource. A standalone build still needs independent media inputs or replacements.

See [credits](CREDITS.txt), [dependency notices](NOTICES.txt) and the [project license](../LICENSE). Third-party media remains subject to its owners’ rights.
