package models

import "database/sql"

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

type DBDetails struct {
	DBType DatabaseType
	DSN    string
	Conn   *sql.DB
}

var DBDriverMapping = map[DatabaseType]string{
	Postgres: "pgx",
	SQLite:   "sqlite",
}

type QueryEngine interface {
	Desribe() ([]string, error)
}

type PostgresQE struct {
	conn *sql.DB
}

func (pqe PostgresQE) Describe() ([]string, error) {
	tables := []string{}
	rows, err := pqe.conn.Query("SELECT tablename FROM pg_tables WHERE schemaname = 'public' ORDER BY tablename;")
	if err != nil {
		return tables, err
	}
	defer rows.Close()
	for rows.Next() {
		var tablename string
		error := rows.Scan(&tablename)
		if error != nil {
			return tables, err
		}
		tables = append(tables, tablename)

	}
	return tables, nil
}

type SQLiteQE struct {
	conn *sql.DB
}

func (sqe SQLiteQE) Describe() ([]string, error) {
	tables := []string{}
	rows, err := sqe.conn.Query("SELECT name FROM sqlite_master WHERE type = 'table' ORDER BY name;")
	if err != nil {
		return tables, err
	}
	defer rows.Close()
	for rows.Next() {
		var tablename string
		error := rows.Scan(&tablename)
		if error != nil {
			return tables, err
		}
		tables = append(tables, tablename)

	}
	return tables, nil
}
