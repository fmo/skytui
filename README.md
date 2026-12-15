# SkyTUI

SkyTUI is a terminal Pomodoro timer for running focused work sessions, organizing
them by project, and tracking completed focus time.
The Pomodoro Technique organizes work into timed focus intervals, commonly 25 minutes, separated by short breaks.

<img src="docs/images/skytui-v1.1.0.png" alt="SkyTUI v1.1.0 dashboard with project totals and statistics control" width="501">

## Installation

SkyTUI supports macOS, Linux, and Windows.

Supported release targets:

| Platform | Architectures | Archive | Desktop notifications |
| --- | --- | --- | --- |
| macOS | `arm64`, `amd64` | `.tar.gz` | Yes |
| Linux | `arm64`, `amd64` | `.tar.gz` | Yes, with `notify-send` |
| Windows | `amd64` | `.zip` | Yes |

The core timer has no additional runtime dependencies. Linux desktop
notifications require `notify-send`. Installing from source requires Go 1.27.3
or later.

### Install with Homebrew

On macOS or Linux:

```sh
brew install fmo/tap/skytui
```

### Download a binary

Download the appropriate archive from the
[GitHub release](https://github.com/fmo/skytui/releases/tag/v1.6.0):

- [macOS Apple Silicon (`arm64`)](https://github.com/fmo/skytui/releases/download/v1.6.0/skytui_1.6.0_darwin_arm64.tar.gz)
- [macOS Intel (`amd64`)](https://github.com/fmo/skytui/releases/download/v1.6.0/skytui_1.6.0_darwin_amd64.tar.gz)
- [Linux (`arm64`)](https://github.com/fmo/skytui/releases/download/v1.6.0/skytui_1.6.0_linux_arm64.tar.gz)
- [Linux (`amd64`)](https://github.com/fmo/skytui/releases/download/v1.6.0/skytui_1.6.0_linux_amd64.tar.gz)
- [Windows (`amd64`)](https://github.com/fmo/skytui/releases/download/v1.6.0/skytui_1.6.0_windows_amd64.zip)
- [SHA-256 checksums](https://github.com/fmo/skytui/releases/download/v1.6.0/checksums.txt)

On macOS or Linux, extract the archive and move `skytui` to a directory in your
`PATH`, such as `/usr/local/bin`. On Windows, extract `skytui.exe` and add its
directory to `PATH`.

### Verify the download

Download `checksums.txt` into the same directory as the archive, then run the
command matching your platform.

Apple Silicon:

```sh
grep darwin_arm64 checksums.txt | shasum -a 256 -c -
```

Intel Mac:

```sh
grep darwin_amd64 checksums.txt | shasum -a 256 -c -
```

Linux `arm64`:

```sh
grep linux_arm64 checksums.txt | sha256sum -c -
```

Linux `amd64`:

```sh
grep linux_amd64 checksums.txt | sha256sum -c -
```

Windows PowerShell:

```powershell
Get-FileHash .\skytui_1.6.0_windows_amd64.zip -Algorithm SHA256
```

Compare the PowerShell result with the matching entry in `checksums.txt`.

A valid download reports OK.

### Install with Go

Requires Go 1.27.3 or later.

```sh
go install github.com/fmo/skytui@v1.6.0
```

## Usage

Start a 25-minute Pomodoro session:

```sh
skytui
```

Start a session with a custom duration:

```sh
skytui --duration 10m
```

The duration must be at least one second and use whole-second precision.
Examples include `30s`, `10m`, and `1h`.

SkyTUI opens the project picker before starting a focus session. Select a
project with the arrow keys or `j`/`k`, then press `Enter`. Press `n` to create
a project when the list is empty or when you need another one. SkyTUI remembers
the last selection and preselects it on the next launch.

Press `d` in the project picker to request project deletion. Confirmation shows
the number of saved sessions that will become Unassigned. Cancel is selected by
default; press Right to select Delete and Enter to confirm, or Esc to cancel.
The active project and the project remembered in config cannot be deleted;
select another project first. See [Deleting projects](#deleting-projects).

After a focus session completes, press `n` to start a short break. Press `n`
again after the break completes to start the next focus session. The next
session never starts automatically. Press `p` after any session completes to
choose the project for a future focus session without changing the completed
session or starting a new one.

Press `d` from the dashboard after a session completes to edit the focus
duration for future sessions. Press `Enter` to apply a valid duration or `Esc`
to cancel. This changes neither the completed session nor the short-break
duration, and is not saved to `config.yaml`.

Press `f` from the dashboard or either statistics view to filter dashboard
totals, recent sessions, and statistics by all projects, one project, or
unassigned sessions. Applying a filter does not affect the active
timer.

Press `s` from the dashboard to open statistics for the current project filter
in Weekly mode. Weekly statistics show the latest eight ISO calendar weeks.
Press `m` to show the latest twelve calendar months and `w` to return to Weekly
mode. Both views include periods with no completed sessions and show completed
focus-session counts and total focus time. The active timer continues while
the statistics screen is open.

Press `h` from the dashboard to browse all saved focus sessions matching the
current project filter in a scrollable table. Select a row with the arrow keys
or `j`/`k`, then press `d` to request deletion. Confirmation defaults to Cancel
(shown as `Esc`); use Left/Right to select Delete, then `Enter` to confirm.
Press `Esc` to cancel confirmation or return from History. The timer keeps
running while History is open. Each deletion first creates a backup of the
complete history CSV, including records outside the current filter.

Press `b` from the main History table to create a manual backup;
see [Manual backups](#manual-backups).

Show installed version:

```sh
skytui --version
```

Show available options:

```sh
skytui --help
```

## Controls

- `Up`/`Down` or `k`/`j` moves through project/filter options and History rows.
- `Enter` selects or creates a project, or applies the highlighted history
  filter.
- `n` opens project creation from the picker.
- `Esc` cancels project creation, project selection, project filtering, duration
  editing, or deletion confirmation, or returns from statistics or History.
- `f` opens the shared project filter from the dashboard or statistics.
- `s` opens focus statistics for the current project filter in Weekly mode.
- `w` and `m` switch between Weekly and Monthly statistics.
- `h` opens History for the current project filter from the dashboard.
- `b` creates a manual backup from the main History table.
- `d` edits the focus duration after completion on the dashboard; in History,
  it opens record deletion confirmation; in the project picker, it opens
  project deletion confirmation.
- `Left`/`Right` selects Delete or Cancel in deletion confirmation; `Enter`
  activates the selected action. Enter on the History table does not delete.
- `Space` pauses or resumes the session.
- `r` resets a running or paused session to its full duration. Running sessions
  continue immediately; paused sessions remain paused.
- `n` starts the next focus or short-break session after completion.
- `p` changes the active project after a session completes without starting a
  new session.
- `q` quits SkyTUI.

## Configuration

SkyTUI creates its platform-specific configuration file on first run. See
[Data Locations](#data-locations) for its path.

The default configuration is:

```yaml
default-duration: 25m0s
short-break-duration: 5m0s
active-project-id: ""
notifications-enabled: true
```

SkyTUI uses `default-duration` from `config.yaml`, falling back to 25 minutes
when the setting is absent. The `--duration` flag overrides the configured
focus duration for the current run. Short breaks default to five minutes.

Configured durations follow the same rules as `--duration`: they must be at
least one second and use whole-second precision.

`active-project-id` stores the last selected project. SkyTUI manages this value
when a project is selected.

## Data Locations

SkyTUI keeps configuration, project, session, and log files in the standard
locations for each platform:

| Platform | Configuration | Projects and sessions | Log |
| --- | --- | --- | --- |
| macOS | `~/Library/Application Support/skytui/config.yaml` | `~/Library/Application Support/skytui/` | `~/Library/Logs/skytui/skytui.log` |
| Linux | `${XDG_CONFIG_HOME:-~/.config}/skytui/config.yaml` | `${XDG_DATA_HOME:-~/.local/share}/skytui/` | `${XDG_STATE_HOME:-~/.local/state}/skytui/skytui.log` |
| Windows | `%APPDATA%\skytui\config.yaml` | `%LOCALAPPDATA%\skytui\` | `%LOCALAPPDATA%\skytui\logs\skytui.log` |

The project and session files are named `projects.csv` and `sessions.csv`.
SkyTUI creates missing directories and a default configuration on first run.

Completed focus sessions survive restarts. A running or paused timer is held
only in memory, so reopening SkyTUI starts a new focus session. Legacy session
files are backed up and migrated automatically; see
[History format and backups](#history-format-and-backups).

## Notifications

SkyTUI sends a desktop notification when a focus or short-break session
completes. The notification identifies the completed session and the session
available next. It does not start the next session; press `n` when you are
ready to continue.

Linux notifications require `notify-send`, provided by `libnotify-bin` on
Debian and Ubuntu and by `libnotify` on Fedora and Arch Linux. Windows uses its
built-in PowerShell and Windows Runtime APIs without additional modules.

Set `notifications-enabled` to `false` in `config.yaml` to disable desktop
notifications. Missing notification settings default to enabled. Delivery
failures are written to the application log without stopping the timer.

## Projects

SkyTUI stores projects in `projects.csv`, separately from session history.

Project names must be non-empty and unique regardless of letter case. Each
project receives a stable internal ID that associates it with completed focus
sessions. Short breaks are not associated with a project.

The active project determines which project receives completed focus sessions.
The project filter changes the totals, recent sessions, and statistics shown;
it does not pause, reset, or reassign the current session. The filter defaults
to `All Projects` whenever SkyTUI starts and remains selected while the
application is open.

### Deleting projects

Project deletion keeps all saved focus sessions and changes only that project's
session project IDs to `Unassigned`. Session UUIDs, timestamps, durations and
CSV order are preserved. The operation uses complete history, regardless of the
current filter. A filter for the deleted project resets to All Projects; other
filters remain selected, and history, totals and statistics refresh.

Session counting runs in the background. Delete stays disabled until the count
loads successfully. While deletion runs, the picker displays progress and
ignores conflicting input; timer updates continue. The active project, the
project saved as `active-project-id`, and the project of a running or paused
session are protected. Deletion does not change settings or the timer session.

Before changing files, SkyTUI saves a project backup and, if matching sessions
exist, a history backup. Missing or empty history does not prevent deletion.
An unprotected last project can be deleted; the empty picker then allows creating
a new project.

The two CSV files are updated in order, not as one transaction: sessions are
reassigned first, then the project is removed. If the second step fails, the
project stays listed and the error explains that its sessions are already
Unassigned. Retry can finish project removal without changing those records
again or overwriting the original backups. If refreshing the views fails, an
error is displayed and the previously loaded data stays visible. Stop other
SkyTUI instances before modifying shared data; store locks apply within one
running app.

## Session History

SkyTUI saves completed sessions to `sessions.csv`.

The dashboard shows the four most recently completed focus sessions, with the
newest session first. Each entry includes its completion date, duration, and
project name. Partial focus sessions and short breaks are not saved or included
in totals.

The weekly statistics screen groups completed focus sessions into the latest
eight ISO calendar weeks, newest first. It shows the ISO year and week number,
session count, and total focus time for the current project filter. Empty weeks
remain visible so gaps in focus activity are clear.

The monthly statistics screen groups completed focus sessions into the current
calendar month and previous eleven months, newest first. It shows the year,
month, session count, and total focus time for the current project filter.
Empty months remain visible as well. Calendar-month boundaries follow the
current system timezone.

### Manual backups

Press `b` from the main History table to back up the complete stored history,
including sessions hidden by the current project filter. No deletion or
confirmation is required. The original history, record UUIDs and CSV order are
preserved.

History displays progress, the saved path on success, or an error on failure.
Missing or empty history displays `No history to back up` without creating a
file. Results remain visible until the next backup request and are preserved
when you leave and reopen History.

While a backup is pending, repeated `b` presses are ignored and `d` does not
open deletion confirmation. The timer and History navigation continue to work.
Quitting may interrupt pending work; wait for the success message before
treating the backup as complete. Failed attempts can be retried with `b`.

### History format and backups

Starting with v1.4.0, each session row has four fields and no header:

```text
timestamp,duration,projectID,recordID
```

The timestamp uses RFC3339 with optional fractional seconds, duration uses Go
duration syntax such as `25m0s`, and `recordID` is a persistent UUID. Deletion
uses the UUID rather than the table position or formatted date.

Two-field rows (`timestamp,duration`) and three-field rows
(`timestamp,duration,projectID`) are validated and migrated when loaded. Missing
project IDs in two-field rows become `Unassigned`; existing project IDs are
preserved. Generated record UUIDs are saved once and retained on later loads.
Invalid input stops migration before the original file is replaced.

Backups are stored beside `sessions.csv`:

- `sessions-migration-<timestamp>.csv`: original history before format migration.
- `sessions-before-delete-<timestamp>.csv`: complete history before deleting a session.
- `sessions-manual-<timestamp>.csv`: complete history requested with `b`.
- `sessions-before-unassign-<timestamp>.csv`: original history before moving a
  deleted project's sessions to Unassigned.

Project deletion also saves `projects-delete-<timestamp>.csv` beside
`projects.csv`, containing the original project list. If no history records
need reassignment, no history backup or rewrite is needed.

Backup names include milliseconds, and an existing backup is never overwritten.
If backup creation or replacement fails, the operation returns an error.
Completed backups are retained; failed temporary replacement files are cleaned
up when possible. Backups are not pruned automatically. Filename collisions
return an error rather than overwriting an existing backup.

Older SkyTUI versions cannot read the four-field format. To restore an old-format
backup, first stop all running SkyTUI instances, keep a copy of the current
history, and restore the backup as `sessions.csv`. A pre-migration backup does
not contain sessions created afterward. Do not run old and new versions against
the same history file. When testing development builds, use a disposable copy
of your data rather than your everyday history.

## Logs

SkyTUI writes application logs to the platform-specific log file listed under
[Data Locations](#data-locations).

## Release workflow

Prepare and merge the app version, version test, dated changelog entry and README
installation links manually. Then open **Actions → Release → Run workflow** on
the default branch and enter the version without `v`, for example `1.6.0`.

The workflow validates the version and unused tag, reads notes from that
version's changelog entry, and runs `make release`. After verifying checksums,
it uploads the five platform archives and `checksums.txt` as a workflow artifact
and attaches those same files to a draft GitHub release targeting the built
commit. It needs the repository's workflow token to have contents write access.

Review the draft under **Releases**, then publish it manually. Update Homebrew
after publication using the published archives and their matching checksums.
If a draft or tag already exists, inspect it before retrying; the workflow does
not overwrite existing releases or assets. If an upload fails partway through,
the draft may contain only some files; verify all six are present before publishing.
