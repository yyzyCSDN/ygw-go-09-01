package permitpool

import (
	"fmt"
	"strings"
)

func NormalizeRequest(request Request) (Request, error) {
	if strings.TrimSpace(request.ID) == "" || strings.TrimSpace(request.OwnerID) == "" || strings.TrimSpace(request.Host) == "" {
		return Request{}, fmt.Errorf("%w: id, owner and host are required", ErrInvalidRequest)
	}
	if request.Size <= 0 {
		return Request{}, fmt.Errorf("%w: size must be positive", ErrInvalidRequest)
	}
	// A full-file download carries only the file size and omits the byte range,
	// so default it to the entire file [0, Size). An explicit range is still
	// validated strictly below.
	if request.Range == nil {
		request.Range = &ByteRange{Start: 0, End: request.Size}
	}
	if request.Range.Start < 0 || request.Range.End <= request.Range.Start || request.Range.End > request.Size {
		return Request{}, fmt.Errorf("%w: byte range [%d,%d)", ErrInvalidRequest, request.Range.Start, request.Range.End)
	}
	request.Tags = append([]string(nil), request.Tags...)
	return request, nil
}
