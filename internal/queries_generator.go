package internal

import (
	"fmt"
	"io"
	"strings"
)

// --------------------------------------------
func generateInsertunc(out io.Writer, table *Table) error {
	//fmt.Fprintf(out, "func (repo *%sRepository) insert%s( obj *models.%s) error {\n", table.ModelName, table.ModelName, table.ModelName)
	var fields []string
	for _, c := range table.Columns {
		if c.IsPrimaryKey {
			continue
		}
		fields = append(fields, c.SqlName)
	}
	valuesClause := "?"
	if len(fields) > 1 {
		valuesClause = strings.Repeat("?,", len(fields)-1) + "?"
	}
	fields2Insert := strings.Join(fields, ",")
	fmt.Fprintf(out, "\tsql :=\"INSERT INTO %s(%s)VALUES(%s)\n", table.TableName, fields2Insert, valuesClause)
	fmt.Fprintf(out, "\tresult, err := db.Execute(sql,")
	n := 0
	for _, c := range table.Columns {
		if c.IsPrimaryKey {
			continue
		}
		var format = ",obj.%s"
		if n == 0 {
			n++
			format = "obj.%s"
		}
		fmt.Fprintf(out, format, c.MemberName)
	}
	fmt.Fprintf(out, ")\n")
	return nil
}

// --------------------------------------------
func generateSelectFunc(out io.Writer, table *Table) error {
	var fields []string
	for _, c := range table.Columns {
		fields = append(fields, c.SqlName)
	}
	fieldsStr := strings.Join(fields, ",")
	fmt.Fprintf(out, "\n\n\tsql := \"SELECT %s from %s\"\n", fieldsStr, table.TableName)
	var sb strings.Builder
	first := true
	for _, s := range fields {
		f := ",&obj.%s"
		if first {
			first = false
			f = "&obj.%s"
		}
		sb.WriteString(fmt.Sprintf(f, s))
	}
	fmt.Fprintf(out, "\terr := row.Scan(%s)", sb.String())

	return nil
}

func GenerateRepositoryForModel(out io.Writer, table *Table) error {
	//fmt.Fprintf(out, "\n\ntype %sRepository struct{ db *sql.DB }\n\n", table.ModelName)
	fmt.Fprintf(out, "\n//------- %s------------------------\n", table.ModelName)
	generateInsertunc(out, table)
	generateSelectFunc(out, table)
	return nil
}
