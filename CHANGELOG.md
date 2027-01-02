# Changelog

All notable changes to SkyTUI are documented in this file.

## Unreleased

- Save completed focus sessions without a project, including sessions recovered
  on startup. They appear as **Unassigned** in Sessions and count toward overall
  focus statistics.

## [2.4.0] - 2027-01-01

- Resume running focus sessions and breaks using their original deadlines.
  Paused breaks reopen with the same remaining time.
- Count focus sessions that finish while SkyTUI is closed. Sessions with a
  project appear in its history.
- Return to idle if a break ends while SkyTUI is closed. A short break preserves
  cycle progress, and a long break resets it. Press Enter to start focus.

## [2.3.0] - 2027-01-01

- Configure long breaks and cycle length with `long-break-duration` and
  `pomodoros-per-cycle` in `config.yaml`. The defaults are 15 minutes and four
  focus sessions.
- Keep cycle progress across restarts. If a long break is due, press Enter to
  start it when you reopen SkyTUI.
- Restore paused focus sessions with their original duration, remaining time,
  and project. Press Space to resume.
- Remove the in-app duration editor. Set focus duration with `default-duration`
  in `config.yaml` and restart SkyTUI.

## [2.2.0] - 2026-12-31

- Start with the timer idle. Press Enter to start a focus session or `d` to
  change its duration.
- Start breaks automatically after focus ends. Every fourth completed focus
  session starts a 15-minute long break. The dashboard shows cycle progress.
- Press `k` to skip a break or `x` to cancel an unfinished focus session.
  Completing or skipping a long break resets the cycle to `0/4`.
- Remove the `--duration` flag and the `r` countdown reset shortcut.

Restarting SkyTUI starts a fresh cycle at `0/4`.

## [2.1.1] - 2026-12-30

- Press `a` in Sessions to log focus time for the active project. Enter a duration
  such as `25m` and press Enter. SkyTUI saves the session at the current time.

## [2.1.0] - 2026-12-30

- Store projects and sessions in `skytui.db` in the SkyTUI data directory.

### Upgrading from 2.0.x

Quit the CSV version and run the one-time importer with Go 1.27.3 or later.
Run it before creating projects or recording sessions in the SQLite version.

```sh
go run github.com/fmo/skytui/v2@426e2a9ebfb2131eb28a74de25131717694e14b4 import-csv
```

The importer reads `projects.csv` and `sessions.csv` from the SkyTUI data
directory and leaves both files in place. If you have no saved sessions, it
can import `projects.csv` on its own.

The import uses the v2.0 CSV format with UUIDs. You can keep using v1.6.0 with
legacy data that contains `Unassigned` sessions.

## [2.0.2] - 2026-12-30

- Add monthly session counts and focus totals for the last 12 months. In Stats,
  press `m` for months and `w` to return to weeks.
- Extend weekly stats to 12 ISO weeks and add compact column headings to both
  views.

## [2.0.1] - 2026-12-30

### Fixed

- Use the `/v2` Go module path so SkyTUI can be installed with `go install`.

## [2.0.0] - 2026-12-29

SkyTUI's terminal UI was rebuilt with simpler page flows. Loading and saving
data, updating projects, and sending notifications now run in background
commands so the timer and interface stay responsive.

### Removed

- The full History view, project filters, monthly stats, and in-app deletion
  and backups.
- Automatic CSV migration and the Homebrew tap.

### Upgrading from 1.x

Back up your CSV files before adapting them for 2.0.

- `projects.csv` now uses `id,name,active`. Add `true` or `false` as the third
  field.
- `sessions.csv` uses `timestamp,duration,projectID,recordID`. Both IDs must be
  UUIDs. Replace each `Unassigned` project ID with the UUID of an existing
  project.

You can keep using v1.6.0 with your original files.

## [1.6.0] - 2026-11-28

### Added

- Delete a project from the project picker with `d`, without deleting its saved
  focus sessions. Confirmation shows the affected session count and defaults
  to Cancel; choose Delete with Right, then confirm with Enter.
- Move the deleted project's saved sessions to Unassigned while preserving
  timestamps, durations, record UUIDs and CSV order. Back up project storage
  and any history that will change before replacing either file.
- Show session-count loading, deletion progress, success and failure feedback.
  Keep timer updates working and ignore conflicting input while deletion runs.
- Protect the active project, the project remembered in config, and the
  project assigned to a running or paused session from deletion. Select another
  project before deleting a protected one.

### Fixed

- Refresh project/filter options, history, totals and weekly/monthly statistics
  after project deletion. Reset a filter for the deleted project to All Projects
  and preserve other filters.
- Report partial completion if sessions are reassigned but project removal
  fails; allow retry while retaining the original recovery backups.
