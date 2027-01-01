package drivertest

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
)

// ===== Model ===== //

type House struct {
	Id   int64
	Name string
}

func (h House) Scan(res *sql.Rows) error {
	return res.Scan(&h.Id, &h.Name)
}

// ===== SQL Rows Reader  ====== //

type RowScanner interface {
	Scan(res *sql.Rows) error
}

func readSqlRows[T RowScanner](res *sql.Rows) error {
	defer res.Close()

	_, err := res.Columns()
	if err != nil {
		return fmt.Errorf("error in res.Columns(): %v", err)
	}

	for {
		for res.Next() {
			var row T

			if err := row.Scan(res); err != nil {
				return fmt.Errorf("error in res.Scan: %v", err)
			}
		}

		if !res.NextResultSet() {
			break
		}
	}

	if err := res.Err(); err != nil {
		return fmt.Errorf("error in res.Err: %v", err)
	}

	return nil
}

// ===== SQL Result Reader  ====== //

func readSqlResult(res sql.Result, expectedRowsAffected int64) error {
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error in RowsAffected: %v", err)
	}

	if expectedRowsAffected != -1 && rowsAffected != expectedRowsAffected {
		return fmt.Errorf("expected RowsAffected: %v, got: %v", expectedRowsAffected, rowsAffected)
	}

	return nil
}

// ==== getMaxId() for update / delete ==== //

func getMaxId(ctx context.Context) (int64, error) {
	conn, err := DB.Conn(ctx)
	if err != nil {
		return -1, fmt.Errorf("error in DB.Conn: %v", err)
	}
	defer conn.Close()

	query := "SELECT MAX(id) FROM houses;"
	res := conn.QueryRowContext(ctx, query)
	if err := res.Err(); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return -1, fmt.Errorf("error in read res.Err: %v", err)
	}
	var id int64
	err = res.Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return -1, fmt.Errorf("error in read res.Scan: %v", err)
	}

	// Insert an entry if not found
	query = "INSERT INTO houses (name) VALUES ($1) RETURNING id;"
	res = conn.QueryRowContext(ctx, query, rand.Text())
	if err := res.Err(); err != nil {
		return -1, fmt.Errorf("error in insert res.Err: %v", err)
	}

	if err := res.Scan(&id); err != nil {
		return -1, fmt.Errorf("error in insert res.Scan: %v", err)
	}
	return id, nil
}
