package formats

import (
	"encoding/binary"
	"errors"
)

var (
	ErrQFSInvalidHeader       = errors.New("invalid qfs header")
	ErrQFSInvalidMagic        = errors.New("invalid qfs magic")
	ErrQFSDecompressionFailed = errors.New("qfs decompression failed")
	ErrQFSOutputOverflow      = errors.New("qfs output overflow")
	ErrQFSUnexpectedEnd       = errors.New("unexpected end of qfs data")
)

func QFSIsCompressed(data []byte) bool {
	return len(data) >= 9 && data[4] == 0x10 && data[5] == 0xFB
}

func QFSDecompressedSize(data []byte) (uint32, error) {
	if !QFSIsCompressed(data) {
		return 0, ErrQFSInvalidMagic
	}
	return uint32(data[6])<<16 | uint32(data[7])<<8 | uint32(data[8]), nil
}

func QFSCompressedSize(data []byte) (uint32, error) {
	if len(data) < 4 {
		return 0, ErrQFSInvalidHeader
	}
	return binary.LittleEndian.Uint32(data[0:4]), nil
}

func QFSDecompress(compressed []byte) ([]byte, error) {
	if !QFSIsCompressed(compressed) {
		return nil, ErrQFSInvalidMagic
	}
	decompressedSize, err := QFSDecompressedSize(compressed)
	if err != nil {
		return nil, err
	}

	output := make([]byte, decompressedSize)
	outPos := 0
	inPos := 9
	for inPos < len(compressed) && outPos < len(output) {
		ctrl := compressed[inPos]
		inPos++

		if ctrl >= 0xFC {
			plainCount := int(ctrl & 0x03)
			if outPos+plainCount > len(output) {
				return nil, ErrQFSOutputOverflow
			}
			if inPos+plainCount > len(compressed) {
				return nil, ErrQFSUnexpectedEnd
			}
			copy(output[outPos:outPos+plainCount], compressed[inPos:inPos+plainCount])
			outPos += plainCount
			break
		}

		if ctrl <= 0x7F {
			if inPos >= len(compressed) {
				return nil, ErrQFSUnexpectedEnd
			}
			ctrl2 := compressed[inPos]
			inPos++

			plainCount := int(ctrl & 0x03)
			if inPos+plainCount > len(compressed) {
				return nil, ErrQFSUnexpectedEnd
			}
			if outPos+plainCount > len(output) {
				return nil, ErrQFSOutputOverflow
			}
			copy(output[outPos:outPos+plainCount], compressed[inPos:inPos+plainCount])
			outPos += plainCount
			inPos += plainCount

			offset := int(ctrl&0x60)<<3 + int(ctrl2) + 1
			copyCount := int((ctrl&0x1C)>>2) + 3
			if err := qfsOffsetCopy(output, outPos, offset, copyCount); err != nil {
				return nil, err
			}
			outPos += copyCount
		} else if ctrl <= 0xBF {
			if inPos+2 > len(compressed) {
				return nil, ErrQFSUnexpectedEnd
			}
			ctrl2 := compressed[inPos]
			ctrl3 := compressed[inPos+1]
			inPos += 2

			plainCount := int((ctrl2 >> 6) & 0x03)
			if inPos+plainCount > len(compressed) {
				return nil, ErrQFSUnexpectedEnd
			}
			if outPos+plainCount > len(output) {
				return nil, ErrQFSOutputOverflow
			}
			copy(output[outPos:outPos+plainCount], compressed[inPos:inPos+plainCount])
			outPos += plainCount
			inPos += plainCount

			offset := int(ctrl2&0x3F)<<8 + int(ctrl3) + 1
			copyCount := int(ctrl&0x3F) + 4
			if err := qfsOffsetCopy(output, outPos, offset, copyCount); err != nil {
				return nil, err
			}
			outPos += copyCount
		} else if ctrl <= 0xDF {
			plainCount := int(ctrl & 0x03)
			if inPos+3 > len(compressed) {
				return nil, ErrQFSUnexpectedEnd
			}
			ctrl2 := compressed[inPos]
			ctrl3 := compressed[inPos+1]
			ctrl4 := compressed[inPos+2]
			inPos += 3

			if inPos+plainCount > len(compressed) {
				return nil, ErrQFSUnexpectedEnd
			}
			if outPos+plainCount > len(output) {
				return nil, ErrQFSOutputOverflow
			}
			copy(output[outPos:outPos+plainCount], compressed[inPos:inPos+plainCount])
			outPos += plainCount
			inPos += plainCount

			offset := int(ctrl&0x10)<<12 + int(ctrl2)<<8 + int(ctrl3) + 1
			copyCount := int(ctrl&0x0C)<<6 + int(ctrl4) + 5
			if err := qfsOffsetCopy(output, outPos, offset, copyCount); err != nil {
				return nil, err
			}
			outPos += copyCount
		} else {
			plainCount := int(ctrl&0x1F)<<2 + 4
			if inPos+plainCount > len(compressed) {
				return nil, ErrQFSUnexpectedEnd
			}
			if outPos+plainCount > len(output) {
				return nil, ErrQFSOutputOverflow
			}
			copy(output[outPos:outPos+plainCount], compressed[inPos:inPos+plainCount])
			outPos += plainCount
			inPos += plainCount
		}
	}

	return output, nil
}

func qfsOffsetCopy(buffer []byte, destPos, offset, length int) error {
	if destPos < offset {
		return ErrQFSDecompressionFailed
	}
	if destPos+length > len(buffer) {
		return ErrQFSOutputOverflow
	}
	srcPos := destPos - offset
	for i := 0; i < length; i++ {
		buffer[destPos+i] = buffer[srcPos+i]
	}
	return nil
}
