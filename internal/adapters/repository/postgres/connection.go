package repository

import (
	"database/sql"
	"fmt"
)

func GetConnection(dsn string) (*sql.DB, error) {
	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("Failed to connect to database: %v", err)
	}

	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("Failed to ping database: %v", err)
	}
	return conn, nil
}
