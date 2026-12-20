package ui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tomet/eui/utl"
)

var (
	notFoundError = errors.New("Not found")
)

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
		msg := "gobar " + strings.Join(strs, " ") + "\n===[ Ausgabe ]===\n" + string(data)
		notify(msg)
		return nil, fmt.Errorf("Fehler beim Ausführen von gobar(1): %w", err)
	}

	return splitLines(data), nil
}

func splitLines(data []byte) []string {
	s := strings.Trim(string(data), "\n")
	return strings.Split(s, "\n")
}

func notify(msg string) {
	app, err := os.Executable()
	if err != nil {
		app = "tomet/eui"
	} else {
		app = filepath.Base(app)
	}

	cmd := exec.Command("notify-send", "--app-name="+app, "--urgency=critical", "Fehler beim Ausführen von gobar(1):", msg)
	bytes, err := cmd.CombinedOutput()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			if exitErr.Exited() {
				fmt.Fprintf(os.Stderr, "%s: notify-send: %s\n", app, string(bytes))
				return
			}
		}
		fmt.Fprintf(os.Stderr, "%s: Fehler beim Ausführen von notify-send: %s\n", app, err)
	}
}
