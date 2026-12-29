package frame

import (
	"github.com/klauspost/compress/zstd"
)

const (
	compressionThreshold = 1024 // only compress payloads > 1KB

	// minWindow is the zstd window always accepted: an encoder may declare a
	// larger one than its payload needs (512 KB at level 1).
	minWindow = 1 << 20
)

var encoder, _ = zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedFastest))

// Compress compresses payload with zstd if it exceeds the threshold.
// Returns (compressed data, true) if compression helped, or (original, false).
func Compress(payload []byte) ([]byte, bool) {
	if len(payload) <= compressionThreshold {
		return payload, false
	}

	compressed := encoder.EncodeAll(payload, make([]byte, 0, len(payload)))

	// Only use compressed if it's actually smaller
	if len(compressed) >= len(payload) {
		return payload, false
	}

	return compressed, true
}

// Decompress decompresses a zstd-compressed payload. One that is larger than
// limit bytes once decompressed is refused with zstd.ErrDecoderSizeExceeded.
func Decompress(data []byte, limit int) ([]byte, error) {
	decoder, err := zstd.NewReader(nil,
		zstd.WithDecoderConcurrency(1),
		zstd.WithDecoderMaxMemory(uint64(max(limit, minWindow))),
	)
	if err != nil {
		return nil, err
	}
	defer decoder.Close()

	out, err := decoder.DecodeAll(data, nil)
	if err != nil {
		return nil, err
	}
	if len(out) > limit {
		return nil, zstd.ErrDecoderSizeExceeded
	}
	return out, nil
}
