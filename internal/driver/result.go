package driver

import (
	"bytes"
	"errors"
	"strconv"

	"github.com/mainlycricket/starks/pkg/logger"
)

type Result struct {
	commandTag   string
	rowsAffected int64
}

// PostgreSQL doesn't return the last inserted id
func (r *Result) LastInsertId() (int64, error) {
	return 0, errors.New("unsupported by PostgreSQL")
}

func (r *Result) RowsAffected() (int64, error) {
	return r.rowsAffected, nil
}

func newResult(commandCompleteData []byte) *Result {
	if len(commandCompleteData) == 0 {
		return &Result{}
	}

	commandCompleteData = bytes.TrimSuffix(commandCompleteData, []byte{0})
	parts := bytes.Split(commandCompleteData, []byte{32})

	logger.Logger.DebugInfo("parts", parts)

	if len(parts) == 1 {
		return &Result{
			commandTag: string(parts[1]),
		}
	}

	tag := string(parts[0])

	var valueString string

	switch tag {
	case "INSERT":
		valueString = string(parts[2])
	default:
		valueString = string(parts[1])
	}

	rowsAffected, _ := strconv.ParseInt(valueString, 10, 64)

	return &Result{
		commandTag:   tag,
		rowsAffected: rowsAffected,
	}
}
