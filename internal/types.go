package internal

import "database/sql"

type Database struct {
	mDB    *sql.DB
	Tables []Table
}

type Column struct {
	SqlName      string
	MemberName   string
	Type         string
	NotNull      bool
	IsUniqueue   bool
	Required     bool
	DefaultValue sql.NullString
	IsPrimaryKey bool
}

type Table struct {
	TableName string
	ModelName string
	Columns   []Column
}
