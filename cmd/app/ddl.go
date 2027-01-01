package main

import (
	"fmt"
	"log"

	"github.com/mainlycricket/starks/pkg/utils"
)

func doDdlTests() {
	if err := tableTests(); err != nil {
		log.Fatalf("error in createTableTest: %v", err)
	}

	if err := alterTableColumnTest(); err != nil {
		log.Fatalf("error in createTableTest: %v", err)
	}
}

func tableTests() error {
	tableName := utils.GetRandomIdentifier()

	query := fmt.Sprintf("CREATE TABLE %s (id SERIAL PRIMARY KEY, name TEXT);", tableName)
	_, err := DB.Exec(query)
	if err != nil {
		return err
	}

	query = fmt.Sprintf("TRUNCATE TABLE %s;", tableName)
	_, err = DB.Exec(query)
	if err != nil {
		return err
	}

	renamedTableName := utils.GetRandomIdentifier()
	query = fmt.Sprintf("ALTER TABLE %s RENAME TO %s;", tableName, renamedTableName)
	_, err = DB.Exec(query)
	if err != nil {
		return err
	}

	query = fmt.Sprintf("DROP TABLE %s;", renamedTableName)
	_, err = DB.Exec(query)
	if err != nil {
		return err
	}

	return nil
}

func alterTableColumnTest() error {
	columnName := utils.GetRandomIdentifier()

	query := fmt.Sprintf("ALTER TABLE houses ADD COLUMN %s INT;", columnName)
	_, err := DB.Exec(query)
	if err != nil {
		return err
	}

	query = fmt.Sprintf("ALTER TABLE houses ALTER COLUMN %s TYPE TEXT USING %s::TEXT;", columnName, columnName)
	_, err = DB.Exec(query)
	if err != nil {
		return err
	}

	constraintName := utils.GetRandomIdentifier()
	query = fmt.Sprintf("ALTER TABLE houses ADD CONSTRAINT %s CHECK (length(%s) > 0);", constraintName, columnName)
	_, err = DB.Exec(query)
	if err != nil {
		return err
	}

	query = fmt.Sprintf("ALTER TABLE houses ALTER COLUMN %s SET DEFAULT '1234567890';", columnName)
	_, err = DB.Exec(query)
	if err != nil {
		return err
	}

	query = fmt.Sprintf("ALTER TABLE houses DROP CONSTRAINT %s;", constraintName)
	_, err = DB.Exec(query)
	if err != nil {
		return err
	}

	renamedColumnName := utils.GetRandomIdentifier()
	query = fmt.Sprintf("ALTER TABLE houses RENAME COLUMN %s TO %s;", columnName, renamedColumnName)
	_, err = DB.Exec(query)
	if err != nil {
		return err
	}

	query = fmt.Sprintf("ALTER TABLE houses DROP COLUMN %s;", renamedColumnName)
	_, err = DB.Exec(query)
	if err != nil {
		return err
	}

	return nil
}
