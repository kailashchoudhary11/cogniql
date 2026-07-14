package app

import tea "charm.land/bubbletea/v2"

type model struct {
	dsn string
}

func InitModel() model {
	return model{}
}

func (m model) Init() tea.Cmd {
	return nil
}
