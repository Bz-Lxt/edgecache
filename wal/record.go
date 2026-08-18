package wal

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
)

// Magic 是 WAL 帧的魔数，用于回放时识别合法记录。
const Magic uint32 = 0x50594152

// Record 是一条预写日志记录。Body 是具体动作的 JSON 载荷。
type Record struct {
	Op    string          `json:"op"`
	Seq   uint64          `json:"seq"`
	Body  json.RawMessage `json:"body"`
	Stamp string          `json:"stamp"`
}

// Encode 把记录编成 魔数+长度+载荷 的定长头帧。
func Encode(rec Record) ([]byte, error) {
	payload, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	buf := make([]byte, 8+len(payload))
	binary.BigEndian.PutUint32(buf[0:4], Magic)
	binary.BigEndian.PutUint32(buf[4:8], uint32(len(payload)))
	copy(buf[8:], payload)
	return buf, nil
}

// Decode 把一帧字节还原成记录，校验魔数与长度。
func Decode(frame []byte) (Record, error) {
	if len(frame) < 8 {
		return Record{}, fmt.Errorf("short frame")
	}
	if binary.BigEndian.Uint32(frame[0:4]) != Magic {
		return Record{}, fmt.Errorf("bad magic")
	}
	n := binary.BigEndian.Uint32(frame[4:8])
	if int(n) != len(frame)-8 {
		return Record{}, fmt.Errorf("length mismatch")
	}
	var rec Record
	if err := json.Unmarshal(frame[8:], &rec); err != nil {
		return Record{}, err
	}
	return rec, nil
}

// FrameSize 返回一帧的总长度，便于流式读取。
func FrameSize(frame []byte) (int, error) {
	if len(frame) < 8 {
		return 0, fmt.Errorf("short header")
	}
	n := int(binary.BigEndian.Uint32(frame[4:8]))
	return 8 + n, nil
}
