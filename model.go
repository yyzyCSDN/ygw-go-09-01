package permitpool

import "time"

type ByteRange struct{ Start, End int64 }

type Request struct {
	ID       string
	OwnerID  string
	URL      string
	Host     string
	Size     int64
	Priority int
	Range    *ByteRange
	Tags     []string
}

type Permit struct {
	RequestID string
	OwnerID   string
	Host      string
	Start     int64
	End       int64
	Tags      []string
	GrantedAt time.Time
}

type TransferStatus string

const (
	StatusActive TransferStatus = "active"
	StatusDone   TransferStatus = "done"
)

type Transfer struct {
	Permit    Permit
	Status    TransferStatus
	BytesRead int64
}

func clonePermit(value Permit) Permit {
	out := value
	out.Tags = append([]string(nil), value.Tags...)
	return out
}
func cloneTransfer(value Transfer) Transfer {
	out := value
	out.Permit = clonePermit(value.Permit)
	return out
}
