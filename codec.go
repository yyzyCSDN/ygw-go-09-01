package permitpool

import (
	"encoding/json"
	"fmt"
)

func EncodeTransfers(values []Transfer) ([]byte, error) {
	copyValues := make([]Transfer, len(values))
	for index, value := range values {
		copyValues[index] = cloneTransfer(value)
	}
	data, err := json.Marshal(copyValues)
	if err != nil {
		return nil, fmt.Errorf("encode transfers: %w", err)
	}
	return data, nil
}
func DecodeTransfers(data []byte) ([]Transfer, error) {
	var values []Transfer
	if err := json.Unmarshal(data, &values); err != nil {
		return nil, fmt.Errorf("decode transfers: %w", err)
	}
	for index, value := range values {
		values[index] = cloneTransfer(value)
	}
	return values, nil
}
