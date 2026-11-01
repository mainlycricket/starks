package drivertest

import (
	"testing"
)

func TestSelectSingleResultSetWithoutArgs(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := "SELECT id, name FROM houses WHERE id > 0;"
	res, err := conn.QueryContext(t.Context(), query)
	if err != nil {
		t.Error("error in QueryContext:", err)
	}

	if err := readSqlRows[House](res); err != nil {
		t.Error("error in readSqlRows:", err)
	}
}

func TestStmtSelectSingleResultSetWithoutArgs(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := "SELECT id, name FROM houses WHERE id > 0;"
	stmt, err := conn.PrepareContext(t.Context(), query)
	if err != nil {
		t.Error("error in PrepareContext", err)
	}
	defer stmt.Close()

	res, err := stmt.QueryContext(t.Context())
	if err != nil {
		t.Error("error in QueryContext:", err)
	}

	if err := readSqlRows[House](res); err != nil {
		t.Error("error in readSqlRows:", err)
	}
}

func TestSelectSingleResultSetWithArgs(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := "SELECT id, name FROM houses WHERE id > $1;"
	res, err := conn.QueryContext(t.Context(), query, 5)
	if err != nil {
		t.Error("error in QueryContext:", err)
	}

	if err := readSqlRows[House](res); err != nil {
		t.Error("error in readSqlRows:", err)
	}
}

func TestStmtSelectSingleResultSetWithArgs(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := "SELECT id, name FROM houses WHERE id > $1;"

	stmt, err := conn.PrepareContext(t.Context(), query)
	if err != nil {
		t.Error("error in Prepare Context", err)
	}
	defer stmt.Close()

	res, err := stmt.QueryContext(t.Context(), 5)
	if err != nil {
		t.Error("error in QueryContext:", err)
	}

	if err := readSqlRows[House](res); err != nil {
		t.Error("error in readSqlRows:", err)
	}
}

func TestSelectMultipleResultSetWithoutArgs(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := "SELECT id, name FROM houses WHERE id > 5; SELECT id, name FROM houses WHERE id < 5;"
	res, err := conn.QueryContext(t.Context(), query)
	if err != nil {
		t.Error("error in QueryContext:", err)
	}

	if err := readSqlRows[House](res); err != nil {
		t.Error("error in readSqlRows:", err)
	}
}

func TestSelectSingleRowWithoutArgs(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := "SELECT id, name FROM houses ORDER BY id LIMIT 1;"
	row := conn.QueryRowContext(t.Context(), query)

	if err := row.Err(); err != nil {
		t.Error("error in QueryRowContext:", err)
	}

	var house House
	if err := row.Scan(&house.Id, &house.Name); err != nil {
		t.Error("error in Scan", err)
	}
}

func TestStmtSelectSingleRowWithoutArgs(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := "SELECT id, name FROM houses ORDER BY id LIMIT 1;"
	stmt, err := conn.PrepareContext(t.Context(), query)
	if err != nil {
		t.Error("error in PrepareContext", err)
	}
	defer stmt.Close()

	row := stmt.QueryRowContext(t.Context())

	if err := row.Err(); err != nil {
		t.Error("error in QueryRowContext:", err)
	}

	var house House
	if err := row.Scan(&house.Id, &house.Name); err != nil {
		t.Error("error in Scan", err)
	}
}

func TestSelectSingleRowWithArgs(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := "SELECT COUNT(DISTINCT id) FROM houses WHERE id > $1;"
	row := conn.QueryRowContext(t.Context(), query, 5)

	if err := row.Err(); err != nil {
		t.Error("error in QueryRowContext:", err)
	}

	var count int
	if err := row.Scan(&count); err != nil {
		t.Error("error in Scan", err)
	}
}

func TestStmtSelectSingleRowWithArgs(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := "SELECT COUNT(DISTINCT id) FROM houses WHERE id > $1;"
	stmt, err := conn.PrepareContext(t.Context(), query)
	if err != nil {
		t.Error("error in PrepareContext", err)
	}
	defer stmt.Close()

	row := stmt.QueryRowContext(t.Context(), 5)

	if err := row.Err(); err != nil {
		t.Error("error in QueryRowContext:", err)
	}

	var count int
	if err := row.Scan(&count); err != nil {
		t.Error("error in Scan", err)
	}
}
