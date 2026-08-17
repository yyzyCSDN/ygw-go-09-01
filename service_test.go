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

func TestStartFullDownloadDefaultsRange(t *testing.T) {
	service, _, _ := testService(t, 1)
	request := Request{ID: "full-file", OwnerID: "team-full", Host: "files.example", Size: 4096}
	transfer, err := service.Start(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if transfer.Permit.Start != 0 || transfer.Permit.End != request.Size {
		t.Fatalf("range=[%d,%d)", transfer.Permit.Start, transfer.Permit.End)
	}
}

func TestNormalizeRequestRejectsInvalidExplicitRanges(t *testing.T) {
	tests := []ByteRange{
		{Start: -1, End: 10},
		{Start: 5, End: 5},
		{Start: 0, End: 11},
	}
	for _, byteRange := range tests {
		request := Request{ID: "partial", OwnerID: "team", Host: "files.example", Size: 10, Range: &byteRange}
		if _, err := NormalizeRequest(request); !errors.Is(err, ErrInvalidRequest) {
			t.Fatalf("range [%d,%d): expected invalid request, got %v", byteRange.Start, byteRange.End, err)
		}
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
