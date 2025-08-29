package utils

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type TableInfo struct {
	ColumnNames []string
	ColumnTypes []string
}

func GetTableColumns(conn *pgx.Conn, tableName string) (*TableInfo, error) {
	query := "SELECT * FROM " + tableName + " LIMIT 1"

	rows, err := conn.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := &TableInfo{
		ColumnNames: []string{},
		ColumnTypes: []string{},
	}
	for _, f := range rows.FieldDescriptions() {
		fieldType, _ := conn.TypeMap().TypeForOID(f.DataTypeOID)
		res.ColumnNames = append(res.ColumnNames, f.Name)
		res.ColumnTypes = append(res.ColumnTypes, fieldType.Name)
	}

	return res, nil
}
