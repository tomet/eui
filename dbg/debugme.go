package dbg

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"
)

var (
	program = "ButtonsApp"

	fifoPath   string
	fifoWriter *os.File

	subjects Subject
)

func SetProgram(program_ string) {
	program = program_
}

func Enable(subject Subject) {
	subjects |= subject
	if !isDebugmeStarted() && IsAnyEnabled() {
		startDebugme()
	}
}

func SetEnabled(subject Subject, enabled bool) {
	if enabled {
		Enable(subject)
	} else {
		Disable(subject)
	}
}

func Toggle(subject Subject) bool {
	SetEnabled(subject, !IsEnabled(subject))
	return IsEnabled(subject)
}

func IsEnabled(subject Subject) bool {
	return (subject & subjects) == subject
}

func Disable(subject Subject) {
	subjects &^= subject
}

func IsAnyEnabled() bool {
	return subjects != Subject(0)
}

func isDebugmeStarted() bool {
	return fifoWriter != nil
}

func startDebugme() {
	fifoPath = fmt.Sprintf("/tmp/%s-%d", program, os.Getpid())

	cmd := exec.Command("debugme", fifoPath)
	if err := cmd.Start(); err != nil {
		log.Fatalf("Fehler beim Starten von debugme(1): %s", err)
	}
	go cmd.Wait()

	for retry := 0; retry < 100; retry++ {
		_, err := os.Stat(fifoPath)
		if err == nil {
			file, err := os.Create(fifoPath)
			if err != nil {
				log.Fatalf("Fehler beim Öffnen der debugme-FIFO: %s", err)
			}
			fifoWriter = file
			return
		}

		if !os.IsNotExist(err) {
			log.Fatalf("Fehler beim Abfragen des Status der debugme-FIFO: %s", err)
		}

		time.Sleep(time.Millisecond * 100)
	}
	
	log.Fatalf("debugme(1) hat keine FIFO erzeugt -> Abbruch!")
}
