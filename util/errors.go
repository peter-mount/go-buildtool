package util

import (
	"fmt"
	"os"
)

func Fatal(f string, a ...any) {
	_, _ = fmt.Fprintf(os.Stderr, f+"\n", a...)
	os.Exit(1)
}
