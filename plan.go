package main

import (
	"crypto/sha256"
	"errors"
)

const planVersion = 1
const stageCount = 3

var errStalePlan = errors.New("Vuelve a consultar la vista previa.")
var errStageUsed = errors.New("Esta etapa ya consumió su intento. Inicia otro plan para repetirla.")

// Session keys identify immutable reviews. No source fields cross this boundary.
type PlanInput struct {
	Review, Base, Stage int
	Language            string
}
type planFacts struct {
	Demo, External, Compared, Partial bool
	Files, Skipped, Truncated, Total  int
	New, Persistent, Absent, Unknown  int
	Counts                            map[string]int
}

func aggregate(r Report, d Changes) planFacts {
	facts := planFacts{
		Demo: r.Demo, External: r.External, Compared: d.Rows != nil, Partial: d.Partial || r.Skipped+r.Truncated > 0,
		Files: r.Files, Skipped: r.Skipped, Truncated: r.Truncated, Total: len(r.Findings),
		New: d.New, Persistent: d.Persistent, Absent: d.Absent, Unknown: d.Unknown, Counts: map[string]int{},
	}
	for _, rule := range catalog {
		for _, f := range r.Findings {
			if f.ID == rule.ID {
				facts.Counts[rule.ID]++
			}
		}
	}
	return facts
}

type PlanPreview struct {
	Version, Generation, Ticket    int
	Input                          PlanInput
	Kind, Destination, Model, Text string
}
type approval struct {
	preview    PlanPreview
	credential [32]byte
}
type reviewPlan struct {
	generation, review, base int
	used                     int
	status                   [stageCount]string
	pending                  *approval
}

func newReviewPlan(id, review, base int) *reviewPlan {
	return &reviewPlan{generation: id, review: review, base: base, status: [stageCount]string{"ready", "ready", "ready"}}
}
func (p *reviewPlan) matches(in PlanInput) bool {
	return in.Review == p.review && in.Base == p.base && in.Stage >= 0 && in.Stage < stageCount && (in.Language == "en" || in.Language == "es")
}
func (p *reviewPlan) preview(ticket int, in PlanInput, provider Provider, destination, text string) (PlanPreview, error) {
	p.pending = nil
	if !p.matches(in) || text == "" || destination == "" {
		return PlanPreview{}, errStalePlan
	}
	if p.status[in.Stage] != "ready" || p.used >= stageCount {
		return PlanPreview{}, errStageUsed
	}
	v := PlanPreview{planVersion, p.generation, ticket, in, provider.Kind, destination, provider.Model, text}
	p.pending = &approval{v, sha256.Sum256([]byte(provider.Key))}
	return v, nil
}

// Consume even an invalid approval so the UI must present a fresh preview.
func (p *reviewPlan) consume(v PlanPreview, provider Provider, destination, text string) error {
	a := p.pending
	p.pending = nil
	if a == nil || a.preview != v || !p.matches(v.Input) || v.Generation != p.generation || v.Kind != provider.Kind || v.Model != provider.Model || v.Destination != destination || v.Text != text || a.credential != sha256.Sum256([]byte(provider.Key)) {
		return errStalePlan
	}
	if p.status[v.Input.Stage] != "ready" || p.used >= stageCount {
		return errStageUsed
	}
	p.used++
	p.status[v.Input.Stage] = "running"
	return nil
}
