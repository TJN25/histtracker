package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

type Config struct {
	Timestamp  string // Timestamp for the log event.
	Host       string // Host where the command was run.
	RemoteHost string // Remote client host, typically from SSH_CONNECTION.
	UnixUser   string // Unix account running the shell, e.g. sbgrid or sbtest.
	SBGridUser string // SBGRID_USER value from the shell environment.
	Shell      string // Shell name, e.g. bash or zsh.
	PID        int    // PID of the shell process.
	TTY        string // Terminal identifier for the shell session.
	CWD        string // Working directory for the command.
	Command    string // Command text to log.
	Status     int    // Exit status of the command.
	SessionID  string // Stable identifier for the shell session.
	Sequence   int    // Per-session command sequence number.
	LogRoot    string // Root directory for log file output.
}

func dailyLogPath(cfg Config) (string, error) {
	if cfg.LogRoot == "" {
		return "", fmt.Errorf("log root is empty")
	}
	if cfg.Timestamp == "" {
		return "", fmt.Errorf("timestamp is empty")
	}

	day := time.Now().Format("2006-01-02")
	return filepath.Join(cfg.LogRoot, day+".log"), nil
}

func formatLogLine(cfg Config) string {
	return fmt.Sprintf(
		"%s::%s::%s::%s::%s::%s::%d::%s::%s::%s::%d::%s::%d\n",
		cfg.Timestamp,
		cfg.RemoteHost,
		cfg.Host,
		cfg.UnixUser,
		cfg.SBGridUser,
		cfg.Shell,
		cfg.PID,
		cfg.TTY,
		cfg.CWD,
		cfg.Command,
		cfg.Status,
		cfg.SessionID,
		cfg.Sequence,
	)
}

func writeEvent(cfg Config) error {
	path, err := dailyLogPath(cfg)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("mkdir -p %s: %w", filepath.Dir(path), err)
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open log file %s: %w", path, err)
	}
	defer f.Close()

	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("lock log file %s: %w", path, err)
	}
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)

	if _, err := f.WriteString(formatLogLine(cfg)); err != nil {
		return fmt.Errorf("write log line: %w", err)
	}
	return nil
}

func main() {
	var cfg Config
	flag.StringVar(&cfg.Timestamp, "ts", "", "timestamp")
	flag.StringVar(&cfg.Host, "host", "", "host name")
	flag.StringVar(&cfg.RemoteHost, "remote-host", "", "remote host name")
	flag.StringVar(&cfg.UnixUser, "unix-user", "", "unix account name")
	flag.StringVar(&cfg.SBGridUser, "sbgrid-user", "", "SBGrid user")
	flag.StringVar(&cfg.Shell, "shell", "", "shell name")
	flag.IntVar(&cfg.PID, "pid", 0, "shell pid")
	flag.StringVar(&cfg.TTY, "tty", "", "tty")
	flag.StringVar(&cfg.CWD, "cwd", "", "current working directory")
	flag.StringVar(&cfg.Command, "cmd", "", "command text")
	flag.IntVar(&cfg.Status, "status", 0, "exit status")
	flag.StringVar(&cfg.SessionID, "session", "", "session id")
	flag.IntVar(&cfg.Sequence, "seq", 0, "sequence number")
	flag.StringVar(&cfg.LogRoot, "log-root", "", "log root directory")
	flag.Parse()

	if err := writeEvent(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}
