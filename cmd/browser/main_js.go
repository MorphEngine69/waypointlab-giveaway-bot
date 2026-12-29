package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/MorphEngine69/waypointlab-giveaway-bot/internal/draw"
)

func main() {
	verify := js.FuncOf(func(this js.Value, args []js.Value) any {
		var p draw.Proof
		return len(args) == 2 && json.Unmarshal([]byte(args[0].String()), &p) == nil && p.Verify(args[1].String()) == nil
	})
	js.Global().Set("verifyDraw", verify)
	select {}
}
