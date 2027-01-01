package query

import (
	"context"
	"io"

	"github.com/mainlycricket/starks/internal/messages"
	byte_utils "github.com/mainlycricket/starks/pkg/byte-utils"
)

func WriteSimpleQuery(ctx context.Context, w io.Writer, query string) error {
	b, err := getSimpleQueryBytes(ctx, query)
	if err != nil {
		return err
	}
	if _, err := w.Write(b); err != nil {
		return err
	}
	return nil
}

func getSimpleQueryBytes(_ context.Context, query string) ([]byte, error) {
	queryBytes := byte_utils.GetTerminatedBytes(query)

	msg, err := messages.PrepareFrontendBytes('Q', queryBytes)
	if err != nil {
		return nil, err
	}

	return msg, nil
}
