package drivertest

import (
	"crypto/rand"
	"fmt"
	"testing"
)

func TestInsertOneRowWithoutReturningValues(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Fatal("error in DB.conn", err)
	}
	defer conn.Close()

	query := "INSERT INTO houses (name) VALUES ($1);"

	res, err := conn.ExecContext(t.Context(), query, rand.Text())
	if err != nil {
		t.Fatal("error in ExecContext", err)
	}

	if err := readSqlResult(res, 1); err != nil {
		t.Fatal("error in readSqlResult", err)
	}
}

func TestInsertOneRowWithQueryFunc(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Fatal("error in DB.conn", err)
	}
	defer conn.Close()

	query := fmt.Sprintf("INSERT INTO houses (name) VALUES ('%s')", rand.Text())

	res, err := conn.QueryContext(t.Context(), query)
	if err != nil {
		t.Fatal("error in ExecContext", err)
	}

	defer res.Close()

	for res.Next() {
	}

	if err := res.Err(); err != nil {
		t.Fatal("error in res.Err()", err)
	}
}

func TestStmtInsertOneRowWithoutReturningValues(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Fatal("error in DB.conn", err)
	}
	defer conn.Close()

	query := "INSERT INTO houses (name) VALUES ($1);"
	stmt, err := conn.PrepareContext(t.Context(), query)
	if err != nil {
		t.Fatal("error in PrepareContext", err)
	}
	defer stmt.Close()

	res, err := stmt.ExecContext(t.Context(), rand.Text())
	if err != nil {
		t.Fatal("error in ExecContext", err)
	}

	if err := readSqlResult(res, 1); err != nil {
		t.Fatal("error in readSqlResult", err)
	}
}

func TestInsertOneRowWithReturningValues(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Fatal("error in DB.Conn", err)
	}
	defer conn.Close()

	query := "INSERT INTO houses (name) VALUES ($1) RETURNING id;"

	res := conn.QueryRowContext(t.Context(), query, rand.Text())
	if err := res.Err(); err != nil {
		t.Fatal("error in QueryRowContext", err)
	}

	var id int64
	if err := res.Scan(&id); err != nil {
		t.Fatal("error in Scan", err)
	}
}

func TestStmtInsertOneRowWithReturningValues(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Fatal("error in DB.conn", err)
	}
	defer conn.Close()

	query := "INSERT INTO houses (name) VALUES ($1) RETURNING id;"
	stmt, err := conn.PrepareContext(t.Context(), query)
	if err != nil {
		t.Fatal("error in PrepareContext", err)
	}
	defer stmt.Close()

	row := stmt.QueryRowContext(t.Context(), rand.Text())
	if err := row.Err(); err != nil {
		t.Fatal("error in QueryRowContext", err)
	}

	var id int64
	if err := row.Scan(&id); err != nil {
		t.Fatal("error in Scan", err)
	}
}

func TestInsertMultipleRowsWithoutReturningValues(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Fatal("error in DB.conn", err)
	}
	defer conn.Close()

	query := "INSERT INTO houses (name) VALUES ($1), ($2);"

	res, err := conn.ExecContext(t.Context(), query, rand.Text(), rand.Text())
	if err != nil {
		t.Fatal("error in ExecContext", err)
	}

	if err := readSqlResult(res, 2); err != nil {
		t.Fatal("error in readSqlResult", err)
	}
}

func TestStmtInsertMultipleRowsWithoutReturningValues(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Fatal("error in DB.conn", err)
	}
	defer conn.Close()

	query := "INSERT INTO houses (name) VALUES ($1), ($2);"
	stmt, err := conn.PrepareContext(t.Context(), query)
	if err != nil {
		t.Fatal("error in PrepareContext", err)
	}
	defer stmt.Close()

	res, err := stmt.ExecContext(t.Context(), rand.Text(), rand.Text())
	if err != nil {
		t.Fatal("error in ExecContext", err)
	}

	if err := readSqlResult(res, 2); err != nil {
		t.Fatal("error in readSqlResult", err)
	}
}

func TestInsertMultipleRowsWithReturningValues(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Fatal("error in DB.conn", err)
	}
	defer conn.Close()

	query := "INSERT INTO houses (name) VALUES ($1), ($2) RETURNING id;"

	res, err := conn.QueryContext(t.Context(), query, rand.Text(), rand.Text())
	if err != nil {
		t.Fatal("error in QueryContext", err)
	}

	defer res.Close()

	for res.Next() {
		var id int64
		if err := res.Scan(&id); err != nil {
			t.Fatal("error in Scan", err)
		}
	}

	if err := res.Err(); err != nil {
		t.Fatal("error in res.Err", err)
	}
}

func TestStmtInsertMultipleRowsWithReturningValues(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Fatal("error in DB.conn", err)
	}
	defer conn.Close()

	query := "INSERT INTO houses (name) VALUES ($1), ($2) RETURNING id;"
	stmt, err := conn.PrepareContext(t.Context(), query)
	if err != nil {
		t.Fatal("error in PrepareContext", err)
	}
	defer stmt.Close()

	res, err := stmt.QueryContext(t.Context(), rand.Text(), rand.Text())
	if err != nil {
		t.Fatal("error in QueryContext", err)
	}

	defer res.Close()

	for res.Next() {
		var id int64
		if err := res.Scan(&id); err != nil {
			t.Fatal("error in Scan", err)
		}
	}

	if err := res.Err(); err != nil {
		t.Fatal("error in res.Err", err)
	}
}
