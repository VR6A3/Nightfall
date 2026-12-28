# Nightfall

![Nightfall](assets/banner.jpg)

[![Releases](assets/release.png)](https://github.com/VR6A3/Nightfall/releases) ![Windows x64](assets/windows.png) ![Free](assets/free.png) [![Total downloads](https://img.shields.io/github/downloads/VR6A3/Nightfall/total?style=flat&label=downloads&labelColor=202b3b&color=455d76)](https://github.com/VR6A3/Nightfall/releases)

Track **Bloodborne** and **The Old Hunters** on Windows. Find pickups on interactive maps, check off bosses and catch missable quests before you advance the story.

## [Download Nightfall v1.1 for Windows x64](https://github.com/VR6A3/Nightfall/releases/download/1.1.0/Nightfallv1.1.zip)

[![Download for Windows](assets/download.png)](https://github.com/VR6A3/Nightfall/releases/download/1.1.0/Nightfallv1.1.zip) [![Support on Ko-fi](assets/kofi.png)](https://ko-fi.com/vr6a3)

**51.7 MB** · Extract the ZIP and run `Nightfall.exe`. [Release notes](https://github.com/VR6A3/Nightfall/releases/latest) · [Support on Ko-fi](https://ko-fi.com/vr6a3)

**Your progress stays on your PC.** No account required. Track everything manually or preview a read-only save import. Only the SuperMendo PC port has been tested. [Security & privacy](SECURITY.md) · [Verify the ZIP](#download-verification) · [Desktop source](desktop/)

![Nightfall tour showing hunter profiles, a pickup map and the Hunter Tools checklist](screens/nightfall-tour.gif)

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
3. Click an empty save slot to choose a PC save, or start tracking manually. Use **Manage profiles** to rename your hunter.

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

In your downloads folder, open PowerShell and run

```powershell
Get-FileHash .\Nightfallv1.1.zip -Algorithm SHA256
```

Compare the result with the v1.1 entry in [SHA256SUMS.txt](SHA256SUMS.txt). A match confirms you have the published file. If antivirus flags it, keep protection enabled and [review the security guidance](SECURITY.md).

## Beyond Bloodborne

Nightfall began as a companion for Bloodborne, but the long-term vision is to bring the same thoughtful, spoiler-aware completion tracking to other Souls games and eventually beyond the genre.

Potential future projects include Demon's Souls, the Dark Souls trilogy, Sekiro and Elden Ring, with game-specific quest guides, maps, collection tracking and save integration where feasible. Each game deserves a companion tailored to its own mechanics rather than a generic checklist.

Bloodborne remains the current priority. These are aspirations, not announced releases or confirmed development commitments.

## Support Nightfall

Nightfall is free and will remain free. If you enjoy using it and would like to support its continued development, you can [support Nightfall on Ko-fi](https://ko-fi.com/vr6a3). Donations are entirely optional.

## License and source availability

Original Nightfall code in this repository is licensed under [GNU GPL v3.0](LICENSE). Third-party assets, game artwork, screenshots, trademarks and dependencies remain subject to their respective rights and licenses; this license does not grant rights to Bloodborne assets.

The [desktop source on main](desktop/) includes the v1.1 interface, save parser, Windows launcher and build instructions. The interface matches the one in the release. Rebuilding it currently requires the release ZIP for media. The full Windows executable rebuild remains unverified. [What’s included](SOURCE_RELEASE.md)

## Credits

**VR6 and his wife Red** — creators of Nightfall, built by fans for the Bloodborne community. Thank you to every hunter who uses the tool, shares feedback, reports issues or supports development.

## Feedback

[Open an issue](https://github.com/VR6A3/Nightfall/issues/new) with the affected area or item, what you expected and what happened. Please keep personal save files out of public issues.

---

Created by **VR6 and his wife Red**. Nightfall is an unofficial fan project independent of FromSoftware and Sony Interactive Entertainment. Bloodborne and The Old Hunters belong to their respective rights holders.
