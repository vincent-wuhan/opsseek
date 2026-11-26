package process

import (
	"errors"
	"strings"
	"testing"
)

func TestBackgroundErrorRedactsAndBoundsMessage(t *testing.T) {
	message := backgroundError(errors.New("postgres://opsseek:secret@db:5432/app " + strings.Repeat("x", 700)))
	if strings.Contains(message, "secret") || !strings.Contains(message, "<redacted>") {
		t.Fatalf("background error leaked credentials: %q", message)
	}
	if len([]rune(message)) > 603 {
		t.Fatalf("background error was not bounded: %d", len([]rune(message)))
	}
}
