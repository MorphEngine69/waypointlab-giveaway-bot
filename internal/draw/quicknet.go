package draw

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/drand/drand/v2/crypto"
)

const (
	genesis        = 1692803367
	period         = 3
	Review         = 2 * time.Hour
	PublicationGap = 10 * time.Minute
	Chain          = "52db9ba70e0cc0f6eaf7803dd07447a1f5477735fd3f661792ba94600c84e971"
	publicKey      = "83cf0f2896adee7eb8b5f01fcad3912212c437e0073e911fb90022d3e760183c8c4b450b6a0a6c3ac6a5776a2d1064510d1fec758c921cc22b0e17e63aaf4bcb5ed66304de9cf809bd274ca73bab4af5a6e9c76a4bc09e76eae8991ef5ece45a"
)

func (r Rules) Round() uint64 {
	return uint64((r.Close+int64(Review/time.Second)-genesis+period-1)/period + 1)
}

func (r Rules) DrawAt() int64 {
	return genesis + int64(r.Round()-1)*period
}

func (r Rules) FreezeBy() int64 {
	return r.DrawAt() - int64(PublicationGap/time.Second)
}

type Beacon struct {
	Round     uint64 `json:"round"`
	Signature string `json:"signature"`
}

type signed struct {
	round uint64
	sig   []byte
}

func (s signed) GetRound() uint64             { return s.round }
func (s signed) GetSignature() []byte         { return s.sig }
func (s signed) GetPreviousSignature() []byte { return nil }

func (b Beacon) seed(round uint64) ([32]byte, error) {
	var zero [32]byte
	sig, err := hex.DecodeString(b.Signature)
	if b.Round != round || err != nil || len(sig) != 48 || hex.EncodeToString(sig) != b.Signature {
		return zero, errors.New("invalid quicknet response")
	}
	scheme := crypto.NewPedersenBLSUnchainedG1()
	key := scheme.KeyGroup.Point()
	raw, err := hex.DecodeString(publicKey)
	if err != nil {
		return zero, err
	}
	if err = key.UnmarshalBinary(raw); err != nil {
		return zero, err
	}
	if err = scheme.VerifyBeacon(signed{round, sig}, key); err != nil {
		return zero, fmt.Errorf("quicknet signature: %w", err)
	}
	return sha256.Sum256(sig), nil
}
