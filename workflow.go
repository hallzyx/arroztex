package main

import (
	"context"
	"errors"
	"net/http"
)

var errCanceled = errors.New("Solicitud cancelada. Se descartó la respuesta.")
var errBusy = errors.New("Ya hay una consulta en curso para esta revisión.")

type PlanView struct {
	Version, Generation, Used, Limit int
	Status                           []string
	Steps                            []PlanStep
	Coverage                         string
}
type flight struct {
	ticket, stage int
	cancel        context.CancelFunc
}
type flow struct {
	*reviewPlan
	active *flight
}

func (p *flow) stop() {
	p.pending = nil
	if call := p.active; call != nil {
		p.active = nil
		p.status[call.stage] = "canceled"
		call.cancel()
	}
}

// App.mu protects plans, report identities and their saved project links.
// No provider or database operations are performed while holding the lock.
func (a *App) dropLocked(k int) {
	if k <= 0 {
		return
	}
	delete(a.reports, k)
	if a.agent != nil && a.agent.review == k {
		a.stopAgentLocked()
	}
	delete(a.links, k)
	for review, p := range a.flows {
		if review == k || p.base == k {
			p.stop()
			delete(a.flows, review)
		}
	}
}
func (a *App) stopAll() {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, p := range a.flows {
		p.stop()
	}
}
func (a *App) linkSaved(workspace, id int, keys ...int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.links == nil {
		a.links = make(map[int]map[int]int)
	}
	for _, k := range keys {
		if _, ok := a.reports[k]; !ok {
			continue
		}
		if a.links[k] == nil {
			a.links[k] = make(map[int]int)
		}
		a.links[k][id] = workspace
	}
}
func (a *App) unlinkSaved(workspace, id int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for k, rows := range a.links {
		for row, owner := range rows {
			if owner != workspace || id != 0 && row != id {
				continue
			}
			delete(rows, row)
			for _, p := range a.flows {
				if p.review == k || p.base == k {
					p.stop()
				}
			}
		}
	}
}
func (a *App) factsLocked(in PlanInput) (planFacts, error) {
	r, ok := a.reports[in.Review]
	if !ok || in.Stage < 0 || in.Stage >= stageCount || (in.Language != "es" && in.Language != "en") {
		return planFacts{}, errStalePlan
	}
	var d Changes
	if in.Base != 0 {
		old, ok := a.reports[in.Base]
		if !ok || !canCompare(old, r, in.Base, in.Review) {
			return planFacts{}, errStalePlan
		}
		d = compare(old, r)
	}
	return aggregate(r, d), nil
}

// A fresh plan requires an explicit restart or a different review pair.
func (a *App) ReadPlan(in PlanInput, restart bool) (PlanView, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	facts, e := a.factsLocked(in)
	if e != nil {
		return PlanView{}, e
	}
	if a.flows == nil {
		a.flows = make(map[int]*flow)
	}
	p := a.flows[in.Review]
	if p != nil {
		p.pending = nil
	}
	if p == nil || p.base != in.Base || restart {
		if p != nil && p.active != nil {
			return PlanView{}, errBusy
		}
		a.sequence++
		p = &flow{reviewPlan: newReviewPlan(a.sequence, in.Review, in.Base)}
		a.flows[in.Review] = p
	}
	return PlanView{planVersion, p.generation, p.used, stageCount, append([]string{}, p.status[:]...), facts.checklist(in.Language), facts.coverage(in.Language)}, nil
}
func (a *App) PreviewStage(in PlanInput, generation int, provider Provider) (PlanPreview, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := a.flows[in.Review]
	if p == nil || p.generation != generation {
		return PlanPreview{}, errStalePlan
	}
	p.pending = nil
	if p.active != nil {
		return PlanPreview{}, errBusy
	}
	target, e := endpoint(provider)
	if e != nil {
		return PlanPreview{}, e
	}
	facts, e := a.factsLocked(in)
	if e != nil {
		return PlanPreview{}, e
	}
	a.sequence++
	return p.preview(a.sequence, in, provider, target, facts.prompt(in.Stage, in.Language))
}
func (a *App) CancelStage(review, ticket int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := a.flows[review]
	if p == nil {
		return false
	}
	if p.pending != nil && p.pending.preview.Ticket == ticket {
		p.pending = nil
		return true
	}
	if p.active != nil && p.active.ticket == ticket {
		p.stop()
		return true
	}
	return false
}
func (a *App) SendStage(v PlanPreview, provider Provider) (string, error) {
	return a.sendStage(v, provider, nil)
}
func (a *App) sendStage(v PlanPreview, provider Provider, transport http.RoundTripper) (string, error) {
	a.mu.Lock()
	in := v.Input
	p := a.flows[in.Review]
	if p == nil || p.generation != v.Generation || p.active != nil {
		a.mu.Unlock()
		return "", errStalePlan
	}
	facts, e := a.factsLocked(in)
	target, err := endpoint(provider)
	if e != nil || err != nil || p.consume(v, provider, target, facts.prompt(in.Stage, in.Language)) != nil {
		p.pending = nil
		a.mu.Unlock()
		return "", errStalePlan
	}
	ctx, cancel := context.WithCancel(a.ctx)
	defer cancel()
	call := &flight{v.Ticket, in.Stage, cancel}
	p.active = call
	a.mu.Unlock()

	done := a.track("stage")
	answer, e := consult(ctx, provider, v.Text, transport)
	// Deferred first so it runs after the lock below is released.
	canceled := false
	defer func() {
		done(outcome{review: in.Review, err: e, canceled: canceled})
	}()
	a.mu.Lock()
	defer a.mu.Unlock()
	if p.active != call {
		canceled = true
		return "", errCanceled
	}
	p.active = nil
	if ctx.Err() != nil {
		canceled = true
		p.status[in.Stage] = "canceled"
		return "", errCanceled
	}
	if e != nil {
		p.status[in.Stage] = "failed"
		return "", e
	}
	p.status[in.Stage] = "received"
	return answer, nil
}
