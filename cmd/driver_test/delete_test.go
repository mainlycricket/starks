package drivertest

import (
	"testing"
)

func TestDeleteWithoutReturningValues(t *testing.T) {
	maxId, err := getMaxId(t.Context())
	if err != nil {
		t.Error("error in getMaxId", err)
	}

	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := "DELETE FROM houses WHERE id = $1;"

	res, err := conn.ExecContext(t.Context(), query, maxId)
	if err != nil {
		t.Error("error in ExecContext", err)
	}

	if err := readSqlResult(res, 1); err != nil {
		t.Error("error in readSqlResult", err)
	}
}

func TestDeleteWithReturningValues(t *testing.T) {
	maxId, err := getMaxId(t.Context())
	if err != nil {
		t.Error("error in getMaxId", err)
	}

	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := "DELETE FROM houses WHERE id = $1 RETURNING id;"

	res := conn.QueryRowContext(t.Context(), query, maxId)
	if err := res.Err(); err != nil {
		t.Error("error in res.Err", err)
	}

	var deletedId int64
	if err := res.Scan(&deletedId); err != nil {
		t.Error("error in res.Scan", err)
	}

	if deletedId != maxId {
		t.Errorf("deletedId %d is not equal to maxId %d", deletedId, maxId)
	}
}
