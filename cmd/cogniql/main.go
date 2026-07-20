package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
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

var SupportedDatabases = []DatabaseType{Postgres, SQLite}

type Screen int

const (
	DBSelection Screen = iota
	DSNTaker
	Connecting
	Explorer
	Executing
)

type DBDetails struct {
	dbtype DatabaseType
	dsn    string
	conn   *sql.DB
}

var DBDriverMapping = map[DatabaseType]string{
	Postgres: "pgx",
	SQLite:   "sqlite",
}

type connMsg struct {
	conn *sql.DB
}
type errMsg struct {
	err error
}

func ConnectToDB(db DBDetails) func() tea.Msg {
	return func() tea.Msg {
		dbConn, err := sql.Open(DBDriverMapping[db.dbtype], db.dsn)
		if err != nil {
			log.Printf("Error connecting to db %v", err)
			return errMsg{
				err: err,
			}
		}
		if err := dbConn.Ping(); err != nil {
			log.Printf("Error connecting to db %v", err)
			return errMsg{
				err: err,
			}
		}
		log.Printf("Successfully connected to database!")
		return connMsg{conn: dbConn}

	}

}

type model struct {
	database           int
	dsnInput           textinput.Model
	queryInput         textinput.Model
	screen             Screen
	db                 DBDetails
	spinner            spinner.Model
	explorerScreenText string
}

var DBPlaceholders = map[DatabaseType]string{
	SQLite:   "./db-file-name",
	Postgres: "postgresql://user:password@localhost:5432/mydatabase?sslmode=require",
}

func InitModel() model {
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
	return model{
		database:   0,
		screen:     DBSelection,
		dsnInput:   ti,
		spinner:    s,
		queryInput: qi,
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
				m.dsnInput.Placeholder = DBPlaceholders[m.db.dbtype]
				return m, textinput.Blink
			}
		}
	case DSNTaker:
		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch msg.String() {
			case "enter":
				m.screen = Connecting
				m.db.dsn = m.dsnInput.Value()
				return m, tea.Batch(ConnectToDB(m.db), m.spinner.Tick)
			}
		}
		var cmd tea.Cmd
		m.dsnInput, cmd = m.dsnInput.Update(msg)
		return m, cmd
	case Connecting:
		switch msg := msg.(type) {
		case connMsg:
			m.db.conn = msg.conn
			m.screen = Explorer
		case errMsg:
			m.screen = Explorer
			m.explorerScreenText = fmt.Sprintf("Error connecting to %v database", m.db.dbtype.String())
		case spinner.TickMsg:
			var spinnerCmd tea.Cmd
			m.spinner, spinnerCmd = m.spinner.Update(msg)
			return m, spinnerCmd
		}
	case Explorer:
		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch msg.String() {
			case "enter":
				if strings.Contains(m.queryInput.Value(), ";") {
					m.screen = Executing
					return m, tea.Batch(QueryExecutor(m.db.conn, m.queryInput.Value()), m.spinner.Tick)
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

func main() {
	f, err := tea.LogToFile("debug.log", "debug")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	program := tea.NewProgram(InitModel())
	if _, err := program.Run(); err != nil {
		fmt.Printf("Oops, there was an error")
		os.Exit(1)
	}
}
