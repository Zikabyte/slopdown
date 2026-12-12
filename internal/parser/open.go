package parser

import (
	"fmt"
	"io"
	"os"

	"github.com/klauspost/compress/zstd"

	"github.com/zikabyte/slopdown/internal/discover"
)

// Open opens a discovered log file for reading and decompresses .zst files
// on the fly. The file is only ever opened read-only.
func Open(f discover.File) (io.ReadCloser, error) {
	file, err := os.Open(f.Path)
	if err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}
	if !f.Compressed {
		return file, nil
	}
	// One decoder goroutine is enough for a streaming read, and keeps memory
	// small when many files are parsed at once.
	dec, err := zstd.NewReader(file, zstd.WithDecoderConcurrency(1))
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("start zstd decoder: %w", err)
	}
	return &zstdFile{dec: dec, file: file}, nil
}

type zstdFile struct {
	dec  *zstd.Decoder
	file *os.File
}

func (z *zstdFile) Read(p []byte) (int, error) { return z.dec.Read(p) }

func (z *zstdFile) Close() error {
	z.dec.Close()
	return z.file.Close()
}
