package main

import (
	"database/sql"
	"fmt"
	"os"
	"sql2go/internal"

	_ "github.com/mattn/go-sqlite3"
)

func usage() {
	fmt.Print("Utility to generate models, insert and select statements from a specified SQLite3 database.\n")
	fmt.Print("Usage: sql2go <sqlite database file name>")
	os.Exit(1)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	dbName := os.Args[1]
	sqldb, err := sql.Open("sqlite3", dbName)
	if err != nil {
		fmt.Println(err.Error())
		panic("Could not open the database \"mechow.db\"?")
	}
	db := internal.NewDatabase(sqldb)
	db.Init()
	fmt.Printf("Generating models from SQL into generated/models\n")
	f, err := os.Create("generated/models.go")
	if err != nil {
		panic(fmt.Sprintf("Error opening models file : %s", err.Error()))
	}
	internal.GenerateModels(f, &db)
	f.Close()
	fmt.Printf("Generating queries for select and insert from the SQL into generated/queries\n")
	f, err = os.Create("generated/queries.go")
	for _, t := range db.Tables {
		internal.GenerateRepositoryForModel(f, &t)
	}
	f.Close()
}
