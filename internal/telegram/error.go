package telegram

import (
	"fmt"
)

var (
	ErrMessageEmpty    = fmt.Errorf("message is empty")
	ErrCommandNotFound = fmt.Errorf("command not found")
	ErrNoCommand       = fmt.Errorf("no command")
)
