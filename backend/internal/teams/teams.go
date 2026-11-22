// Package teams is the single source of our team data: stable slugs, names, codes,
// colours, and each provider's ID for the team. The data lives in teams.json.
package teams

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Benjamin-Benny/epl-extension/backend/internal/contract"
)

//go:embed teams.json
var teamsJSON []byte

type team struct {
	contract.Team
	ProviderIDs map[string]int `json:"providerIds"`
}

// Registry holds every team we know, in file order.
type Registry struct {
	teams []team
}

// Load parses the embedded team data and checks it for duplicates.
func Load() (*Registry, error) {
	return parse(teamsJSON)
}

func parse(data []byte) (*Registry, error) {
	var file struct {
		Teams []team `json:"teams"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parse teams: %w", err)
	}
	if len(file.Teams) == 0 {
		return nil, errors.New("parse teams: no teams")
	}

	slugs := map[string]bool{}
	providerIDs := map[string]map[int]bool{}
	for _, t := range file.Teams {
		if t.Slug == "" || slugs[t.Slug] {
			return nil, fmt.Errorf("parse teams: empty or duplicate slug %q", t.Slug)
		}
		slugs[t.Slug] = true
		for provider, id := range t.ProviderIDs {
			if providerIDs[provider] == nil {
				providerIDs[provider] = map[int]bool{}
			}
			if providerIDs[provider][id] {
				return nil, fmt.Errorf("parse teams: duplicate %s id %d", provider, id)
			}
			providerIDs[provider][id] = true
		}
	}
	return &Registry{teams: file.Teams}, nil
}

// SlugsByProviderID maps one provider's team IDs to our slugs.
func (r *Registry) SlugsByProviderID(provider string) map[int]string {
	m := make(map[int]string, len(r.teams))
	for _, t := range r.teams {
		if id, ok := t.ProviderIDs[provider]; ok {
			m[id] = t.Slug
		}
	}
	return m
}

// Contract returns the teams in contract form, ready to publish as teams.json.
func (r *Registry) Contract() contract.Teams {
	out := contract.Teams{Teams: make([]contract.Team, len(r.teams))}
	for i, t := range r.teams {
		out.Teams[i] = t.Team
	}
	return out
}
