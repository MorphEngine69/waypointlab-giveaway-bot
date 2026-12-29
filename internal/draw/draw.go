package draw

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MaxEntries     = 10000
	MaxPlaces      = 20
	MaxPrizeLength = 110
	NoAccount      = "account"
	NoChannel      = "subscription"
)

type Rules struct {
	Bot       string `json:"bot"`
	Channel   string `json:"channel"`
	ChannelID int64  `json:"channel_id"`

	Close  int64    `json:"close"`
	Prizes []string `json:"prizes"`
}

func ValidName(name string) bool {
	ok, err := regexp.MatchString("^[A-Za-z][A-Za-z0-9_]{3,31}$", name)
	return err == nil && ok
}

func ValidLine(p string) bool {
	return strings.TrimSpace(p) == p && p != "" && utf8.ValidString(p) && utf8.RuneCountInString(p) <= MaxPrizeLength && strings.IndexFunc(p, func(r rune) bool { return !unicode.IsPrint(r) }) == -1
}

func ValidPrizes(prizes []string) bool {
	if len(prizes) == 0 || len(prizes) > MaxPlaces {
		return false
	}
	for _, p := range prizes {
		if !ValidLine(p) {
			return false
		}
	}
	return true
}

func (r Rules) ChannelLabel() string {
	return "@" + r.Channel
}

func (r Rules) Valid() bool {
	return ValidName(r.Bot) && ValidName(r.Channel) && r.ChannelID < 0 && r.Close > genesis && r.Close < 4102444800 && ValidPrizes(r.Prizes)
}

type Ticket struct {
	ID     string `json:"id"`
	Reason string `json:"reason,omitempty"`
}

type Manifest struct {
	Rules   Rules    `json:"rules"`
	Tickets []Ticket `json:"tickets"`
}

func digest(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

func (r Rules) Hash() string    { return digest(r) }
func (m Manifest) Hash() string { return digest(m) }

func (m Manifest) Validate() error {
	if !m.Rules.Valid() || len(m.Tickets) > MaxEntries {
		return errors.New("invalid rules or ticket count")
	}
	last := ""
	for _, t := range m.Tickets {
		raw, err := hex.DecodeString(t.ID)
		if err != nil || len(raw) != 16 || hex.EncodeToString(raw) != t.ID || t.ID <= last {
			return errors.New("invalid or duplicate ticket")
		}
		if t.Reason != "" && t.Reason != NoAccount && t.Reason != NoChannel {
			return errors.New("invalid exclusion")
		}
		last = t.ID
	}
	return nil
}

func (m Manifest) Rank(b Beacon) ([]string, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}
	seed, err := b.seed(m.Rules.Round())
	if err != nil {
		return nil, err
	}
	scores := make(map[string][32]byte, len(m.Tickets))
	order := make([]string, 0, len(m.Tickets))
	prefix := fmt.Sprintf("waypointlab/v1:%s:%x:", m.Hash(), seed)
	for _, t := range m.Tickets {
		if t.Reason != "" {
			continue
		}
		scores[t.ID] = sha256.Sum256([]byte(prefix + t.ID))
		order = append(order, t.ID)
	}
	slices.SortFunc(order, func(a, b string) int {
		x, y := scores[a], scores[b]
		if n := bytes.Compare(x[:], y[:]); n != 0 {
			return n
		}
		return strings.Compare(a, b)
	})
	return order, nil
}
