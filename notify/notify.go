// Funktionen, um Nachrichten an den Notification-Daemon zu senden.
//
// Verwendet intern `notify-send(1)`.
package notify

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/tomet/buttons/utl"
)

var (
	app string
)

func init() {
	app = "Buttons"
	if exe, err := os.Executable(); err == nil {
		app = filepath.Base(exe)
	}
}

func Info(fmtOrArg ...any) {
	notifySend("normal", utl.FmtOrToStr(fmtOrArg))
}

func Warn(fmtOrArg ...any) {
	notifySend("critical", utl.FmtOrToStr(fmtOrArg))
}

func notifySend(level, msg string) {
	cmd := exec.Command("notify-send", "--app-name="+app, "--urgency="+level, app, msg)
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
