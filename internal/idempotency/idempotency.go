package idempotency

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

func OperationKey(operationType, domain string, payload any) string {
	payloadJSON, _ := json.Marshal(payload)
	raw := fmt.Sprintf("%s|%s|%s", operationType, domain, string(payloadJSON))
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:16])
}
