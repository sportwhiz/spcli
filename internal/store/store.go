package store

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/sportwhiz/spcli/internal/config"
)

const OperationsFile = "operations.jsonl"

type OperationRecord struct {
	OperationKey     string    `json:"operation_key"`
	AsyncOperationID string    `json:"async_operation_id"`
	Type             string    `json:"type"`
	Domain           string    `json:"domain"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
}

func operationsPath() (string, error) {
	dir, err := config.EnsureDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, OperationsFile), nil
}

func LoadOperations() ([]OperationRecord, error) {
	path, err := operationsPath()
	if err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDONLY, 0o600)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	out := make([]OperationRecord, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 {
			continue
		}
		var rec OperationRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, scanner.Err()
}

func writeOperations(path string, records []OperationRecord) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()
	enc := json.NewEncoder(file)
	for _, rec := range records {
		if err := enc.Encode(rec); err != nil {
			return err
		}
	}
	return file.Sync()
}

func AppendOperation(record OperationRecord) error {
	records, err := LoadOperations()
	if err != nil {
		return err
	}
	records = append(records, record)
	path, err := operationsPath()
	if err != nil {
		return err
	}
	return writeOperations(path, records)
}

func UpsertOperation(record OperationRecord) error {
	records, err := LoadOperations()
	if err != nil {
		return err
	}
	for i := range records {
		if records[i].OperationKey == record.OperationKey {
			records[i] = record
			path, err := operationsPath()
			if err != nil {
				return err
			}
			return writeOperations(path, records)
		}
	}
	records = append(records, record)
	path, err := operationsPath()
	if err != nil {
		return err
	}
	return writeOperations(path, records)
}

func FindByOperationKey(key string) (*OperationRecord, error) {
	records, err := LoadOperations()
	if err != nil {
		return nil, err
	}
	for _, rec := range records {
		if rec.OperationKey == key {
			copy := rec
			return &copy, nil
		}
	}
	return nil, nil
}

func FindByAsyncID(operationID string) (*OperationRecord, error) {
	records, err := LoadOperations()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	for _, rec := range records {
		if rec.AsyncOperationID == operationID {
			copy := rec
			return &copy, nil
		}
	}
	return nil, nil
}
