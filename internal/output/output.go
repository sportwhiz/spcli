package output

import (
	"encoding/json"
	"io"
	"sort"
	"time"

	apperr "github.com/sportwhiz/spcli/internal/errors"
)

type Envelope struct {
	Command          string           `json:"command"`
	TimestampUTC     string           `json:"timestamp_utc"`
	RequestID        string           `json:"request_id"`
	Result           any              `json:"result,omitempty"`
	Error            *apperr.AppError `json:"error,omitempty"`
	AsyncOperationID string           `json:"async_operation_id,omitempty"`
	AsyncStatus      string           `json:"async_status,omitempty"`
	AsyncType        string           `json:"async_type,omitempty"`
	Waited           bool             `json:"waited,omitempty"`
}

type Writer struct {
	Out io.Writer
}

func NewWriter(out io.Writer) *Writer {
	return &Writer{Out: out}
}

func (w *Writer) EmitJSON(command, requestID string, result any, err *apperr.AppError, asyncOperationID, asyncStatus, asyncType string, waited bool) error {
	payload := Envelope{
		Command:          command,
		TimestampUTC:     time.Now().UTC().Format(time.RFC3339),
		RequestID:        requestID,
		Result:           normalize(result),
		Error:            err,
		AsyncOperationID: asyncOperationID,
		AsyncStatus:      asyncStatus,
		AsyncType:        asyncType,
		Waited:           waited,
	}
	enc := json.NewEncoder(w.Out)
	enc.SetEscapeHTML(false)
	return enc.Encode(payload)
}

func (w *Writer) EmitNDJSON(command, requestID string, records []any, asyncOperationID, asyncStatus, asyncType string, waited bool) error {
	enc := json.NewEncoder(w.Out)
	enc.SetEscapeHTML(false)
	for _, rec := range records {
		payload := Envelope{
			Command:          command,
			TimestampUTC:     time.Now().UTC().Format(time.RFC3339),
			RequestID:        requestID,
			Result:           normalize(rec),
			AsyncOperationID: asyncOperationID,
			AsyncStatus:      asyncStatus,
			AsyncType:        asyncType,
			Waited:           waited,
		}
		if err := enc.Encode(payload); err != nil {
			return err
		}
	}
	return nil
}

func normalize(v any) any {
	switch t := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(t))
		for key := range t {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		out := make(map[string]any, len(keys))
		for _, key := range keys {
			out[key] = normalize(t[key])
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i := range t {
			out[i] = normalize(t[i])
		}
		return out
	default:
		return v
	}
}
