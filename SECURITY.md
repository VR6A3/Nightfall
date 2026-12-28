# Security and privacy

## What Nightfall stores

- Manual tracking works offline without an account. Nightfall stores profiles, notes, checklist progress and display preferences locally in its WebView2 profile under `%LOCALAPPDATA%\Nightfall\Public`.
- Save import is optional. Nightfall reads the file you choose and previews matches. Applying changes updates the checklist without writing to the game save.
- Refresh can remember a local file handle per hunter in IndexedDB. Windows may ask for permission again. Shift-click the refresh arrow to select a different file.
- The v1.1 interface blocks network requests through its content security policy. External links open third-party sites. Keep exported JSON files private because they can include hunter details and notes.

## Verify your download

Get [the Windows ZIP from GitHub Releases](https://github.com/VR6A3/Nightfall/releases/latest). In PowerShell, from the download folder, run the following for v1.1.

```powershell
Get-FileHash .\Nightfallv1.1.zip -Algorithm SHA256
```

Compare all 64 characters with [SHA256SUMS.txt](SHA256SUMS.txt) and the asset digest on GitHub. A match confirms the file is identical to the published ZIP. It cannot establish that software is safe. If the hashes differ or antivirus flags the file, stop and investigate. Keep antivirus enabled.

See [source and verification limits](SOURCE_RELEASE.md). No independent security audit is claimed.

## Report a vulnerability

Please report suspected vulnerabilities privately through [GitHub private vulnerability reporting](https://github.com/VR6A3/Nightfall/security/advisories/new) if enabled. If unavailable, open an issue requesting a private contact method without including exploit details or personal data.

Include the Nightfall version, affected feature and reproduction details. Do not post personal save files, credentials or sensitive logs publicly.
