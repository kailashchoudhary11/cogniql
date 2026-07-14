package app

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

func (m model) View() tea.View {
	viewStr := "\nWhat would you like to shop today?\n\n"
	for i, val := range m.options {
		cursor := " "
		if i == m.cursor {
			cursor = ">"
		}
		selectionStr := "[ ]"
		if _, ok := m.selected[i]; ok {
			selectionStr = "[x]"
		}
		line := fmt.Sprintf("%s %s %s\n", cursor, selectionStr, val)
		viewStr += line
	}
	return tea.NewView(viewStr)
}
