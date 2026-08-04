package app

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/kailashchoudhary11/cogniql/internal/models"
)

var DBPlaceholders = map[models.DatabaseType]string{
	models.SQLite:   "./db-file-name",
	models.Postgres: "postgresql://user:password@localhost:5432/mydatabase?sslmode=require",
}

func (m Model) View() tea.View {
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
	case Connecting:
		return tea.NewView(fmt.Sprintf("%v Connecting\n", m.spinner.View()))
	case Explorer:
		var c *tea.Cursor
		if !m.queryInput.VirtualCursor() {
			c = m.queryInput.Cursor()
			c.Y += lipgloss.Height(m.explorerScreenText)
		}
		explorerScreen := lipgloss.JoinVertical(lipgloss.Top, m.explorerScreenText, m.queryInput.View())
		view := tea.NewView(explorerScreen)
		view.Cursor = c
		return view
	case Executing:
		return tea.NewView(fmt.Sprintf("%v Executing\n", m.spinner.View()))

	}
	return tea.NewView("Something went wrong, please restart")
}
