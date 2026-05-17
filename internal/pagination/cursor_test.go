package pagination

import (
	"testing"
	"time"
)

func TestCursorRoundTrip(t *testing.T) {
	input := Cursor{CreatedAt: time.Date(2026, 5, 17, 10, 0, 0, 0, time.UTC), ID: 42}

	encoded, err := EncodeCursor(input)
	if err != nil {
		t.Fatalf("EncodeCursor() error = %v", err)
	}

	got, err := DecodeCursor(encoded)
	if err != nil {
		t.Fatalf("DecodeCursor() error = %v", err)
	}

	if !got.CreatedAt.Equal(input.CreatedAt) || got.ID != input.ID {
		t.Fatalf("cursor = %+v, want %+v", got, input)
	}
}

func TestDecodeCursorRejectsInvalidInput(t *testing.T) {
	if _, err := DecodeCursor("not-base64"); err == nil {
		t.Fatal("DecodeCursor() error = nil, want error")
	}
}
