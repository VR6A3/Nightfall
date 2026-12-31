# Nightfall

![Nightfall](assets/banner.jpg)

[![Releases](assets/release.png)](https://github.com/VR6A3/Nightfall/releases) ![Windows x64](assets/windows.png) ![Free](assets/free.png) <a href="https://ko-fi.com/vr6a3"><img src="assets/kofi.png" alt="Support on Ko-fi" height="28" width="127"></a> <a href="https://github.com/VR6A3/Nightfall/releases"><img src="https://img.shields.io/github/downloads/VR6A3/Nightfall/total?style=flat&amp;label=Downloads&amp;labelColor=26384c&amp;color=26384c" alt="Total downloads" height="28"></a>

Track your progress through **Bloodborne** and **The Old Hunters** on Windows. Find pickups on interactive maps, check off bosses and catch missable quests before you advance the story.

**New in v1.1.1** · Faster startup, smoother maps and tighter Chalice layouts. Save refresh now keeps custom hunter names, and transparency adjusts from 0% to 10% in half-point steps.

**Updating from v1.1?** Close Nightfall before replacing the EXE. Your profiles should carry over. For a backup, export your checklist under **Settings → Saves → Transfer checklist**.

**Your progress stays on your PC.** Nightfall is free and requires no account. Track progress manually or preview a read-only save import.

[Security & privacy](SECURITY.md) · [Verify the ZIP](#download-verification) · [Source & build instructions](#license-and-source-availability)

![Nightfall tour showing hunter profiles, a pickup map and the Hunter’s Tools checklist](screens/nightfall-tour.gif)

[Roadmap](ROADMAP.md) · [Changelog](CHANGELOG.md) · [FAQ](FAQ.md) · [Security](SECURITY.md) · [Contributing](CONTRIBUTING.md)

## Compatibility testing — hunters wanted!

> [!IMPORTANT]
> We’ve tested save imports only on Windows with Supermedo’s Bloodborne PC port. Other ports may use the same save format, but we haven’t confirmed compatibility yet. Native Linux support is planned.

**Using shadPS4 or another PC port?** Try importing a copy of your save and let us know whether the preview matches your hunter.

[Report a compatibility result](https://github.com/VR6A3/Nightfall/issues/new?template=compatibility.yml) · [Full compatibility details](#save-import-and-compatibility)

Include your operating system, emulator or port version, and Nightfall version in your report. Never upload personal saves or sensitive logs publicly.

## Inside the app

- **Search** for a weapon, rune, quest, farming glyph or journal note. Open a matching map result to jump to the pickup.
- **Follow 26 NPC quests** and check 61 missable events before advancing the story. Spoiler-Free Mode hides details until you choose to reveal them.
- **Track four hunters** with separate checklists, notes and NG+ cycles. Review what carries over before starting a new cycle.
- **Choose a theme** or let Nightfall follow the world phase of an imported hunter.

[![Nightfall overview with four hunter profiles](screens/overview.png)](screens/overview.png)

[View overview at full size](screens/overview.png)

### Moon Phases

Choose a theme in **Settings** or turn on **Automatic theme switching** to match your hunter’s world phase when you import a save. Select any image to see it at full size.

<table>
  <tr>
    <td width="50%" align="center"><strong>Evening</strong><br><a href="screens/evening.png"><img src="screens/evening.png" alt="Nightfall overview in the Evening theme"></a></td>
    <td width="50%" align="center"><strong>Dusk</strong><br><a href="screens/dusk.png"><img src="screens/dusk.png" alt="Nightfall overview in the Dusk theme"></a></td>
  </tr>
  <tr>
    <td width="50%" align="center"><strong>Midnight</strong><br><a href="screens/midnight.png"><img src="screens/midnight.png" alt="Nightfall overview in the Midnight theme"></a></td>
    <td width="50%" align="center"><strong>Bloodmoon</strong><br><a href="screens/bloodmoon.png"><img src="screens/bloodmoon.png" alt="Nightfall overview in the Bloodmoon theme"></a></td>
  </tr>
</table>

### Maps and collections

[![Iosefka’s Clinic map and pickup checklist](screens/map.png)](screens/map.png)

[View map at full size](screens/map.png)

Explore 27 area maps and 31 Chalice Dungeon layers. Check off individual pickups as you go, or filter the map to show what remains.

[![Hunter’s Tools grouped by pickup area](screens/tools.png)](screens/tools.png)

[View Hunter’s Tools at full size](screens/tools.png)

<details>
<summary><kbd><strong>　Click to show or hide screenshots　</strong></kbd>　<strong>NPC quests and boss records</strong> (spoilers)</summary>

[![NPC quest selection](screens/quests.png)](screens/quests.png)

[![Boss records](screens/bosses.png)](screens/bosses.png)

[View quests at full size](screens/quests.png) · [View bosses at full size](screens/bosses.png)

</details>

## Getting started

Nightfall runs alongside the game on Windows x64. It stores progress locally and requires no account.

1. [Open the latest release](https://github.com/VR6A3/Nightfall/releases/latest) and download the Windows ZIP under Assets.
2. Extract the ZIP and run `Nightfall.exe`.
3. Click an empty save slot to choose a PC save, or start tracking manually. Use **Manage profiles** to name a manual profile.

### Save import and compatibility

| Platform / save source | Status |
| --- | --- |
| Windows + Supermedo PC port | ✅ Creator-tested |
| Windows + shadPS4 saves | 🟡 Potentially compatible — untested |
| Native Linux / Steam Deck | 🟡 Planned — untested |
| Other PC ports or versions | 🟡 Potentially compatible — untested |
| Original PS4 saves | ⚪ Unverified |

Manual tracking works without a save file. See the [roadmap](ROADMAP.md) for planned compatibility work.

Nightfall reads a supported raw PC `userdata` file and previews the matches. Applying them updates your Nightfall checklist and leaves your game file untouched. Items carried over from NG+ can produce matches from earlier cycles.

To move a profile to another PC, use **Settings → Saves → Transfer checklist**. The JSON file contains your tracker progress, not a playable game save.

## Download verification

Open PowerShell in the folder where you downloaded the ZIP and run this command.

```powershell
Get-FileHash .\Nightfallv1.1.1.zip -Algorithm SHA256
```

Compare the result with the v1.1.1 entry in [SHA256SUMS.txt](SHA256SUMS.txt). A match confirms you have the published file. If antivirus flags it, keep protection enabled and [review the security guidance](SECURITY.md).

## License and source availability

Original Nightfall code in this repository is licensed under [GNU GPL v3.0](LICENSE). Third-party assets, game artwork, screenshots, trademarks and dependencies remain subject to their respective rights and licenses. The GPL does not grant rights to Bloodborne assets.

The [v1.1.1 Windows ZIP](https://github.com/VR6A3/Nightfall/releases/download/1.1.1/Nightfallv1.1.1.zip) includes the matching launcher source and a script to extract the interface and artwork from `Nightfall.exe`. See `Source/BUILD.md` inside the ZIP. The [desktop folder](desktop/) documents the earlier v1.1 build.

## Credits

**VR6 and his wife Red** created Nightfall for the Bloodborne community. Thank you to every hunter who uses the tool, shares feedback, reports issues or supports development.

## Feedback

[Open an issue](https://github.com/VR6A3/Nightfall/issues/new) with the affected area or item, what you expected and what happened. Please keep personal save files out of public issues.

---

Nightfall is an unofficial fan project independent of FromSoftware and Sony Interactive Entertainment. Bloodborne and The Old Hunters belong to their respective rights holders.