- Reject malformed history before reassignment, match project IDs consistently
  with history loading, and report post-deletion reload failures without
  silently clearing the previously displayed data.
- Keep project-picker shortcuts together at narrow terminal widths.

## [1.5.0] - 2026-11-25

### Added

- Create a manual history backup with `b` from the main History table. Back up
  the complete stored CSV regardless of the current project filter and display
  the saved location.
- Show pending, success, empty-history and error feedback without resetting the
  History table. Preserve backup results across screen navigation and allow
  retry after completion or failure.
- Keep timer updates active during manual backup, ignore duplicate requests,
  and prevent opening deletion confirmation while a backup is pending.

## [1.4.0] - 2026-11-11

### Added

- Change the focus duration with `d` after a session completes without
  restarting SkyTUI, changing the completed session, or updating
  `config.yaml`.
- Validate runtime focus durations with the same minimum and whole-second
  requirements used by the command-line option.
- Use the changed duration for the next focus session while preserving the
  configured short-break duration.
- Show a temporary dashboard confirmation after changing the runtime focus
  duration and clear it through the Bubble Tea command and message cycle.
- Browse history for the current project filter in a scrollable table with `h`.
- Delete a selected history record with `d` after explicitly confirming it.
- Create an automatic backup before deleting history or migrating its format.
- Give each history record a persistent UUID so deletion identifies the
  selected session independently of filtering and table position.

### Changed

- Migrate legacy two- and three-field session CSV rows to the four-field format
  `timestamp,duration,projectID,recordID`. Validate records before migration
  writes the replacement file and retain a backup of the original history.
- Require Go 1.27.3 or later when building from source.

### Fixed

- Keep the countdown running while browsing history and scope deletion keys to
  the confirmation screen.
- Preserve record IDs when resizing the history table and ignore deletion when
  no record is selected.
- Report deletion failures without displaying a success confirmation.
- Check file writing and closing errors, clean up incomplete replacement files,
  and refuse to overwrite an existing backup.

### Upgrade notes

- History migration happens automatically when legacy history is loaded.
  Older SkyTUI releases cannot read the new format. Keep the pre-migration
  backup if you may need to downgrade; restoring it will not include sessions
  recorded after migration.

## [1.3.0] - 2026-09-25

### Added

- Open the project filter with `f` from either statistics view and return to
  the originating view after applying or cancelling.
- Change the active project with `p` after a session completes without
  changing the completed session or starting the next one.
- Persist a project selected between sessions so the next focus session uses
  it, including when a short break occurs first.

### Changed

- Apply the shared project filter to dashboard history and totals as well as
  weekly and monthly statistics.
- Render weekly and monthly statistics with responsive Bubble Tea tables while
  preserving existing navigation and read-only behavior.
- Show project-filter controls in both standard and narrow statistics layouts.

## [1.2.0] - 2026-09-09

### Added

- Add monthly statistics for the active project, showing completed
  focus-session counts and total focus time for the latest twelve calendar
  months.
- Include months without completed sessions so gaps in focus activity remain
  visible.
- Switch between Weekly and Monthly statistics with `w` and `m` while keeping
  Weekly as the default view.
- Support monthly statistics in both standard and narrow terminal layouts.

## [1.1.0] - 2026-08-31

### Added

- Add a weekly statistics screen, available by pressing `s` from the
  dashboard.
- Show completed focus-session counts and total focus time for the latest
  eight ISO calendar weeks.
- Include weeks without completed sessions so gaps remain visible.
- Scope weekly statistics to the active project independently of the dashboard
  history filter.
- Keep the active timer running while weekly statistics are open.
- Support `Esc` to return to the dashboard and `q` to quit from the statistics
  screen.

### Changed

- Improve dashboard control layout in narrow terminals.
- Document Homebrew installation.

## [1.0.0] - 2026-08-24

SkyTUI's first stable release. It promotes the functionality verified in
v0.9.0 without changing timer behavior or local data formats.

### Included

- Focus and short-break session cycles.
- Project creation and selection.
- Project-based history filtering.
- Daily, weekly, monthly, and all-time focus totals.
- Persistent local configuration and session history.
- Desktop notifications on macOS, Linux, and Windows.
- Release archives and SHA-256 checksums for every supported platform.

## [0.9.0] - 2026-08-23

### Added

- Support Linux on `arm64` and `amd64`.
- Support Windows on `amd64`.
- Send Linux desktop notifications through `notify-send`.
- Send native Windows toast notifications through PowerShell and Windows
  Runtime APIs.
- Use platform-appropriate locations for configuration, projects, session
  history, and logs.
