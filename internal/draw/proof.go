package draw

import (
	"errors"
	"slices"
)

type Proof struct {
	Manifest   Manifest `json:"manifest"`
	OpenPost   int      `json:"open_post"`
	FreezePost int      `json:"freeze_post"`
	FrozenAt   int64    `json:"frozen_at"`
	Commitment string   `json:"commitment"`
	Beacon     Beacon   `json:"beacon"`
	Order      []string `json:"order"`
}

func (p Proof) Verify(pin string) error {
	m := p.Manifest
	if p.OpenPost <= 0 || p.FreezePost <= p.OpenPost || p.FrozenAt < m.Rules.Close || p.FrozenAt >= m.Rules.FreezeBy() || p.Commitment != pin || m.Hash() != pin {
		return errors.New("invalid manifest commitment")
	}
	order, err := m.Rank(p.Beacon)
	if err != nil {
		return err
	}
	if !slices.Equal(order, p.Order) {
		return errors.New("incorrect ticket order")
	}
	return nil
}

func (p Proof) Winners() []string {
	return p.Order[:min(len(p.Manifest.Rules.Prizes), len(p.Order))]
}

func (p Proof) Place(ticket string) int {
	return slices.Index(p.Winners(), ticket) + 1
}
