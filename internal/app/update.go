package app

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/kailashchoudhary11/cogniql/internal/connectors"
	"github.com/kailashchoudhary11/cogniql/internal/models"
)

type connMsg struct {
	conn *sql.DB
}
type errMsg struct {
	err error
}

var SupportedDatabases = []models.DatabaseType{models.Postgres, models.SQLite}

func ConnectToDB(db models.DBDetails) func() tea.Msg {
	return func() tea.Msg {
		conn, err := connectors.Connect(db)
		if err != nil {
			log.Printf("Error connecting to the database %v", err)
			return errMsg{err: err}
		}
		return connMsg{conn: conn}
	}

}

type QueryExcMsg struct {
	rows []string
	cols []string
	err  error
}

func QueryExecutor(dbConn *sql.DB, query string) func() tea.Msg {
	return func() tea.Msg {
		rowStrings := []string{}
		rows, err := dbConn.Query(query)
		if err != nil {
			return QueryExcMsg{
				rows: rowStrings,
				err:  err,
			}
		}
		defer rows.Close()
		cols, err := rows.Columns()
		if err != nil {
			return QueryExcMsg{
				rows: rowStrings,
				err:  err,
			}
		}
		values := make([]any, len(cols))
		valuePtrs := make([]any, len(cols))
		for i := range values {
			valuePtrs[i] = &values[i]
		}
		for rows.Next() {
			err := rows.Scan(valuePtrs...)
			if err != nil {
				return QueryExcMsg{
					rows: rowStrings,
					err:  err,
				}
			}
			colValues := []string{}
			for _, v := range values {
				switch val := v.(type) {

				case nil:
					colValues = append(colValues, "NULL")
				case []byte:
					colValues = append(colValues, fmt.Sprintf("%v", string(val)))
				default:
					colValues = append(colValues, fmt.Sprintf("%v", val))
				}
			}
			rowStrings = append(rowStrings, strings.Join(colValues, "|"))
		}
		return QueryExcMsg{
			rows: rowStrings,
			cols: cols,
			err:  nil,
		}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
				m.db.DBType = SupportedDatabases[m.database]
				m.dsnInput.Placeholder = DBPlaceholders[m.db.DBType]
				return m, textinput.Blink
			}
		}
	case DSNTaker:
		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch msg.String() {
			case "enter":
				m.screen = Connecting
				m.db.DSN = m.dsnInput.Value()
				return m, tea.Batch(ConnectToDB(m.db), m.spinner.Tick)
			}
		}
		var cmd tea.Cmd
		m.dsnInput, cmd = m.dsnInput.Update(msg)
		return m, cmd
	case Connecting:
		switch msg := msg.(type) {
		case connMsg:
			m.db.Conn = msg.conn
			m.screen = Explorer
		case errMsg:
			m.screen = Explorer
			m.explorerScreenText = fmt.Sprintf("Error connecting to %v database", m.db.DBType.String())
		case spinner.TickMsg:
			var spinnerCmd tea.Cmd
			m.spinner, spinnerCmd = m.spinner.Update(msg)
			return m, spinnerCmd
		}
	case Explorer:
		// switch msg := msg.(type) {
		// case tea.KeyPressMsg:
		//
		// }

	case QueryView:
		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch msg.String() {
			case "enter":
				if strings.Contains(m.queryInput.Value(), ";") {
					m.screen = Executing
					return m, tea.Batch(QueryExecutor(m.db.Conn, m.queryInput.Value()), m.spinner.Tick)
				}
			default:
				var cmd tea.Cmd
				m.queryInput, cmd = m.queryInput.Update(msg)
				return m, cmd
			}
		}
	case Executing:
		switch msg := msg.(type) {
		case QueryExcMsg:
			if msg.err != nil {
				m.explorerScreenText += fmt.Sprintf("%v\n\n", msg.err)
			} else {
				m.explorerScreenText += fmt.Sprintf("%v\n\n%v\n", strings.Join(msg.cols, "|"), strings.Join(msg.rows, "\n"))
				m.queryInput.Reset()
			}
			m.screen = Explorer
		case spinner.TickMsg:
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}

	}
	return m, nil
}

func (m Model) Init() tea.Cmd {
	return nil
}
