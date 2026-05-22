package formats

import (
	"errors"
	"testing"
)

func TestQFSIsCompressed(t *testing.T) {
	valid := []byte{0x10, 0x00, 0x00, 0x00, 0x10, 0xFB, 0x00, 0x00, 0x0A}
	if !QFSIsCompressed(valid) {
		t.Fatalf("QFSIsCompressed(valid) = false, want true")
	}

	invalid := []byte{0x44, 0x42, 0x50, 0x46, 0x00, 0x00, 0x00, 0x00, 0x00}
	if QFSIsCompressed(invalid) {
		t.Fatalf("QFSIsCompressed(invalid) = true, want false")
	}

	short := []byte{0x10, 0xFB}
	if QFSIsCompressed(short) {
		t.Fatalf("QFSIsCompressed(short) = true, want false")
	}
}

func TestQFSSizes(t *testing.T) {
	data := []byte{0x11, 0x22, 0x33, 0x44, 0x10, 0xFB, 0x00, 0x0A, 0x0B}

	compressedSize, err := QFSCompressedSize(data)
	if err != nil {
		t.Fatalf("QFSCompressedSize returned error: %v", err)
	}
	if compressedSize != 0x44332211 {
		t.Fatalf("compressed size = 0x%08X, want 0x44332211", compressedSize)
	}

	decompressedSize, err := QFSDecompressedSize(data)
	if err != nil {
		t.Fatalf("QFSDecompressedSize returned error: %v", err)
	}
	if decompressedSize != 0x000A0B {
		t.Fatalf("decompressed size = 0x%08X, want 0x00000A0B", decompressedSize)
	}
}

func TestQFSDecompressEmptyEndMarker(t *testing.T) {
	compressed := []byte{
		0x0A, 0x00, 0x00, 0x00,
		0x10, 0xFB,
		0x00, 0x00, 0x00,
		0xFC,
	}

	out, err := QFSDecompress(compressed)
	if err != nil {
		t.Fatalf("QFSDecompress returned error: %v", err)
	}
	if len(out) != 0 {
		t.Fatalf("len(out) = %d, want 0", len(out))
	}
}

func TestQFSDecompressPureLiteralBlock(t *testing.T) {
	compressed := []byte{
		0x0E, 0x00, 0x00, 0x00,
		0x10, 0xFB,
		0x00, 0x00, 0x04,
		0xE0,
		'T', 'E', 'S', 'T',
	}

	out, err := QFSDecompress(compressed)
	if err != nil {
		t.Fatalf("QFSDecompress returned error: %v", err)
	}
	if string(out) != "TEST" {
		t.Fatalf("out = %q, want TEST", string(out))
	}
}

func TestQFSDecompressShortCopyOverlaps(t *testing.T) {
	compressed := []byte{
		0x0D, 0x00, 0x00, 0x00,
		0x10, 0xFB,
		0x00, 0x00, 0x06,
		0x09, 0x00, 'A',
	}

	out, err := QFSDecompress(compressed)
	if err != nil {
		t.Fatalf("QFSDecompress returned error: %v", err)
	}
	if string(out) != "AAAAAA" {
		t.Fatalf("out = %q, want AAAAAA", string(out))
	}
}

func TestQFSDecompressRejectsInvalidMagic(t *testing.T) {
	_, err := QFSDecompress([]byte{0, 1, 2, 3})
	if !errors.Is(err, ErrQFSInvalidMagic) {
		t.Fatalf("QFSDecompress error = %v, want %v", err, ErrQFSInvalidMagic)
	}
}

func TestQFSDecompressRejectsUnexpectedEnd(t *testing.T) {
	compressed := []byte{
		0x0A, 0x00, 0x00, 0x00,
		0x10, 0xFB,
		0x00, 0x00, 0x04,
		0xE0,
		'A',
	}

	_, err := QFSDecompress(compressed)
	if !errors.Is(err, ErrQFSUnexpectedEnd) {
		t.Fatalf("QFSDecompress error = %v, want %v", err, ErrQFSUnexpectedEnd)
	}
}

func TestQFSDecompressRejectsInvalidOffset(t *testing.T) {
	compressed := []byte{
		0x0B, 0x00, 0x00, 0x00,
		0x10, 0xFB,
		0x00, 0x00, 0x03,
		0x00, 0x00,
	}

	_, err := QFSDecompress(compressed)
	if !errors.Is(err, ErrQFSDecompressionFailed) {
		t.Fatalf("QFSDecompress error = %v, want %v", err, ErrQFSDecompressionFailed)
	}
}
