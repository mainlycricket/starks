package query

import (
	"bytes"
	"context"
	"database/sql/driver"
	"fmt"
	"io"

	"github.com/mainlycricket/starks/internal/messages"
	"github.com/mainlycricket/starks/internal/types"
	byte_utils "github.com/mainlycricket/starks/pkg/byte-utils"
	"github.com/mainlycricket/starks/pkg/logger"
)

func PrepareStatement(ctx context.Context, wr io.ReadWriter, q, statementName string) error {
	logger.Logger.DebugInfo("query PrepareStatement invoked")

	if err := writeParseCommand(ctx, wr, q, statementName); err != nil {
		logger.Logger.DebugInfo("error in writeParseCommand in prepare stmt", err)
		return err
	}

	if err := writeSyncCommand(ctx, wr); err != nil {
		logger.Logger.DebugInfo("error in writeSyncCommand in prepare stmt", err)
		return err
	}

	if err := readParseResponse(ctx, wr); err != nil {
		logger.Logger.DebugInfo("error in readParseResponse in prepare stmt", err)
		return err
	}

	if err := readSyncResponse(ctx, wr); err != nil {
		logger.Logger.DebugInfo("error in readSyncResponse in prepare stmt", err)
		return err
	}

	logger.Logger.DebugInfo("query PrepareStatement finished")

	return nil
}

func WriteExecStatement(ctx context.Context, wr io.ReadWriter, statementName, portalName string, args []driver.Value) error {
	logger.Logger.DebugInfo("query WriteExecStatement invoked")

	argValues := make([]driver.NamedValue, 0, len(args))
	for _, arg := range args {
		argValues = append(argValues, driver.NamedValue{Value: arg})
	}

	if err := writeBindCommand(ctx, wr, statementName, portalName, argValues); err != nil {
		logger.Logger.DebugInfo("error in writeBindCommand in exec stmt", err)
		return err
	}

	if err := writeDescribeCommand(ctx, wr, statementName); err != nil {
		logger.Logger.DebugInfo("error in writeDescribeCommand in exec stmt", err)
		return err
	}

	if err := writeExecuteCommand(ctx, wr, portalName); err != nil {
		logger.Logger.DebugInfo("error in writeExecuteCommand in exec stmt", err)
		return err
	}

	if err := writeSyncCommand(ctx, wr); err != nil {
		logger.Logger.DebugInfo("error in writeSyncCommand in exec stmt", err)
		return err
	}

	logger.Logger.DebugInfo("query WriteExecStatement finished")

	return nil
}

func ReadExecStmtResp(ctx context.Context, r io.ReadWriter) (*types.ExtenededQueryRespData, error) {
	if err := readBindResponse(ctx, r); err != nil {
		logger.Logger.DebugInfo("error in readBindResponse in exec stmt", err)
		return nil, err
	}

	return readExecResponse(ctx, r)
}

func ReadStmtQueryResp(ctx context.Context, r io.ReadWriter) ([]byte, error) {
	if err := readBindResponse(ctx, r); err != nil {
		return nil, err
	}

	if _, err := messages.ReadBackendMessageByType(r, 't'); err != nil {
		return nil, err
	}

	messageType, data, err := messages.ReadBackendMessage(r)
	if err != nil {
		return nil, err
	}

	if messageType != 'T' && messageType != 'n' {
		return nil, fmt.Errorf("unexpected message %v: %s", messageType, string(data))
	}

	return data, nil
}

func WriteStmtCloseMsg(ctx context.Context, w io.Writer, statementName string) error {
	logger.Logger.DebugInfo("WriteStmtCloseMsg invoked", "statementName", statementName)

	terminatedStmtName := byte_utils.GetTerminatedBytes(statementName)
	payloadBytes := [][]byte{{'S'}, terminatedStmtName}
	data := bytes.Join(payloadBytes, nil)

	msg, err := messages.PrepareFrontendBytes('C', data)
	if err != nil {
		logger.Logger.DebugError("error in PrepareFrontendBytes in WriteStmtCloseMsg", "statementName", statementName, "err", err)
		return err
	}

	if _, err := w.Write(msg); err != nil {
		logger.Logger.DebugError("error in w.Write in WriteStmtCloseMsg", "statementName", statementName, "err", err)
		return err
	}

	if err := writeSyncCommand(ctx, w); err != nil {
		logger.Logger.DebugError("error in writeSyncCommand in WriteStmtCloseMsg", "statementName", statementName, "err", err)
		return err
	}

	logger.Logger.DebugInfo("WriteStmtCloseMsg finished", "statementName", statementName)
	return nil
}

func ReadStmtCloseResp(ctx context.Context, r io.Reader) error {
	logger.Logger.DebugInfo("ReadStmtCloseResp invoked")

	_, err := messages.ReadBackendMessageByType(r, '3')
	if err != nil {
		logger.Logger.DebugError("error in ReadBackendMessageByType in ReadStmtCloseResp", "err", err)
		return err
	}

	if err := readSyncResponse(ctx, r); err != nil {
		logger.Logger.DebugError("error in readSyncResponse in ReadStmtCloseResp", "err", err)
		return err
	}

	logger.Logger.DebugInfo("ReadStmtCloseResp finished")
	return nil
}
