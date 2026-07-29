package db

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func ConnectDb() (*sql.DB, error) {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Enviroments not found", err)
	}

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")


	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s "+
		"password=%s dbname=%s sslmode=disable", host, port, user, password, dbname)

	//abrindo conexao e validando
	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		panic(err)
	}

	//ping e validando
	err = db.Ping()
	if err != nil {
		panic(err)
	}

	fmt.Println("Conectado ao " + dbname)

	return db, nil
}
