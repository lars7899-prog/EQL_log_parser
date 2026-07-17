# EQL Log Parser User Guide

This guide is written for people who just want to install the parser and start using it. No technical setup is required.

## Download and install

1. Go to the [latest EQL Log Parser release](https://github.com/lars7899-prog/EQL_log_parser/releases/latest).
2. Find the **Assets** section near the bottom of the release.
3. Click `EQL-Log-Parser-Family-Setup.exe` to download it.
4. Open the downloaded file.
5. If Windows SmartScreen says it protected your PC, click **More info**, confirm that the file is `EQL-Log-Parser-Family-Setup.exe`, and click **Run anyway**. The installer is currently unsigned, which is why Windows may show this warning.
6. Wait for the installer to finish. It installs the program here:

   ```text
   %LOCALAPPDATA%\EQL Log Parser
   ```

7. Open **EQL Log Parser** using the new Desktop shortcut or the Start Menu shortcut.

Running a newer installer later will update the files in the same location. Your parser settings and persistent classifications are kept in the application's local data.

## First-time setup

1. Open **Setup** in the left menu.
2. Under **Game Directory**, check the **Base Directory**. If it is wrong, click **Select Directory** and choose the main EverQuest Legends folder—not an individual log file.
3. Choose your character under **Select Character Name**. The list is built from character logs in the game's `Logs` folder.
4. Under **Entity Seeds**, click **Update Seeds** once. Wait for the message saying the seed update is complete. This loads the included NPC and pet-name classifications.

The usual game directory is:

```text
C:\Users\Public\Daybreak Game Company\Installed Games\EverQuest Legends
```

If no characters appear, make sure EverQuest logging has been enabled and that at least one `eqlog_*.txt` file exists in the game's `Logs` folder. You can also reselect the correct game directory.

## Follow your current game session

1. Go to **Setup** and find **Live Log**.
2. Select the log for the character you are currently playing.
3. Click **Start Tail**.
4. Return to **Session Summary**, **Combat**, **Loot**, or **Chats**. New events should appear as EverQuest writes them to the log.

Useful controls:

- **Stop** pauses live reading. Click **Start Tail** to continue.
- **New Log** archives the active EverQuest log files so the game can begin fresh logs. Use this only when you actually want new log files.
- **Restart Session** on Session Summary clears the current session view and begins measuring from that point forward. Use this when changing camps or experience spots and you want fresh totals or experience-per-hour without replacing the game log.

Starting another live tail or loading another archive replaces the current transient session data. Persistent entity classifications and historical named loot remain available.

## DPS overlay

The DPS overlay is a small always-on-top window that can sit over EverQuest without covering much of the game.

1. Start a live tail or load an archive.
2. Open **Session Summary**.
3. Click **Pop Out DPS**.
4. Drag the overlay by its header and resize it from an edge or corner as needed.

The overlay shows **Session DPS**, **EXP / HR**, and outgoing DPS for each actor. Click an actor row to expand its attack, spell, proc, and ability details, including damage and DPS contribution.

Overlay header controls:

- **↻ Reset Session** starts the live session measurements from now, just like **Restart Session** in the full app. It is disabled for archive overlays.
- **_ Minimize** minimizes the overlay.
- **× Close** closes only the overlay; the main parser continues running.

The overlay refreshes automatically and stays above ordinary windowed or borderless applications. Exclusive full-screen games can prevent other Windows applications from appearing above them.

## Load an older log

1. Open **Setup** and find **Archive Log**.
2. Browse to the folder containing the older log if necessary.
3. Click the log file you want to inspect.
4. Click **Load Archive**.
5. Wait for the message showing how many lines were loaded and parsed, then use the normal summary, combat, loot, and chat pages.

Large archives can take longer to process. Loading another archive or starting a live tail replaces the current session view.

## Loot and named NPCs

The **Loot** page has two views:

- **This Session** shows loot from the current live session or loaded archive.
- **Historical Named** shows persistent loot history for NPCs classified as named.

Use **Search item or NPC** to filter with a partial, case-insensitive match. For example, `mote` finds every quality of mote, while `blue diamond` finds that item wherever it appears. Matching groups expand automatically and show only the matching detail rows. Click the main or detail column headings to change sorting by name, drops, related NPC/item count, or detail count.

The parser can suggest named NPC classifications, but you can correct them manually:

1. Open **Diagnostics**.
2. Find the NPC under **Actors Found** or **Targets Found** and select it.
3. Click **Named NPC** to tag it as named.
4. To remove the named tag, select it again and click **Unmark Named**.

You can also use the named controls shown beside NPCs on the Loot page. Manual classifications persist between sessions.

## Diagnostics

Diagnostics helps explain what the parser is seeing:

- **Live Lines** is the total number of new lines observed during the live tail.
- **Parsed** is the number recognized by the parser.
- **Unknown** is the number not recognized.
- **Coverage** is the recognized percentage.
- **Actors Found** and **Targets Found** list detected entities and their current classifications.
- **Dead Letter Tail** shows recent unrecognized lines. Click **Refresh** to reread it.

To correct an entity, select its row and choose one of these classifications:

- **Player**
- **Player Pet**
- **NPC**
- **Named NPC**
- **NPC Pet**
- **Unknown**

Use **Unknown** when you are unsure. Incorrect classifications can affect combat grouping and named-loot history.

If the app says the tail is running but nothing updates, check that:

1. The selected file belongs to the character currently logged in.
2. EverQuest is actively writing to that file.
3. **Live Lines** increases when a new message appears in game.
4. No error is displayed at the top of Diagnostics.

Stopping and restarting the tail is safe. If you select a different file, select it first and then click **Start Tail**.

## Reset options

- **Restart Session** resets the current session calculations while keeping the same live log and persistent data.
- **Reset Character Data in App** on Setup removes app-managed planning data for the selected character. It is not needed for ordinary parser use.
- **New Log** archives active EverQuest log files. It is different from restarting a parser session.

## Privacy

Log parsing happens on your computer. The parser does not upload your logs.

EverQuest logs can contain character names and private chat. Do not post a full log publicly when reporting a problem. Share only the relevant line and remove private information first.

## Getting help

When reporting a problem, include:

- What you clicked immediately before the problem
- Whether you were using **Start Tail** or **Load Archive**
- The status or error message shown in Setup or Diagnostics
- A small, privacy-cleaned example of an unrecognized line if parsing is the issue

Open a report on the repository's [Issues page](https://github.com/lars7899-prog/EQL_log_parser/issues).
