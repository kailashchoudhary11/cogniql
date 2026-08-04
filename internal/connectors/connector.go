package connectors

import (
	"database/sql"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/kailashchoudhary11/cogniql/internal/models"
	_ "modernc.org/sqlite"
)

func Connect(db models.DBDetails) (*sql.DB, error) {
	dbConn, err := sql.Open(models.DBDriverMapping[db.DBType], db.DSN)
	if err != nil {
		return nil, err
	}
	if err := dbConn.Ping(); err != nil {
		return nil, err
	}
	log.Printf("Successfully connected to database!")
	return dbConn, nil
}
