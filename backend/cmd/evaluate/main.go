package main

import (
	"encoding/json"
	"io"
	"os"
	"sentinel/internal/core"
	"sentinel/internal/engine"
)

func label(x float64) string {
	if x >= .65 {
		return "MATCH"
	}
	if x <= .20 {
		return "NO_MATCH"
	}
	return engine.I
}
func main() {
	d := json.NewDecoder(os.Stdin)
	for {
		var r struct {
			ID, Code, Role, Text, Lang string
			Original, Multi            float64
		}
		if err := d.Decode(&r); err == io.EOF {
			return
		} else if err != nil {
			panic(err)
		}
		var p engine.Policy
		for _, v := range engine.Catalog() {
			if v.Code == r.Code {
				p = v
			}
		}
		if p.Code == "" {
			panic(r.Code)
		}
		s := core.Speech{Role: r.Role, Text: r.Text, Lang: r.Lang}
		f := engine.Detect(p, s)
		g := engine.Apply32(f, s)
		a, b := label(r.Original), label(r.Multi)
		y := []string{f.Result, a, engine.Local32(f, a), b, engine.Local32(f, b), engine.Local32(g, b)}
		if r.Role != "agent" {
			for i := range y {
				y[i] = "NO_MATCH"
			}
		}
		if err := json.NewEncoder(os.Stdout).Encode(map[string]any{"id": r.ID, "rule": f, "guard": g, "y": y}); err != nil {
			panic(err)
		}
	}
}
