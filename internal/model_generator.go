package internal

import (
	"fmt"
	"io"
)

func GenerateModels(out io.Writer, db *Database) {
	fmt.Fprintf(out, "package models\n\n\n")
	for _, tbl := range db.Tables {
		tbl.ModelName = ToPascalCase(tbl.TableName)
		fmt.Fprintf(out, "type %s struct {\n", tbl.ModelName)
		for _, col := range tbl.Columns {
			fmt.Fprintf(out, "\t%s %s\t`json:\"%s\"`\n", ToPascalCase(col.SqlName), goTypeForSqlType(col.Type), col.SqlName)
		}
		fmt.Fprintf(out, "}\n\n")
	}
}
