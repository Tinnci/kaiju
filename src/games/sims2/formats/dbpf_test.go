package formats

import (
	"encoding/binary"
	"errors"
	"testing"
)

func TestParseDBPFTooSmall(t *testing.T) {
	_, err := ParseDBPF([]byte("NOT_DBPF_DATA_HERE"))
	if !errors.Is(err, ErrDBPFTooSmall) {
		t.Fatalf("ParseDBPF error = %v, want %v", err, ErrDBPFTooSmall)
	}
}

func TestParseDBPFInvalidMagic(t *testing.T) {
	data := make([]byte, 96)
	copy(data[0:4], "XXXX")
	_, err := ParseDBPF(data)
	if !errors.Is(err, ErrDBPFInvalidMagic) {
		t.Fatalf("ParseDBPF error = %v, want %v", err, ErrDBPFInvalidMagic)
	}
}

func TestDBPFTypeName(t *testing.T) {
	if TypeName(TypeBHAV) != "BHAV" {
		t.Fatalf("TypeName(BHAV) = %q", TypeName(TypeBHAV))
	}
	if TypeName(TypeOBJD) != "OBJD" {
		t.Fatalf("TypeName(OBJD) = %q", TypeName(TypeOBJD))
	}
	if TypeName(0xDEADBEEF) != "????" {
		t.Fatalf("TypeName(unknown) = %q", TypeName(0xDEADBEEF))
	}
}

func TestParseDBPFV11IndexMinor1With20ByteEntries(t *testing.T) {
	data := make([]byte, 116)
	copy(data[0:4], "DBPF")
	binary.LittleEndian.PutUint32(data[4:8], 1)
	binary.LittleEndian.PutUint32(data[8:12], 1)
	binary.LittleEndian.PutUint32(data[32:36], 7)
	binary.LittleEndian.PutUint32(data[36:40], 1)
	binary.LittleEndian.PutUint32(data[40:44], 96)
	binary.LittleEndian.PutUint32(data[44:48], 20)
	binary.LittleEndian.PutUint32(data[60:64], 1)

	binary.LittleEndian.PutUint32(data[96:100], TypeSPR2)
	binary.LittleEndian.PutUint32(data[100:104], 0x11111111)
	binary.LittleEndian.PutUint32(data[104:108], 0x22222222)
	binary.LittleEndian.PutUint32(data[108:112], 64)
	binary.LittleEndian.PutUint32(data[112:116], 16)

	pkg, err := ParseDBPF(data)
	if err != nil {
		t.Fatalf("ParseDBPF returned error: %v", err)
	}
	if len(pkg.Entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(pkg.Entries))
	}
	entry := pkg.Entries[0]
	if entry.InstanceHi != 0 {
		t.Fatalf("InstanceHi = 0x%08X, want 0", entry.InstanceHi)
	}
	if entry.FileOffset != 64 {
		t.Fatalf("FileOffset = %d, want 64", entry.FileOffset)
	}
	if entry.UniqueID() != uint64(0x22222222)<<32|uint64(TypeSPR2) {
		t.Fatalf("UniqueID = 0x%016X", entry.UniqueID())
	}
}

func TestParseDBPFV11IndexMinor2With24ByteEntries(t *testing.T) {
	data := make([]byte, 120)
	copy(data[0:4], "DBPF")
	binary.LittleEndian.PutUint32(data[4:8], 1)
	binary.LittleEndian.PutUint32(data[8:12], 1)
	binary.LittleEndian.PutUint32(data[32:36], 7)
	binary.LittleEndian.PutUint32(data[36:40], 1)
	binary.LittleEndian.PutUint32(data[40:44], 96)
	binary.LittleEndian.PutUint32(data[44:48], 24)
	binary.LittleEndian.PutUint32(data[60:64], 2)

	binary.LittleEndian.PutUint32(data[96:100], TypeOBJD)
	binary.LittleEndian.PutUint32(data[100:104], 0x11111111)
	binary.LittleEndian.PutUint32(data[104:108], 0x22222222)
	binary.LittleEndian.PutUint32(data[108:112], 0x33333333)
	binary.LittleEndian.PutUint32(data[112:116], 80)
	binary.LittleEndian.PutUint32(data[116:120], 32)

	pkg, err := ParseDBPF(data)
	if err != nil {
		t.Fatalf("ParseDBPF returned error: %v", err)
	}
	entry := pkg.Entries[0]
	if entry.InstanceHi != 0x33333333 {
		t.Fatalf("InstanceHi = 0x%08X, want 0x33333333", entry.InstanceHi)
	}
	if entry.FileOffset != 80 {
		t.Fatalf("FileOffset = %d, want 80", entry.FileOffset)
	}
	if entry.FullInstanceID() != uint64(0x33333333)<<32|0x22222222 {
		t.Fatalf("FullInstanceID = 0x%016X", entry.FullInstanceID())
	}
}

func TestEntryDataRejectsOutOfRange(t *testing.T) {
	_, err := EntryData([]byte{1, 2, 3}, DBPFEntry{
		TypeID:     TypeUIImg,
		GroupID:    0x499DB772,
		InstanceID: 0xA9510125,
		FileOffset: 2,
		FileSize:   4,
	})
	if !errors.Is(err, ErrDBPFInvalidEntryRange) {
		t.Fatalf("EntryData error = %v, want %v", err, ErrDBPFInvalidEntryRange)
	}
}

func TestCountByType(t *testing.T) {
	counts := CountByType([]DBPFEntry{
		{TypeID: TypeOBJD},
		{TypeID: TypeOBJD},
		{TypeID: TypeUIImg},
	})
	if counts[TypeOBJD] != 2 || counts[TypeUIImg] != 1 {
		t.Fatalf("counts = %#v", counts)
	}
}
