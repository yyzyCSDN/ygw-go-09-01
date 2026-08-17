package permitpool

import (
	"context"
	"errors"
	"testing"
)

func testService(t *testing.T, capacity int) (*Service, *Pool, *Registry) {
	t.Helper()
	pool, err := NewPool(capacity)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewRegistry()
	service, err := NewService(pool, registry, NewPolicy([]string{"files.example"}, 10_000), NewProgressLog())
	if err != nil {
		t.Fatal(err)
	}
	return service, pool, registry
}

func TestStartFullDownloadAndFinish(t *testing.T) {
	service, pool, registry := testService(t, 2)
	request := Request{ID: "download-1", OwnerID: "team-a", URL: "https://files.example/a", Host: "files.example", Size: 5000, Range: &ByteRange{Start: 0, End: 5000}, Tags: []string{"daily"}}
	transfer, err := service.Start(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if transfer.Permit.Start != 0 || transfer.Permit.End != 5000 || len(pool.Snapshot()) != 1 {
		t.Fatalf("transfer=%+v", transfer)
	}
	if err := service.Finish(request.ID, 5000); err != nil {
		t.Fatal(err)
	}
	stored, err := registry.Get(request.ID)
	if err != nil || stored.Status != StatusDone {
		t.Fatalf("stored=%+v err=%v", stored, err)
	}
}

func TestStartFullDownloadOmitsRange(t *testing.T) {
	// A full-file download carries only the file size and omits the byte range,
	// which must default to [0, Size) rather than panic.
	service, pool, _ := testService(t, 2)
	request := Request{ID: "full-download", OwnerID: "team-a", URL: "https://files.example/a", Host: "files.example", Size: 4000, Tags: []string{"daily"}}
	transfer, err := service.Start(context.Background(), request)
	if err != nil {
		t.Fatalf("expected full download to start, got %v", err)
	}
	if transfer.Permit.Start != 0 || transfer.Permit.End != request.Size {
		t.Fatalf("expected permit [0,%d), got [%d,%d)", request.Size, transfer.Permit.Start, transfer.Permit.End)
	}
	if len(pool.Snapshot()) != 1 {
		t.Fatalf("expected 1 active transfer, got %d", len(pool.Snapshot()))
	}
}

func TestStartSegmentDownloadHonorsRange(t *testing.T) {
	// A segment download carries an explicit byte range that must be honored.
	service, pool, _ := testService(t, 2)
	request := Request{ID: "segment-download", OwnerID: "team-a", URL: "https://files.example/a", Host: "files.example", Size: 5000, Range: &ByteRange{Start: 1000, End: 3000}, Tags: []string{"daily"}}
	transfer, err := service.Start(context.Background(), request)
	if err != nil {
		t.Fatalf("expected segment download to start, got %v", err)
	}
	if transfer.Permit.Start != 1000 || transfer.Permit.End != 3000 {
		t.Fatalf("expected permit [1000,3000), got [%d,%d)", transfer.Permit.Start, transfer.Permit.End)
	}
	if len(pool.Snapshot()) != 1 {
		t.Fatalf("expected 1 active transfer, got %d", len(pool.Snapshot()))
	}
}

func TestStartRejectsInvalidRanges(t *testing.T) {
	service, _, _ := testService(t, 2)
	cases := []struct {
		name string
		rng  *ByteRange
	}{
		{"negative start", &ByteRange{Start: -1, End: 10}},
		{"empty range", &ByteRange{Start: 100, End: 100}},
		{"end exceeds size", &ByteRange{Start: 0, End: 5001}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := Request{ID: "bad-range", OwnerID: "team-a", Host: "files.example", Size: 5000, Range: tc.rng}
			if _, err := service.Start(context.Background(), request); !errors.Is(err, ErrInvalidRequest) {
				t.Fatalf("expected ErrInvalidRequest, got %v", err)
			}
		})
	}
}

func TestPolicyAndCodec(t *testing.T) {
	service, _, registry := testService(t, 1)
	_, err := service.Start(context.Background(), Request{ID: "blocked", OwnerID: "team", Host: "other.example", Size: 10, Range: &ByteRange{Start: 0, End: 10}})
	if !errors.Is(err, ErrHostDenied) {
		t.Fatalf("expected host denial, got %v", err)
	}
	data, err := EncodeTransfers(registry.List())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeTransfers(data); err != nil {
		t.Fatal(err)
	}
}
