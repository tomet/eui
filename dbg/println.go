package dbg

import (
	"fmt"

	"github.com/tomet/buttons/utl"
)

func Println(fmtOrArg ...any) {
	if !isDebugmeStarted() {
		startDebugme()
	}
	fmt.Fprintln(fifoWriter, utl.FmtOrToStr(fmtOrArg))
}

func Info(subject Subject, fmtOrArg ...any) {
	if IsEnabled(subject) {
		Println(fmtOrArg...)
	}
}
