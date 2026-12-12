package parser

import (
	"fmt"
	"io"
	"sync"

	"github.com/zikabyte/slopdown/internal/discover"
)

// FileResult is what happened to one file.
type FileResult struct {
	File    discover.File
	Skipped int   // lines that were not valid JSON
	Err     error // set when the file could not be opened or read to the end
}

// ParseFiles parses files with at most workers goroutines at a time and
// passes every Event to emit.
//
// emit is always called from the calling goroutine, one event at a time, so
// the caller needs no locking. Events of one file arrive in file order, but
// events of different files are interleaved. A file that fails is reported in
// its FileResult and does not stop the others. Results are in the same order
// as files.
func ParseFiles(files []discover.File, workers int, emit func(Event)) []FileResult {
	if workers < 1 {
		workers = 1
	}
	results := make([]FileResult, len(files))
	jobs := make(chan int)
	events := make(chan Event, 256)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				// Each worker writes only its own slot, so no lock is needed.
				results[i] = parseOne(files[i], func(e Event) { events <- e })
			}
		}()
	}
	go func() {
		for i := range files {
			jobs <- i
		}
		close(jobs)
		wg.Wait()
		close(events)
	}()

	for e := range events {
		emit(e)
	}
	return results
}

func parseOne(f discover.File, emit func(Event)) FileResult {
	res := FileResult{File: f}

	var parse func(io.Reader, func(Event)) (int, error)
	switch f.Agent {
	case discover.Claude:
		parse = ParseClaude
	case discover.Codex:
		parse = ParseCodex
	default:
		res.Err = fmt.Errorf("no parser for agent %q", f.Agent)
		return res
	}

	rc, err := Open(f)
	if err != nil {
		res.Err = err
		return res
	}
	defer rc.Close()

	res.Skipped, res.Err = parse(rc, emit)
	return res
}
