package main

import (
	"regexp"
	"strings"
)

var packKey = regexp.MustCompile(`^[a-z][a-z0-9-]{0,26}$`)
var plainLabel = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N}\p{M} ,()'-]*$`)

// IDs are local dictionary keys. They never select a method or UI control.
func localKey(s string) bool {
	switch s {
	case "app", "builtin", "core", "system", "arroztex", "pack", "provider", "consent", "severity", "approval":
		return false
	}
	return packKey.MatchString(s)
}
func displayText(s string) bool {
	if !plainLabel.MatchString(s) {
		return false
	}
	// Keep command-shaped text out of the UI as well as rejecting directives
	// structurally. No field is ever parsed as code, a URL or a file path.
	switch strings.ToLower(strings.Fields(s)[0]) {
	case "cmd", "powershell", "pwsh", "sh", "bash", "curl", "wget", "node", "python", "python3", "exec", "eval", "javascript", "sudo":
		return false
	}
	return true
}

func validatePack(data []byte) (Pack, error) {
	p, e := decodePack(data)
	if e != nil {
		return Pack{}, e
	}
	if !strings.HasPrefix(p.ID, "pack.") || !localKey(strings.TrimPrefix(p.ID, "pack.")) || !displayText(p.Name) || !displayText(p.Author) {
		return Pack{}, errPack
	}
	for _, dict := range []map[string]PackText{p.Labels, p.Categories} {
		for k, pair := range dict {
			if !localKey(k) || !displayText(pair.ES) || !displayText(pair.EN) {
				return Pack{}, errPack
			}
		}
	}
	known := map[string]bool{}
	for _, r := range catalog {
		known[r.ID] = true
		if _, ok := p.Labels[strings.ToLower(r.ID)]; ok {
			return Pack{}, errPack
		}
		if _, ok := p.Categories[strings.ToLower(r.ID)]; ok {
			return Pack{}, errPack
		}
	}
	labels, categories := map[string]bool{}, map[string]bool{}
	for id, link := range p.Mappings {
		_, hasLabel := p.Labels[link.Label]
		_, hasCategory := p.Categories[link.Category]
		if !known[id] || !hasLabel || !hasCategory {
			return Pack{}, errPack
		}
		labels[link.Label], categories[link.Category] = true, true
	}
	if len(labels) != len(p.Labels) || len(categories) != len(p.Categories) {
		return Pack{}, errPack
	}
	return p, nil
}
