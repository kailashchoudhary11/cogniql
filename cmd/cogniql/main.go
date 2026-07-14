package main

import (
	"fmt"
	"os"

	"charm.land/bubbles/v2"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var availableDatabases = []string{"postgres", "sqlite"}

type model struct {
	dsn                string
	database           int
	availableDatabases []string
	isDBSelectionDone  bool
	cursor             int
}

func InitModel() model {
	return model{
		database:           0,
		availableDatabases: availableDatabases,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.database > 0 {
				m.database--
			}
		case "down", "j":
			if m.database < len(m.availableDatabases)-1 {
				m.database++
			}
		case "space":
			m.isDBSelectionDone = true
		}
	}
	return m, nil
}
func (m model) View() tea.View {
	if m.isDBSelectionDone {
		return tea.NewView("You have successfully connected to the database!")
	}
	selectionScreen := "Welcome to cogniql!!\n\nPress space bar or enter to select the database\n\n"

	for i, val := range m.availableDatabases {
		cursor := " "
		if i == m.database {
			cursor = ">"
		}
		selectionScreen += fmt.Sprintf("%s %s\n", cursor, val)

	}

	return tea.NewView(selectionScreen)
}

func main() {

	program := tea.NewProgram(InitModel())
	if _, err := program.Run(); err != nil {
		fmt.Println("Oops, there was an error")
		os.Exit(1)
	}

}
