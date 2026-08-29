package ui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/tomet/eui/notify"
	"github.com/tomet/eui/utl"
)

var (
	notFoundError = errors.New("Not found")
)

func detectWindowId() {
	time.Sleep(time.Millisecond * 50)

	interval := 200
	maxInterval := 5000

	pidOpt := fmt.Sprintf("--pid=%d", os.Getpid())

	for {
		cmd := exec.Command("gobar", "win", "list", pidOpt, "id")
		data, err := cmd.CombinedOutput()
		if err == nil {
			lines := splitLines(data)
			if len(lines) == 1 {
				Win.id = lines[0]
				return
			}
		}

		time.Sleep(time.Millisecond * time.Duration(interval))

		interval *= 2
		if interval > maxInterval {
			interval = maxInterval
		}
	}
}

func gobar(args ...any) ([]string, error) {
	strs := utl.ToStrs(args)
	cmd := exec.Command("gobar", strs...)

	data, err := cmd.CombinedOutput()

	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			// terror-Exitcode für "notfound" ist 78
			if exitErr.ExitCode() == 78 {
				return nil, notFoundError
			}
		}
		msg := "Fehler beim Ausführen von\n    gobar " + strings.Join(strs, " ") + "\n===[ Ausgabe ]===\n" + string(data)
		notify.Warn(msg)
		return nil, fmt.Errorf("Fehler beim Ausführen von gobar(1): %w", err)
	}

	return splitLines(data), nil
}

func splitLines(data []byte) []string {
	lines := strings.Split(string(data), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}
