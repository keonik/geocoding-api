package database

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"
)

func TestAnUnsetDBPasswordWarnsAndDoesNotStopTheStart(t *testing.T) {
	var logged bytes.Buffer
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	t.Setenv("DB_PASSWORD", "")
	if dbPassword() == "" || !strings.Contains(logged.String(), "DB_PASSWORD is not set") {
		t.Fatalf("want a usable password and a warning, logged %q", logged.String())
	}

	logged.Reset()
	t.Setenv("DB_PASSWORD", "chosen")
	if got := dbPassword(); got != "chosen" || logged.Len() != 0 {
		t.Fatalf("dbPassword() = %q, logged %q", got, logged.String())
	}
}
