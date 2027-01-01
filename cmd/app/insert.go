package main

import (
	"context"
	"crypto/rand"
	"fmt"
)

func simpleInsertExec() error {
	query := "INSERT INTO houses (name) VALUES ($1);"

	res, err := DB.Exec(query, "Stark")
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	fmt.Println("rows affected in simple insert exec", rowsAffected)

	return nil
}

func contextInsertExec() error {
	query := "INSERT INTO houses (name) VALUES ($1);"

	res, err := DB.ExecContext(context.Background(), query, rand.Text())
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	fmt.Println("rows affected in context insert exec", rowsAffected)

	return nil
}

func insertWithQueryFunc() error {
	q := fmt.Sprintf("INSERT INTO houses (name) VALUES ('%s');", rand.Text())
	res, err := DB.Query(q)
	if err != nil {
		return err
	}

	defer res.Close()

	if err := res.Err(); err != nil {
		return err
	}

	for res.Next() {
	}

	return nil
}