- Test the project in CI on macOS, Linux, and Windows.
- Publish consistently named release archives and SHA-256 checksums.

## [0.8.0] - 2026-08-22

### Added

- Send a macOS desktop notification when a focus session or short break
  completes.
- Identify the next available session in completion notifications.
- Allow notifications to be disabled with `notifications-enabled: false`.

### Changed

- Deliver notifications without blocking the terminal interface.
- Log notification failures without interrupting the timer.
- Keep starting the next session a manual action with `n`.

## [0.7.0] - 2026-08-21

### Added

- Filter dashboard history and totals by all projects, a selected project, or
  unassigned legacy sessions.
- Open the history filter with `f` and navigate it with the arrow keys or
  `j`/`k`.
- Keep the selected history filter while SkyTUI remains open.

### Changed

- Allow history filters to change without pausing, resetting, or reassigning
  the active session.

## [0.6.0] - 2026-08-20

### Added

- Create and select projects from the terminal interface.
- Remember and preselect the last active project.
- Display the active project on the dashboard.
- Associate completed focus sessions with their projects.
- Show project names in recent session history.
- Load sessions created before v0.6.0 as unassigned history.

### Changed

- Keep short breaks separate from projects and focus totals.

## [0.5.0] - 2026-08-19

### Changed

- Redesign the dashboard for clearer scanning, alignment, and spacing.
- Add distinct colors for focus and short-break sessions.
- Add a titled top border.
- Format durations as concise values such as `25m`, `1m 05s`, and `4h 10m`.
- Improve rendering in standard and narrow terminals.
- Extract timer session state into a dedicated internal package.
- Expand timer and dashboard rendering coverage.

## [0.4.0] - 2026-08-18

### Added

- Alternate between focus and short-break sessions.
- Configure short breaks with a five-minute default.
- Represent focus and short-break sessions as distinct session types.
- Start the next session manually with `n` after completion.

### Changed

- Apply the `--duration` override only to focus sessions.
- Exclude short breaks from focus history and totals.

## [0.3.0] - 2026-08-17

### Added

- Store the default focus duration in `config.yaml`.
- Override the configured duration with `--duration`.
- Reset running and paused sessions with `r`.

### Changed

- Keep paused sessions paused after a reset.
- Center the dashboard and make it responsive at 80x24 and wider terminal
  sizes.

## [0.2.0] - 2026-08-14

### Added

- Persist completed focus sessions across restarts.
- Show the five most recent sessions on the dashboard.
- Display focus totals for today, the current week, the current month, and all
  time.
- Refresh session history and totals when a session completes.
- Cover session storage, history ordering, and focus totals with tests.

## [0.1.0] - 2026-08-08

SkyTUI's first public release for macOS.

### Added

- Run a 25-minute Pomodoro session by default.
- Set a custom duration with `--duration`.
- Display an animated progress bar and remaining time.
- Pause and resume with `Space`.
- Quit with `q`.
- Keep countdowns deadline-based so they remain accurate after delays.
- Write application logs to `~/Library/Logs/skytui/skytui.log`.
- Provide built-in `--help` and `--version` output.
- Publish archives for Apple Silicon and Intel Macs.

[2.4.0]: https://github.com/fmo/skytui/compare/v2.3.0...v2.4.0
[2.3.0]: https://github.com/fmo/skytui/compare/v2.2.0...v2.3.0
[2.2.0]: https://github.com/fmo/skytui/compare/v2.1.1...v2.2.0
[2.1.1]: https://github.com/fmo/skytui/compare/v2.1.0...v2.1.1
[2.1.0]: https://github.com/fmo/skytui/compare/v2.0.2...v2.1.0
[2.0.2]: https://github.com/fmo/skytui/compare/v2.0.1...v2.0.2
[2.0.1]: https://github.com/fmo/skytui/compare/v2.0.0...v2.0.1
[2.0.0]: https://github.com/fmo/skytui/compare/v1.6.0...v2.0.0
[1.6.0]: https://github.com/fmo/skytui/compare/v1.5.0...v1.6.0
[1.5.0]: https://github.com/fmo/skytui/compare/v1.4.0...v1.5.0
[1.4.0]: https://github.com/fmo/skytui/compare/v1.3.0...v1.4.0
[1.3.0]: https://github.com/fmo/skytui/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/fmo/skytui/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/fmo/skytui/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/fmo/skytui/compare/v0.9.0...v1.0.0
[0.9.0]: https://github.com/fmo/skytui/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/fmo/skytui/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/fmo/skytui/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/fmo/skytui/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/fmo/skytui/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/fmo/skytui/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/fmo/skytui/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/fmo/skytui/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/fmo/skytui/releases/tag/v0.1.0
