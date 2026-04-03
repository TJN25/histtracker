# histtracker

`histtracker` is a small Go command-line tool that appends shell history events to a daily log file.

It is designed to be called by shell hooks or wrapper scripts that already know the command context. Each invocation writes one line containing command metadata such as timestamp, host, user, working directory, exit status, and session identifiers.

## What it does

- Accepts command metadata through CLI flags.
- Writes one event per invocation.
- Appends events to a date-based log file under a configurable log root.
- Uses an exclusive file lock while writing so multiple shells can safely append to the same file.

## Build

```bash
go build -o histtracker .
```

## Usage

```bash
./histtracker \
  -ts "2026-04-03T16:40:12+13:00" \
  -host "login01" \
  -remote-host "203.0.113.15" \
  -unix-user "sbgrid" \
  -sbgrid-user "alice" \
  -shell "zsh" \
  -pid 12345 \
  -tty "/dev/ttys004" \
  -cwd "/Users/alice/project" \
  -cmd "go test ./..." \
  -status 0 \
  -session "7e4b2d4f" \
  -seq 42 \
  -log-root "/var/log/histtracker"
```

If the write succeeds, the program exits with status `0`. If it cannot determine the log path or write the event, it prints an error to stderr and exits with status `1`.

## Flags

| Flag | Description |
| --- | --- |
| `-ts` | Timestamp string to record in the log line. |
| `-host` | Host where the command ran. |
| `-remote-host` | Remote client host, typically from an SSH connection. |
| `-unix-user` | Local Unix account running the shell. |
| `-sbgrid-user` | SBGrid user name from the environment. |
| `-shell` | Shell name, such as `bash` or `zsh`. |
| `-pid` | Shell process ID. |
| `-tty` | Terminal identifier. |
| `-cwd` | Current working directory for the command. |
| `-cmd` | Command text to log. |
| `-status` | Command exit status. |
| `-session` | Stable session identifier. |
| `-seq` | Per-session sequence number. |
| `-log-root` | Root directory where dated log files are written. |

## Log file layout

Events are written to:

```text
<log-root>/<YYYY-MM-DD>.log
```

The filename date is based on the local system clock at write time.

## Log line format

Each event is written as a single newline-terminated record with `::` as the field separator:

```text
timestamp::remote_host::host::unix_user::sbgrid_user::shell::pid::tty::cwd::command::status::session_id::sequence
```

Example:

```text
2026-04-03T16:40:12+13:00::203.0.113.15::login01::sbgrid::alice::zsh::12345::/dev/ttys004::/Users/alice/project::go test ./...::0::7e4b2d4f::42
```

## Notes

- `-log-root` and `-ts` must be provided or the program will fail.
- Other fields are optional from the program's perspective, but empty values will still be written into the delimited record.
- Because the separator is a literal `::`, downstream parsers should assume fields may be empty but will always appear in the same order.
