package cmd

import (
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/zikabyte/slopdown/internal/discover"
	"github.com/zikabyte/slopdown/internal/parser"
	"github.com/zikabyte/slopdown/internal/stats"
)

// scanResult is everything doctor and debug need to know about one run.
type scanResult struct {
	Home      string
	Year      int
	Sources   []discover.Source
	Results   []parser.FileResult // one per discovered file
	Summary   *stats.Summary      // counts per agent, for doctor and debug
	Recap     *stats.Recap        // the numbers the slides show
	FindTime  time.Duration
	ParseTime time.Duration
}

// scan finds and parses the logs of the selected agents under the user's home.
func scan(opts options) (*scanResult, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find your home folder: %w", err)
	}
	return scanHome(home, opts), nil
}

func scanHome(home string, opts options) *scanResult {
	start := time.Now()
	sources := discover.Find(home, opts.Agents...)
	findTime := time.Since(start)

	res := scanSources(sources, opts.Year)
	res.Home = home
	res.FindTime = findTime
	return res
}

// scanSources parses every file of the given sources.
func scanSources(sources []discover.Source, year int) *scanResult {
	var files []discover.File
	for _, s := range sources {
		files = append(files, s.Files...)
	}

	summary := stats.NewSummary(year, nil)
	recap := stats.NewRecap(year, nil)
	start := time.Now()
	results := parser.ParseFiles(files, workerCount(), func(e parser.Event) {
		summary.Add(e)
		recap.Add(e)
	})
	return &scanResult{
		Year:      year,
		Sources:   sources,
		Results:   results,
		Summary:   summary,
		Recap:     recap,
		ParseTime: time.Since(start),
	}
}

// workerCount keeps parsing parallel but bounded, so a big log folder cannot
// eat all the memory on small machines.
func workerCount() int {
	n := runtime.NumCPU()
	if n > 4 {
		n = 4
	}
	return n
}

// resultsFor returns the per-file results that belong to one agent.
func (r *scanResult) resultsFor(agent string) []parser.FileResult {
	var out []parser.FileResult
	for _, fr := range r.Results {
		if fr.File.Agent == agent {
			out = append(out, fr)
		}
	}
	return out
}

// fileTotals adds up the files of one source.
type fileTotals struct {
	Size       int64
	Subagents  int
	Compressed int
}

func totalsOf(files []discover.File) fileTotals {
	var t fileTotals
	for _, f := range files {
		t.Size += f.Size
		if f.Subagent {
			t.Subagents++
		}
		if f.Compressed {
			t.Compressed++
		}
	}
	return t
}
