package db

import (
	"Ecommerce/config"
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func GetConnectionString(cnf config.DBConfig) string {
	sslMode := "disable"
	if cnf.EnableSSLMODE {
		sslMode = "require"
	}

	return fmt.Sprintf("user=%s password=%s host=%s port=%d dbname=%s sslmode=%s",
		cnf.User,
		cnf.Password,
		cnf.Host,
		cnf.Port,
		cnf.Name,
		sslMode,
	)
}

func NewConnection(cnf config.DBConfig) (*sqlx.DB, error) {
	dbSource := GetConnectionString(cnf)
	dbCon, err := sqlx.Connect("postgres", dbSource)
	if err != nil {
		fmt.Printf("[db.NewConnection] failed to connect: %v\n", err)
		return nil, err
	}

	fmt.Println("Successfully connected to the database!")
	return dbCon, nil
}
