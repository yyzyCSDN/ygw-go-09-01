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

// TestSchedulerMixedPriorityDispatch verifies that Next dispatches tasks in
// descending priority order regardless of insertion order, so a high-priority
// security patch is served before a low-priority thumbnail job.
func TestSchedulerMixedPriorityDispatch(t *testing.T) {
	scheduler := new(Scheduler)
	// Insert in a deliberately mixed order: thumbnail(1), archive(5),
	// security-patch(50), batch(5).
	scheduler.Add(Request{ID: "thumbnail", Priority: 1})
	scheduler.Add(Request{ID: "archive", Priority: 5})
	scheduler.Add(Request{ID: "security-patch", Priority: 50})
	scheduler.Add(Request{ID: "batch", Priority: 5})

	// Higher priority must be served first; ties keep insertion order, so the
	// archive (added before the batch) precedes the batch.
	want := []string{"security-patch", "archive", "batch", "thumbnail"}
	for i, wantID := range want {
		got, err := scheduler.Next()
		if err != nil {
			t.Fatalf("Next %d: unexpected error %v", i, err)
		}
		if got.ID != wantID {
			t.Fatalf("Next %d: got %q want %q", i, got.ID, wantID)
		}
	}
	if _, err := scheduler.Next(); err == nil {
		t.Fatalf("expected empty-queue error, got nil")
	}
}

// TestSchedulerSamePriorityFIFO verifies that tasks sharing a priority keep
// their insertion order (first in, first out).
func TestSchedulerSamePriorityFIFO(t *testing.T) {
	scheduler := new(Scheduler)
	scheduler.Add(Request{ID: "same-1", Priority: 10})
	scheduler.Add(Request{ID: "same-2", Priority: 10})
	scheduler.Add(Request{ID: "same-3", Priority: 10})

	want := []string{"same-1", "same-2", "same-3"}
	for i, wantID := range want {
		got, err := scheduler.Next()
		if err != nil {
			t.Fatalf("Next %d: unexpected error %v", i, err)
		}
		if got.ID != wantID {
			t.Fatalf("Next %d: got %q want %q", i, got.ID, wantID)
		}
	}
	if _, err := scheduler.Next(); err == nil {
		t.Fatalf("expected empty-queue error, got nil")
	}
}
