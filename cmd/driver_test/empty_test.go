package drivertest

import "testing"

func TestQueryEmptyStatement(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := ""
	res, err := conn.QueryContext(t.Context(), query)
	if err != nil {
		t.Error("error in QueryContext:", err)
	}

	for res.Next() {
	}

	if err := res.Err(); err != nil {
		t.Error("error in res.Err", err)
	}
}

func TestQueryEmptyStatements(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := ";;"
	res, err := conn.QueryContext(t.Context(), query)
	if err != nil {
		t.Error("error in QueryContext:", err)
	}

	for res.Next() {
		if !res.NextResultSet() {
			break
		}
	}

	if err := res.Err(); err != nil {
		t.Error("error in res.Err", err)
	}
}

func TestExecEmptyStatement(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := ""
	res, err := conn.ExecContext(t.Context(), query)
	if err != nil {
		t.Error("error in QueryContext:", err)
	}

	_, err = res.RowsAffected()
	if err != nil {
		t.Error("err in res.RowsAffected", err)
	}
}

func TestStmtQueryEmptyStatement(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := ""
	stmt, err := conn.PrepareContext(t.Context(), query)
	if err != nil {
		t.Error("error in conn.PrepareContext", err)
	}

	defer stmt.Close()

	res, err := stmt.QueryContext(t.Context())
	if err != nil {
		t.Error("error in QueryContext:", err)
	}

	for res.Next() {
	}

	if err := res.Err(); err != nil {
		t.Error("error in res.Err", err)
	}
}

func TestStmtExecEmptyStatement(t *testing.T) {
	conn, err := DB.Conn(t.Context())
	if err != nil {
		t.Error("error in DB.conn", err)
	}
	defer conn.Close()

	query := ""
	stmt, err := conn.PrepareContext(t.Context(), query)
	if err != nil {
		t.Error("error in conn.PrepareContext", err)
	}

	defer stmt.Close()

	res, err := stmt.ExecContext(t.Context())
	if err != nil {
		t.Error("error in ExecContext:", err)
	}

	_, err = res.RowsAffected()
	if err != nil {
		t.Error("err in res.RowsAffected", err)
	}
}
