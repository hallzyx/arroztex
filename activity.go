package main

import "time"

const maxRuns = 200

// Run records what the engine itself executed. It holds fixed codes and counts
// only: no names, paths, file content, provider keys or model output.
type Run struct {
	ID, Review, Count, Skipped int
	Kind, Status, Started      string
	Millis                     int64
}

// Progress describes the current phase of a source import. Bytes is the amount
// downloaded so far. GitHub does not announce a total, so no percentage exists.
type Progress struct {
	Phase string
	Bytes int64
}

type outcome struct {
	review, count, skipped int
	err                    error
	canceled               bool
}

// track opens a history entry and returns the function that closes it. The
// history lives in memory for the session.
func (a *App) track(kind string) func(outcome) {
	start := time.Now()
	a.mu.Lock()
	a.runID++
	id := a.runID
	a.runs = append(a.runs, Run{ID: id, Kind: kind, Status: "running", Started: start.Format(time.RFC3339)})
	if len(a.runs) > maxRuns {
		a.runs = a.runs[len(a.runs)-maxRuns:]
	}
	a.mu.Unlock()
	return func(o outcome) {
		a.mu.Lock()
		defer a.mu.Unlock()
		for i := range a.runs {
			if a.runs[i].ID != id {
				continue
			}
			r := &a.runs[i]
			r.Review, r.Count, r.Skipped, r.Millis = o.review, o.count, o.skipped, time.Since(start).Milliseconds()
			switch {
			case o.canceled:
				r.Status = "canceled"
			case o.err != nil:
				r.Status = "failed"
			default:
				r.Status = "done"
			}
		}
	}
}

// reviewed closes a source import with the counts of its report.
func reviewed(p Project, err error) outcome {
	return outcome{review: p.Key, count: len(p.Review.Findings), skipped: p.Review.Skipped, err: err}
}

// Activity returns the session history, newest first.
func (a *App) Activity() []Run {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]Run, len(a.runs))
	for i, r := range a.runs {
		out[len(out)-1-i] = r
	}
	return out
}

func (a *App) progress(phase string, bytes int64) {
	if a.notify != nil {
		a.notify(Progress{phase, bytes})
	}
}

// CancelImport stops the running GitHub download, if any.
func (a *App) CancelImport() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopImport == nil {
		return false
	}
	a.stopImport()
	a.stopImport = nil
	return true
}
