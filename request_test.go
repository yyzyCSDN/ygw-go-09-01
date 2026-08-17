package permitpool

import (
	"errors"
	"testing"
)

func baseRequest() Request {
	return Request{ID: "download-1", OwnerID: "team-a", Host: "files.example", Size: 5000}
}

func TestNormalizeRequestFullDownloadDefaultsRange(t *testing.T) {
	// A full-file download carries only the size and omits the byte range.
	request := baseRequest()
	normalized, err := NormalizeRequest(request)
	if err != nil {
		t.Fatalf("expected full download to normalize, got %v", err)
	}
	if normalized.Range == nil {
		t.Fatal("expected default range to be materialized")
	}
	if normalized.Range.Start != 0 || normalized.Range.End != request.Size {
		t.Fatalf("expected [0,%d), got [%d,%d)", request.Size, normalized.Range.Start, normalized.Range.End)
	}
}

func TestNormalizeRequestExplicitRangePreserved(t *testing.T) {
	request := baseRequest()
	request.Range = &ByteRange{Start: 1000, End: 3000}
	normalized, err := NormalizeRequest(request)
	if err != nil {
		t.Fatalf("expected explicit range to normalize, got %v", err)
	}
	if normalized.Range.Start != 1000 || normalized.Range.End != 3000 {
		t.Fatalf("expected [1000,3000), got [%d,%d)", normalized.Range.Start, normalized.Range.End)
	}
}

func TestNormalizeRequestRejectsInvalidRanges(t *testing.T) {
	cases := []struct {
		name  string
		rng   *ByteRange
		size  int64
	}{
		{"negative start", &ByteRange{Start: -1, End: 10}, 5000},
		{"empty range end equals start", &ByteRange{Start: 100, End: 100}, 5000},
		{"empty range end before start", &ByteRange{Start: 300, End: 100}, 5000},
		{"zero value range is empty", &ByteRange{}, 5000},
		{"end exceeds size", &ByteRange{Start: 0, End: 5001}, 5000},
		{"end exceeds size by segment", &ByteRange{Start: 4000, End: 6000}, 5000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := baseRequest()
			request.Size = tc.size
			request.Range = tc.rng
			if _, err := NormalizeRequest(request); !errors.Is(err, ErrInvalidRequest) {
				t.Fatalf("expected ErrInvalidRequest, got %v", err)
			}
		})
	}
}

func TestNormalizeRequestRejectsBadSizeAndIdentity(t *testing.T) {
	if _, err := NormalizeRequest(Request{OwnerID: "team-a", Host: "files.example", Size: 5000}); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("missing id: expected ErrInvalidRequest, got %v", err)
	}
	if _, err := NormalizeRequest(Request{ID: "download-1", Host: "files.example", Size: 5000}); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("missing owner: expected ErrInvalidRequest, got %v", err)
	}
	if _, err := NormalizeRequest(Request{ID: "download-1", OwnerID: "team-a", Size: 5000}); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("missing host: expected ErrInvalidRequest, got %v", err)
	}
	if _, err := NormalizeRequest(Request{ID: "download-1", OwnerID: "team-a", Host: "files.example", Size: 0}); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("zero size: expected ErrInvalidRequest, got %v", err)
	}
	if _, err := NormalizeRequest(Request{ID: "download-1", OwnerID: "team-a", Host: "files.example", Size: -5}); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("negative size: expected ErrInvalidRequest, got %v", err)
	}
}
