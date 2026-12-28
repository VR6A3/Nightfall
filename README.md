# Nightfall

![Nightfall](assets/banner.jpg)

[![Releases](assets/release.png)](https://github.com/VR6A3/Nightfall/releases) ![Windows x64](assets/windows.png) ![Free](assets/free.png) [![Total downloads](https://img.shields.io/github/downloads/VR6A3/Nightfall/total?style=flat&label=downloads&labelColor=202b3b&color=455d76)](https://github.com/VR6A3/Nightfall/releases)

An offline Windows companion for **Bloodborne** and **The Old Hunters**. Track a hunter from the first lamp through New Game Plus, follow NPC quests and find missing equipment on interactive maps.

[![Download for Windows](assets/download.png)](https://github.com/VR6A3/Nightfall/releases/latest) [![Support on Ko-fi](assets/kofi.png)](https://ko-fi.com/vr6a3)

**[Download latest release](https://github.com/VR6A3/Nightfall/releases/latest) · [Support Nightfall on Ko-fi](https://ko-fi.com/vr6a3)**

[Roadmap](ROADMAP.md) · [Changelog](CHANGELOG.md) · [FAQ](FAQ.md) · [Security](SECURITY.md) · [Contributing](CONTRIBUTING.md)

## Compatibility testing — hunters wanted!

> [!IMPORTANT]
> **Creator-tested configuration:** Windows with SuperMendo's Bloodborne PC port is the only setup tested by the creator. Other implementations may already work because of shared save structures, but compatibility is not confirmed. Native Linux support is planned.

**Using shadPS4 or another Bloodborne PC implementation? We would love your help!** Try manual tracking or the read-only save import on a copy of your own save, then let us know what works and what doesn't.

[Report a compatibility result](https://github.com/VR6A3/Nightfall/issues/new?template=compatibility.yml) · [Full compatibility details](#save-import-and-compatibility)

Please tell us your operating system, emulator or port version, Nightfall version, and whether the import preview matches your hunter. Never upload personal saves or sensitive logs publicly.

## Inside the app

- **Search** for a weapon, rune, quest, farming glyph or journal note. Open a matching map result to jump to the pickup.
- **Follow 26 NPC quests** and check 61 missable events before advancing the story. Spoiler-Free Mode hides details until you choose to reveal them.
- **Track four hunters** with separate checklists, notes and NG+ cycles. Review what carries over before starting a new cycle.
- **Choose a theme** or let Nightfall follow the world phase of an imported hunter.

[![Nightfall overview with four hunter profiles](screens/overview.png)](screens/overview.png)

[Open overview full size](screens/overview.png)

### Maps and collections

[![Iosefka’s Clinic map and pickup checklist](screens/map.png)](screens/map.png)

[Open map full size](screens/map.png)

Explore 27 area maps and 31 Chalice Dungeon layers. Check off individual pickups as you go, or filter the map to show what remains.

[![Hunter Tools grouped by pickup area](screens/tools.png)](screens/tools.png)

[Open Hunter Tools full size](screens/tools.png)

<details>
<summary>NPC quests and boss records (contains spoilers)</summary>

[![NPC quest selection](screens/quests.png)](screens/quests.png)

[![Boss records](screens/bosses.png)](screens/bosses.png)

[Open quests full size](screens/quests.png) · [Open bosses full size](screens/bosses.png)

</details>



## Getting started

Nightfall runs alongside the game on Windows x64. It stores progress locally and requires no account.

1. [Open the latest release](https://github.com/VR6A3/Nightfall/releases/latest) and download the Windows ZIP under Assets.
2. Extract the ZIP and run `Nightfall.exe`.
3. Select an empty profile and name your hunter, or choose **Import PC save**.

### Save import and compatibility

| Platform / save source | Status |
| --- | --- |
| Windows + SuperMendo PC port | ✅ Creator-tested |
| Windows + shadPS4 saves | 🟡 Potentially compatible — untested |
| Native Linux / Steam Deck | 🟡 Planned — untested |
| Other PC ports or versions | 🟡 Potentially compatible — untested |
| Original PS4 saves | ⚪ Unverified |

Only the SuperMendo PC port has been tested. Compatibility with other raw `userdata` files is not guaranteed. Manual tracking does not require a save import. See the [roadmap](ROADMAP.md) for upcoming compatibility work.

Nightfall reads a supported raw PC `userdata` file and previews the matches. Applying them updates your Nightfall checklist and leaves your game file untouched. Items carried over from NG+ can produce matches from earlier cycles.

To move a profile to another PC, use **Settings → Saves → Transfer checklist**. The JSON file contains your tracker progress, not a playable game save.

## Download verification

For [release 1.0.0](https://github.com/VR6A3/Nightfall/releases/tag/1.0.0), the SHA-256 digest published by GitHub for `NightfallV1.zip` is listed in [SHA256SUMS.txt](SHA256SUMS.txt). In PowerShell, from the download folder, run:

```powershell
Get-FileHash .\NightfallV1.zip -Algorithm SHA256
```

Compare the result with the published digest. Matching hashes verify file identity, not safety. If antivirus flags the file, do not bypass warnings blindly; see [Security](SECURITY.md). No antivirus detection is asserted to be a confirmed false positive.

## Beyond Bloodborne

Nightfall began as a companion for Bloodborne, but the long-term vision is to bring the same thoughtful, spoiler-aware completion tracking to other Souls games and eventually beyond the genre.

Potential future projects include Demon's Souls, the Dark Souls trilogy, Sekiro and Elden Ring, with game-specific quest guides, maps, collection tracking and save integration where feasible. Each game deserves a companion tailored to its own mechanics rather than a generic checklist.

Bloodborne remains the current priority. These are aspirations, not announced releases or confirmed development commitments.

## Support Nightfall

Nightfall is free and will remain free. If you enjoy using it and would like to support its continued development, you can [support Nightfall on Ko-fi](https://ko-fi.com/vr6a3). Donations are entirely optional.

## License and source availability

Original Nightfall code in this repository is licensed under [GNU GPL v3.0](LICENSE). Third-party assets, game artwork, screenshots, trademarks and dependencies remain subject to their respective rights and licenses; this license does not grant rights to Bloodborne assets.

The desktop application is intended to become open source under GPL v3. Its corresponding source code and build instructions are not yet published in this repository. The existing binary release is not represented as a complete GPL source distribution. See [source publication checklist](SOURCE_RELEASE.md) for the remaining work.

## Credits

**VR6 and his wife Red** — creators of Nightfall, built by fans for the Bloodborne community. Thank you to every hunter who uses the tool, shares feedback, reports issues or supports development.

## Feedback

[Open an issue](https://github.com/VR6A3/Nightfall/issues/new) with the affected area or item, what you expected and what happened. Please keep personal save files out of public issues.

---

Created by **VR6 and his wife Red**. This repository hosts the project website and documentation. Nightfall is an unofficial fan project independent of FromSoftware and Sony Interactive Entertainment. Bloodborne and The Old Hunters belong to their respective rights holders.
