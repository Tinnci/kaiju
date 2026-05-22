package formats

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	TypeBHAV           uint32 = 0x42484156
	TypeBCON           uint32 = 0x42434F4E
	TypeTPRP           uint32 = 0x54505250
	TypeOBJD           uint32 = 0x4F424A44
	TypeOBJf           uint32 = 0x4F424A66
	TypeSLOT           uint32 = 0x534C4F54
	TypeGLOB           uint32 = 0x474C4F42
	TypeTTAB           uint32 = 0x54544142
	TypeTTAs           uint32 = 0x54544173
	TypeSTR            uint32 = 0x53545223
	TypeCTSS           uint32 = 0x43545353
	TypeUILayoutLegacy uint32 = 0xE86B1EEF
	TypeUILayout       uint32 = 0x8C8A8ACB
	TypeUIImg          uint32 = 0x856DDBAC
	TypeUIKeymap       uint32 = 0xA2E3D533
	TypeSPR            uint32 = 0x53505223
	TypeSPR2           uint32 = 0x53505232
	TypeDGRP           uint32 = 0x44475250
	TypePALT           uint32 = 0x50414C54
	TypeFWAV           uint32 = 0x46574156
)

var (
	ErrDBPFTooSmall           = errors.New("dbpf file too small")
	ErrDBPFInvalidMagic       = errors.New("invalid dbpf magic")
	ErrDBPFInvalidIndexOffset = errors.New("invalid dbpf index offset")
	ErrDBPFInvalidIndexSize   = errors.New("invalid dbpf index size")
	ErrDBPFInvalidEntryRange  = errors.New("invalid dbpf entry range")
)

type DBPFEntry struct {
	TypeID     uint32
	GroupID    uint32
	InstanceID uint32
	InstanceHi uint32
	FileOffset uint32
	FileSize   uint32
}

func (e DBPFEntry) UniqueID() uint64 {
	return uint64(e.InstanceID)<<32 | uint64(e.TypeID)
}

func (e DBPFEntry) FullInstanceID() uint64 {
	return uint64(e.InstanceHi)<<32 | uint64(e.InstanceID)
}

type DBPFPackage struct {
	MajorVersion uint32
	MinorVersion uint32
	Entries      []DBPFEntry
}

func ParseDBPF(data []byte) (*DBPFPackage, error) {
	if len(data) < 96 {
		return nil, ErrDBPFTooSmall
	}
	if string(data[0:4]) != "DBPF" {
		return nil, ErrDBPFInvalidMagic
	}

	major := binary.LittleEndian.Uint32(data[4:8])
	minor := binary.LittleEndian.Uint32(data[8:12])
	pos := 24
	if major < 2 {
		pos += 12
	}
	if pos+4 > len(data) {
		return nil, ErrDBPFTooSmall
	}
	entryCount := binary.LittleEndian.Uint32(data[pos : pos+4])
	pos += 4

	var indexOffset uint32
	if major < 2 {
		if pos+4 > len(data) {
			return nil, ErrDBPFTooSmall
		}
		indexOffset = binary.LittleEndian.Uint32(data[pos : pos+4])
		pos += 4
	}
	if pos+4 > len(data) {
		return nil, ErrDBPFTooSmall
	}
	indexSize := binary.LittleEndian.Uint32(data[pos : pos+4])
	pos += 4

	var indexMinor uint32
	if major < 2 {
		pos += 12
		if pos+4 > len(data) {
			return nil, ErrDBPFTooSmall
		}
		indexMinor = binary.LittleEndian.Uint32(data[pos : pos+4])
	} else {
		if pos+8 > len(data) {
			return nil, ErrDBPFTooSmall
		}
		indexMinor = binary.LittleEndian.Uint32(data[pos : pos+4])
		indexOffset = binary.LittleEndian.Uint32(data[pos+4 : pos+8])
	}

	if uint64(indexOffset) > uint64(len(data)) {
		return nil, ErrDBPFInvalidIndexOffset
	}
	if uint64(indexSize) > uint64(len(data))-uint64(indexOffset) {
		return nil, ErrDBPFInvalidIndexSize
	}

	entrySize := uint32(0)
	if entryCount != 0 {
		if indexSize%entryCount != 0 {
			return nil, ErrDBPFInvalidIndexSize
		}
		entrySize = indexSize / entryCount
	}
	if entrySize != 20 && entrySize != 24 {
		if major >= 2 || indexMinor >= 2 {
			entrySize = 24
		} else {
			entrySize = 20
		}
	}
	if entryCount != 0 && uint64(entryCount)*uint64(entrySize) > uint64(indexSize) {
		return nil, ErrDBPFInvalidIndexSize
	}

	entries := make([]DBPFEntry, entryCount)
	cursor := int(indexOffset)
	for i := range entries {
		if cursor+int(entrySize) > len(data) {
			return nil, ErrDBPFInvalidIndexSize
		}
		entry := DBPFEntry{
			TypeID:     binary.LittleEndian.Uint32(data[cursor : cursor+4]),
			GroupID:    binary.LittleEndian.Uint32(data[cursor+4 : cursor+8]),
			InstanceID: binary.LittleEndian.Uint32(data[cursor+8 : cursor+12]),
		}
		cursor += 12
		if entrySize == 24 {
			entry.InstanceHi = binary.LittleEndian.Uint32(data[cursor : cursor+4])
			cursor += 4
		}
		entry.FileOffset = binary.LittleEndian.Uint32(data[cursor : cursor+4])
		entry.FileSize = binary.LittleEndian.Uint32(data[cursor+4 : cursor+8])
		cursor += 8
		entries[i] = entry
	}

	return &DBPFPackage{
		MajorVersion: major,
		MinorVersion: minor,
		Entries:      entries,
	}, nil
}

func EntryData(data []byte, entry DBPFEntry) ([]byte, error) {
	start := uint64(entry.FileOffset)
	end := start + uint64(entry.FileSize)
	if start > uint64(len(data)) || end > uint64(len(data)) {
		return nil, fmt.Errorf("%w: type=0x%08X group=0x%08X instance=0x%08X offset=%d size=%d",
			ErrDBPFInvalidEntryRange, entry.TypeID, entry.GroupID, entry.InstanceID, entry.FileOffset, entry.FileSize)
	}
	return data[start:end], nil
}

func TypeName(typeID uint32) string {
	switch typeID {
	case TypeBHAV:
		return "BHAV"
	case TypeBCON:
		return "BCON"
	case TypeOBJD:
		return "OBJD"
	case TypeOBJf:
		return "OBJf"
	case TypeSLOT:
		return "SLOT"
	case TypeGLOB:
		return "GLOB"
	case TypeTTAB:
		return "TTAB"
	case TypeTTAs:
		return "TTAs"
	case TypeSTR:
		return "STR#"
	case TypeCTSS:
		return "CTSS"
	case TypeSPR:
		return "SPR#"
	case TypeSPR2:
		return "SPR2"
	case TypeDGRP:
		return "DGRP"
	case TypePALT:
		return "PALT"
	case TypeUILayoutLegacy:
		return "UILAYOUT (Legacy)"
	case TypeUILayout:
		return "UILAYOUT"
	case TypeUIImg:
		return "UIIMG"
	case TypeUIKeymap:
		return "UIKEYMAP"
	case TypeFWAV:
		return "FWAV"
	case TypeTPRP:
		return "TPRP"
	default:
		return "????"
	}
}

func CountByType(entries []DBPFEntry) map[uint32]int {
	counts := make(map[uint32]int)
	for _, entry := range entries {
		counts[entry.TypeID]++
	}
	return counts
}
