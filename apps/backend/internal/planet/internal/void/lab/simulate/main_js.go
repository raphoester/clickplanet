//go:build js && wasm

// This adapter is for the offline experiment only. No user action from
// here is accepted as evidence of ownership by the production server.
package main

import (
	"encoding/json"
	"syscall/js"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab"
)

func main() {
	var match *lab.Match
	var area lab.Area
	call := js.FuncOf(func(_ js.Value, args []js.Value) any {
		switch args[0].String() {
		case "load":
			if err := json.Unmarshal([]byte(args[1].String()), &area); err != nil {
				return err.Error()
			}
			if err := area.Prepare(); err != nil {
				return err.Error()
			}
			return true
		case "start":
			opts := lab.Options{
				Scenario: lab.Scenario(args[1].String()), Others: args[2].Int(), Effort: args[3].Int(), Opening: args[7].Int(),
				Tactics: lab.Tactics(args[4].String()), Pattern: lab.Pattern(args[5].String()), Seed: uint64(args[6].Int()),
			}
			rules := organism.DefaultRules()
			if opts.Scenario.Regulated() {
				rules = organism.OutbreakRules()
			}
			next, err := lab.New(&area, opts, rules)
			if err != nil {
				return err.Error()
			}
			match = next
		case "configure":
			if !match.Configure(args[1].Int(), args[2].Int(), lab.Tactics(args[3].String())) {
				return lab.ErrOptions.Error()
			}
		case "strike":
			if !match.Strike(uint32(args[1].Int())) {
				return false
			}
		case "tune":
			if err := match.Void.Tune(organism.Settings{
				Strength: args[1].Int(), Automatic: args[2].Int() != 0, Contain: args[3].Int() != 0, Paused: args[4].Int() != 0,
			}); err != nil {
				return err.Error()
			}
		case "stop":
			match.Void.End()
		case "step":
			match.Advance()
		default:
			return false
		}
		frame, err := json.Marshal(match.Frame())
		if err != nil {
			return err.Error()
		}
		match.Hits = nil
		return string(frame)
	})
	js.Global().Set("voidCommand", call)
	select {}
}
