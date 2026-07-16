package database

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/jackc/pgx/v5"
)

var (
	conn    *pgx.Conn
	once    sync.Once
	connErr error
)

func GetConn() (*pgx.Conn, error) {
	once.Do(func() {
		dbUser := os.Getenv("POSTGRES_USER")
		dbPass := os.Getenv("POSTGRES_PASSWORD")
		dbName := os.Getenv("POSTGRES_DB")
		if dbUser == "" {
			connErr = fmt.Errorf("POSTGRES_USER is not set")
			return
		}
		if dbPass == "" {
			connErr = fmt.Errorf("POSTGRES_PASSWORD is not set")
			return
		}
		if dbName == "" {
			connErr = fmt.Errorf("POSTGRES_DB is not set")
			return
		}
		dbUrl := fmt.Sprintf("postgres://%s:%s@postgres:5432/%s", dbUser, dbPass, dbName)
		conn, connErr = pgx.Connect(context.Background(), dbUrl)
	})

	return conn, connErr
}
