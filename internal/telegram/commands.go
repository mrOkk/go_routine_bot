package telegram

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Command struct {
	Name string
	Args string
}

type CommandParser interface {
	Parse(msg *tgbotapi.Message) (cmd Command, isCommand bool, err error)
}

func validate(m *tgbotapi.Message) error {
	if m == nil || m.Text == "" {
		return ErrMessageEmpty
	}
	if !m.IsCommand() {
		return ErrNoCommand
	}
	return nil
}
