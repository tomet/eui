package ui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/tomet/buttons/notify"
	"github.com/tomet/buttons/utl"
)

var (
	notFoundError = errors.New("Not found")
)

func detectWindowId() string {
	time.Sleep(time.Millisecond * 50)
	for retry := 10; retry > 0; retry-- {
		lines, err := gobar("win", "list", "--pid="+utl.ToStr(os.Getpid()), "id")
		if err == nil && len(lines) > 0 {
			Win.id = lines[0]
			return lines[0]
		}

		if err != nil && err != notFoundError {
			break
		}

		time.Sleep(time.Millisecond * 200)
	}
	return "unknown-window-id"
}

func gobar(args ...any) ([]string, error) {
	strs := utl.ToStrs(args)
	cmd := exec.Command("gobar", strs...)

	data, err := cmd.CombinedOutput()
	output := string(data)

	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			// terror-Exitcode für "notfound" ist 78
			if exitErr.ExitCode() == 78 {
				return nil, notFoundError
			}
		}
		msg := "Fehler beim Ausführen von\n    " + strings.Join(strs, " ") + "\n===[ Ausgabe ]===\n" + output
		notify.Warn(msg)
		return nil, fmt.Errorf("Fehler beim Ausführen von gobar(1): %w", err)
	}

	lines := strings.Split(output, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines, nil
}
