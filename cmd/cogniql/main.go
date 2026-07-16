package main

import (
	"fmt"
	"os"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type DatabaseType int

const (
	Postgres DatabaseType = iota
	SQLite
	MySQL
)

func (d DatabaseType) String() string {
	switch d {
	case Postgres:
		return "Postgres"
	case SQLite:
		return "SQLite"
	case MySQL:
		return "MySQL"
	default:
		return "Unknown"
	}
}

var SupportedDatabases = []DatabaseType{Postgres, SQLite, MySQL}

type Screen int

const (
	DBSelection Screen = iota
	DSNTaker
	Explorer
)

type DBDetails struct {
	dbtype DatabaseType
	dsn    string
}

type model struct {
	database int
	cursor   int
	dsnInput textinput.Model
	screen   Screen
	db       DBDetails
}

func InitModel() model {
	ti := textinput.New()
	ti.Placeholder = "Database dsn"
	ti.SetVirtualCursor(false)
	ti.Focus()
	ti.CharLimit = 156
	ti.SetWidth(20)
	return model{
		database: 0,
		screen:   DBSelection,
		dsnInput: ti,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		}
	}
	switch m.screen {

	case DBSelection:
		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch msg.String() {

			case "up", "k":
				if m.database > 0 {
					m.database--
				}
			case "down", "j":
				if m.database < len(SupportedDatabases)-1 {
					m.database++
				}
			case "space", "enter":
				m.screen = DSNTaker
				m.db.dbtype = SupportedDatabases[m.database]
				return m, textinput.Blink
			}
		}
	case DSNTaker:
		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch msg.String() {
			case "enter":
				m.screen = Explorer
				m.db.dsn = m.dsnInput.Value()

			}
		}
		var cmd tea.Cmd
		m.dsnInput, cmd = m.dsnInput.Update(msg)
		return m, cmd

	}
	return m, nil
}
func (m model) View() tea.View {
	switch m.screen {
	case DBSelection:
		selectionScreen := "Welcome to cogniql!!\n\nPress space bar or enter to select the database\n\n"

		for i, val := range SupportedDatabases {
			cursor := " "
			if i == m.database {
				cursor = ">"
			}
			selectionScreen += fmt.Sprintf("%s %s\n", cursor, val.String())

		}

		return tea.NewView(selectionScreen)
	case DSNTaker:
		header := "Please provide the dsn over here\n"
		var c *tea.Cursor
		if !m.dsnInput.VirtualCursor() {
			c = m.dsnInput.Cursor()
			c.Y += lipgloss.Height(header)
		}
		dsnTakerScreen := lipgloss.JoinVertical(lipgloss.Top, header, m.dsnInput.View())
		view := tea.NewView(dsnTakerScreen)
		view.Cursor = c
		return view
	case Explorer:
		explorerMsg := fmt.Sprintf("You're successfully connected to the %s database!", m.db.dbtype)
		return tea.NewView(explorerMsg)
	}
	return tea.NewView("Something went wrong, please restart")
}

func main() {

	program := tea.NewProgram(InitModel())
	if _, err := program.Run(); err != nil {
		fmt.Println("Oops, there was an error")
		os.Exit(1)
	}

}
