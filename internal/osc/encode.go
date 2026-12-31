package osc

import (
	"encoding/binary"
	"math"
)

func AppendString(buf []byte, s string) []byte {
	buf = append(buf, s...)
	for range 4 - len(s)%4 {
		buf = append(buf, 0x00)
	}
	return buf
}

func AppendUint32(buf []byte, i uint32) []byte {
	buf = binary.BigEndian.AppendUint32(buf, i)
	return buf
}

func AppendFloat32(buf []byte, f float32) []byte {
	buf = binary.BigEndian.AppendUint32(buf, uint32(math.Float32bits(f)))
	return buf
}

func AppendBlob(buf []byte, blob []byte) []byte {
	size := uint32(len(blob))
	buf = binary.BigEndian.AppendUint32(buf, size)
	buf = append(buf, blob...)
	for range 4 - size%4 {
		buf = append(buf, 0x00)
	}
	return buf
}

func Encode(addr string, args ...any) []byte {
	buf := make([]byte, 64)
	buf = AppendString(buf, addr)

	tags := []byte{','}
	for _, a := range args {
		switch a.(type) {
		case int32:
			tags = append(tags, 'i')
		case float32:
			tags = append(tags, 'f')
		case string:
			tags = append(tags, 's')
		case []byte:
			tags = append(tags, 'b')
		default:
			panic("Unrecognized/Incompatible OSC type!")
		}
	}

	for _, a := range args {
		switch a.(type) {
		case int32:
		case float32:
			tags = append(tags, 'f')
		case string:
			tags = append(tags, 's')
		case []byte:
			tags = append(tags, 'b')
		default:
			panic("Unrecognized/Incompatible OSC type!")
		}
		buf = AppendString(buf, string(tags))
	}
	return buf
}
