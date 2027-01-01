# SkyTUI

SkyTUI is a terminal Pomodoro timer with projects, recent sessions, and weekly
and monthly focus stats.

## Get started

Download and extract the binary for your platform from [GitHub Releases](https://github.com/fmo/skytui/releases).
With Go 1.27.3 or newer, you can also install from Go or build with `go build .`.

```sh
go install github.com/fmo/skytui/v2@latest
```

Run `skytui` and press Enter on the dashboard to start a focus session.
Set `default-duration`, `short-break-duration`, or `long-break-duration` in
`config.yaml` to change timer lengths.
Set `pomodoros-per-cycle` to change how many focus sessions lead to a long break.

## Controls

- `Space` pauses or resumes the timer. Press `x` to cancel focus or `q` to quit
  from the dashboard.
- A break starts automatically when focus ends. By default, every four completed
  focus sessions lead to a 15-minute long break. Press `k` to skip a break.
- SkyTUI remembers your cycle progress across restarts. If a long break is due
  and the timer is idle, press Enter to start it.
- Paused focus sessions and breaks reopen with the same remaining time.
  Press Space to resume.
- Running timers continue if you reopen SkyTUI before their deadline.
  A focus session that ended while SkyTUI was closed counts when you reopen it.
  A long break that ended while SkyTUI was closed resets the cycle.
- `p` opens Projects. Press `a` to add a project and Enter on a project to make
  it active for future sessions.
- `s` shows today's and yesterday's sessions. Press `a` there to log a session
  for the active project. `t` opens Stats. Use `m` for monthly stats and `w`
  for weekly stats.
- `Esc` goes back.

Desktop notifications are enabled by default. On Linux they require `notify-send`.

Upgrading? See the [CSV import instructions for 2.0.x](CHANGELOG.md#upgrading-from-20x)
or the [upgrade notes for 1.x](CHANGELOG.md#upgrading-from-1x).
