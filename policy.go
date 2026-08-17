package permitpool

import (
	"fmt"
	"strings"
)

type Policy struct {
	allowedHosts map[string]struct{}
	maxBytes     int64
}

func NewPolicy(hosts []string, maxBytes int64) Policy {
	p := Policy{allowedHosts: map[string]struct{}{}, maxBytes: maxBytes}
	for _, host := range hosts {
		p.allowedHosts[strings.ToLower(host)] = struct{}{}
	}
	return p
}

func (p Policy) Check(request Request) error {
	if _, ok := p.allowedHosts[strings.ToLower(request.Host)]; !ok {
		return fmt.Errorf("%w: %s", ErrHostDenied, request.Host)
	}
	if p.maxBytes > 0 && request.Range.End-request.Range.Start+1 > p.maxBytes {
		return fmt.Errorf("%w: %d", ErrTooLarge, request.Range.End-request.Range.Start+1)
	}
	return nil
}
