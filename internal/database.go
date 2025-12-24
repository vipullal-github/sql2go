package internal

import (
	"database/sql"
	"fmt"
	"strings"
	"unicode"
)

func NewDatabase(db *sql.DB) Database {
	return Database{mDB: db}
}

// --------------------------------
func (db *Database) Init() error {
	tableNames, err := db.getTableNames()
	if err != nil {
		panic("Error loading table names")
	}
	for i, n := range tableNames {
		fmt.Println("Parsing Table: ", n)
		db.Tables = append(db.Tables, Table{})
		table := &db.Tables[i]
		table.TableName = n
		table.ModelName = ToPascalCase(n)
		err := db.loadColumnDefinitionsForTable(table)
		if err != nil {
			panic(fmt.Sprintf("Error reading table definition for table %s. Error is: %s", n, err.Error()))
		}
	}
	return nil
}

// --------------------------------
func (db *Database) loadColumnDefinitionsForTable(table *Table) error {
	columns, err := db.mDB.Query(fmt.Sprintf("PRAGMA table_info(%s);", table.TableName))
	if err != nil {
		return err
	}
	defer columns.Close()
	i := 0
	for columns.Next() {
		var cid string
		table.Columns = append(table.Columns, Column{})
		tc := &table.Columns[i]
		i++
		err := columns.Scan(&cid, &tc.SqlName, &tc.Type, &tc.NotNull, &tc.DefaultValue, &tc.IsPrimaryKey)
		if err != nil {
			return err
		}
		tc.MemberName = ToPascalCase(tc.SqlName)
		if strings.Contains(tc.Type, " ") {
			// ignoring the after part for now
			before, _, found := strings.Cut(tc.Type, " ")
			if !found {
				panic(fmt.Sprintf("Unknown type found \"%s\" for column %s in table: %s", tc.Type, tc.SqlName, table.TableName))
			}
			//fmt.Print(before, after)
			tc.Type = before
		}
	}
	return nil
}

// --------------------------------
func (db *Database) getTableNames() ([]string, error) {
	queryString := "SELECT name FROM sqlite_master WHERE type='table';"
	rows, err := db.mDB.Query(queryString)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tableNames []string
	for rows.Next() {
		var tableName string
		err := rows.Scan(&tableName)
		if err != nil {
			return nil, err
		}
		if !strings.HasPrefix(tableName, "sqlite_") {
			tableNames = append(tableNames, tableName)
		}
	}
	return tableNames, nil
}

// -----------------------------------------
func ToPascalCase(input string) string {
	if input == "" {
		return ""
	}

	// Split the string by underscores
	words := strings.Split(input, "_")

	for i, word := range words {
		if word == "" {
			continue
		}

		// Convert word to runes to handle multi-byte characters safely
		runes := []rune(word)

		// Capitalize the first letter of the segment
		runes[0] = unicode.ToUpper(runes[0])

		words[i] = string(runes)
	}

	// Join all parts back together without underscores
	return strings.Join(words, "")
}

func goTypeForSqlType(sqlType string) string {
	switch sqlType {
	case "INT", "INTEGER":
		return "int64"
	case "TEXT":
		return "string"
	case "REAL", "DOUBLE":
		return "float64"
	case "DATETIME":
		return "int64"
	case "BOOLEAN":
		return "bool"
	default:
		panic(fmt.Sprintf("Unknown field type returned by sqlite %s", sqlType))
	}
}

/*
	CREATE TABLE vipul(	id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		nick_name TEXT UNIQUE,
		age REAL,
		salary DOUBLE,
		date_employer DATETIME DEFAULT(CURRENT_TIMESTAMP)
	);
*/
