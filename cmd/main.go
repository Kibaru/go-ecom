package main

import (
	"database/sql"
	"log"

	"github.com/Kibaru/go-ecom/cmd/api"
	"github.com/Kibaru/go-ecom/config"
	"github.com/Kibaru/go-ecom/db"
	"github.com/go-sql-driver/mysql"
)

func main() {
	db, err := db.NewMySQLStorage(mysql.Config{
		User:                 config.Envs.DBUser,
		Passwd:               config.Envs.DBPassword,
		Addr:                 config.Envs.DBAddr,
		DBName:               config.Envs.DBName,
		Net:                  "tcp",
		AllowNativePasswords: true,
		ParseTime:            true,
	})

	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
		return
	}

	initDbConnection(db)

	Server := api.NewAPIServer("localhost:8080", db)
	if err := Server.Run(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func initDbConnection(db *sql.DB) {
	err := db.Ping()
	if err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	log.Println("Successfully connected to the database")
}
