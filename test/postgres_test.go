package test

import (
	"testing"

	"github.com/JiroFg/prueba-products-api/internal/infrastructure/database"
)

func TestPostgresConn(t *testing.T) {
	conn, err := database.GetConn()
	if err != nil && conn == nil {
		t.Fatal(err)
	}
}
