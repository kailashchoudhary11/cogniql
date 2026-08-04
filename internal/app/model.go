package app

import (
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
	"github.com/kailashchoudhary11/cogniql/internal/models"
	"github.com/kailashchoudhary11/cogniql/internal/screens/explorer"
)

type Screen int

const (
	DBSelection Screen = iota
	DSNTaker
	Connecting
	Explorer
	Executing
	QueryView
)

type Model struct {
	database           int
	dsnInput           textinput.Model
	queryInput         textinput.Model
	screen             Screen
	db                 models.DBDetails
	spinner            spinner.Model
	explorerScreenText string
	explorer           explorer.Model
}

func New() Model {
	ti := textinput.New()
	ti.Placeholder = "Database dsn"
	ti.SetVirtualCursor(false)
	ti.Focus()
	ti.CharLimit = 500
	ti.SetWidth(100)

	qi := textinput.New()
	qi.SetVirtualCursor(false)
	qi.Focus()
	qi.CharLimit = 500
	qi.SetWidth(100)

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	return Model{
		database:   0,
		screen:     DBSelection,
		dsnInput:   ti,
		spinner:    s,
		queryInput: qi,
		explorer:   explorer.New(),
	}
}
