package drivertest

import (
	"crypto/rand"
	"testing"
)

func TestUpdateWithoutReturningValues(t *testing.T) {
	maxId, err := getMaxId(t.Context())
	if err != nil {
		t.Error("error in getMaxId", err)
	}

	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := "UPDATE houses SET name = $1 WHERE id = $2;"

	res, err := conn.ExecContext(t.Context(), query, rand.Text(), maxId)
	if err != nil {
		t.Error("error in ExecContext", err)
	}

	if err := readSqlResult(res, 1); err != nil {
		t.Error("error in readSqlResult", err)
	}
}

func TestStmtUpdateWithoutReturningValues(t *testing.T) {
	maxId, err := getMaxId(t.Context())
	if err != nil {
		t.Error("error in getMaxId", err)
	}

	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := "UPDATE houses SET name = $1 WHERE id = $2;"
	stmt, err := conn.PrepareContext(t.Context(), query)
	if err != nil {
		t.Error("error in PrepareContext", err)
	}
	defer stmt.Close()

	res, err := stmt.ExecContext(t.Context(), rand.Text(), maxId)
	if err != nil {
		t.Error("error in ExecContext", err)
	}

	if err := readSqlResult(res, 1); err != nil {
		t.Error("error in readSqlResult", err)
	}
}

func TestUpdateWithReturningValues(t *testing.T) {
	maxId, err := getMaxId(t.Context())
	if err != nil {
		t.Error("error in getMaxId", err)
	}

	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := "UPDATE houses SET name = $1 WHERE id = $2 RETURNING id;"

	res := conn.QueryRowContext(t.Context(), query, rand.Text(), maxId)
	if err := res.Err(); err != nil {
		t.Error("error in QueryRowContext", err)
	}

	var updatedId int64
	if err := res.Scan(&updatedId); err != nil {
		t.Error("error in res.Scan", err)
	}

	if updatedId != maxId {
		t.Errorf("expected updatedId: %v, got: %v", maxId, updatedId)
	}
}

func TestStmtUpdateWithReturningValues(t *testing.T) {
	maxId, err := getMaxId(t.Context())
	if err != nil {
		t.Error("error in getMaxId", err)
	}

	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := "UPDATE houses SET name = $1 WHERE id = $2 RETURNING id;"
	stmt, err := conn.PrepareContext(t.Context(), query)
	if err != nil {
		t.Error("error in PrepareContext", err)
	}
	defer stmt.Close()

	row := stmt.QueryRowContext(t.Context(), rand.Text(), maxId)
	if err := row.Err(); err != nil {
		t.Error("error in QueryRowContext", err)
	}

	var updatedId int64
	if err := row.Scan(&updatedId); err != nil {
		t.Error("error in Scan", err)
	}

	if updatedId != maxId {
		t.Errorf("expected updatedId: %v, got: %v", maxId, updatedId)
	}
}
