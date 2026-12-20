package ui

import (
	"fmt"
	"os"
)

func printWarning(message string, err error) {
	fmt.Fprintf(os.Stderr, "eui: %s: %s\n", message, err)
}
