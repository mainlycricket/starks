package drivertest

import (
	"fmt"
	"testing"

	"github.com/mainlycricket/starks/pkg/utils"
)

func TestDdlTable(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Fatal("error in DB.Conn", err)
	}
	defer conn.Close()

	tableName := utils.GetRandomIdentifier()

	query := fmt.Sprintf("CREATE TABLE %s (id SERIAL PRIMARY KEY, name TEXT);", tableName)
	_, err = conn.ExecContext(t.Context(), query)
	if err != nil {
		t.Fatal("error in CREATE TABLE ExecContext", err)
	}

	query = fmt.Sprintf("TRUNCATE TABLE %s;", tableName)
	_, err = conn.ExecContext(t.Context(), query)
	if err != nil {
		t.Fatal("error in TRUNCATE TABLE ExecContext", err)
	}

	renamedTableName := utils.GetRandomIdentifier()
	query = fmt.Sprintf("ALTER TABLE %s RENAME TO %s;", tableName, renamedTableName)
	_, err = conn.ExecContext(t.Context(), query)
	if err != nil {
		t.Fatal("error in ALTER TABLE ExecContext", err)
	}

	query = fmt.Sprintf("DROP TABLE %s;", renamedTableName)
	_, err = conn.ExecContext(t.Context(), query)
	if err != nil {
		t.Fatal("error in DROP TABLE ExecContext", err)
	}
}

func TestDdlColumn(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Fatal("error in DB.Conn", err)
	}
	defer conn.Close()

	columnName := utils.GetRandomIdentifier()

	query := fmt.Sprintf("ALTER TABLE houses ADD COLUMN %s INT;", columnName)
	_, err = conn.ExecContext(t.Context(), query)
	if err != nil {
		t.Fatal("error in ADD COLUMN", err)
	}

	query = fmt.Sprintf("ALTER TABLE houses ALTER COLUMN %s TYPE TEXT USING %s::TEXT;", columnName, columnName)
	_, err = conn.ExecContext(t.Context(), query)
	if err != nil {
		t.Fatal("error in ALTER COLUMN TYPE", err)
	}

	constraintName := utils.GetRandomIdentifier()
	query = fmt.Sprintf("ALTER TABLE houses ADD CONSTRAINT %s CHECK (length(%s) > 0);", constraintName, columnName)
	_, err = conn.ExecContext(t.Context(), query)
	if err != nil {
		t.Fatal("error in ADD CONSTRAINT", err)
	}

	query = fmt.Sprintf("ALTER TABLE houses ALTER COLUMN %s SET DEFAULT '1234567890';", columnName)
	_, err = conn.ExecContext(t.Context(), query)
	if err != nil {
		t.Fatal("error in ALTER COLUMN", err)
	}

	query = fmt.Sprintf("ALTER TABLE houses DROP CONSTRAINT %s;", constraintName)
	_, err = conn.ExecContext(t.Context(), query)
	if err != nil {
		t.Fatal("error in DROP CONSTRAINT", err)
	}

	renamedColumnName := utils.GetRandomIdentifier()
	query = fmt.Sprintf("ALTER TABLE houses RENAME COLUMN %s TO %s;", columnName, renamedColumnName)
	_, err = conn.ExecContext(t.Context(), query)
	if err != nil {
		t.Fatal("error in RENAME COLUMN", err)
	}

	query = fmt.Sprintf("ALTER TABLE houses DROP COLUMN %s;", renamedColumnName)
	_, err = conn.ExecContext(t.Context(), query)
	if err != nil {
		t.Fatal("error in DROP COLUMN", err)
	}
}
