package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/MorphEngine69/waypointlab-giveaway-bot/internal/draw"
)

const maxFile = 32 << 20

func read(path string, v any) (err error) {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	data, err := io.ReadAll(io.LimitReader(f, maxFile+1))
	if err != nil {
		return err
	}
	if len(data) > maxFile {
		return errors.New("file too large")
	}
	return json.Unmarshal(data, v)
}

func verify() error {
	if len(os.Args) != 3 {
		return errors.New("usage: verify manifest.json proof.json")
	}
	var m draw.Manifest
	var p draw.Proof
	if err := read(os.Args[1], &m); err != nil {
		return err
	}
	if err := read(os.Args[2], &p); err != nil {
		return err
	}
	if err := p.Verify(m.Hash()); err != nil {
		return err
	}
	fmt.Printf("Verified %d tickets, round %d, manifest %s\n", len(p.Order), p.Beacon.Round, m.Hash())
	for i, t := range p.Order {
		fmt.Printf("%d %s\n", i+1, t)
	}
	return nil
}

func main() {
	if err := verify(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
