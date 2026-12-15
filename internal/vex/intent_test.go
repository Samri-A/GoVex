package vex

import (
	"fmt"
	"strings"
	"testing"
)

func TestFlowIntentEligibility(t *testing.T) {
	c := compiler{flowActions: map[string]map[string]intentAction{"f": nil}}
	for _, tc := range []struct{ body, kind string }{
		{"f.Ctrl.Set(v)", "string"},
		{"f.Ctrl.Mutate(func(n *int) { (*n)++ })", "int"},
		{"f.Ctrl.Mutate(func(s *State) { s.Ready = !s.Ready })", "bool"},
		{"f.Ctrl.Mutate(func(s *State) { s.Qty[id] += 3 })", "int"},
		{"f.Ctrl.Mutate(func(s *State) { s.Qty[id] += sideEffect() })", ""},
		{"f.Ctrl.Mutate(func(s *State) { s.Qty[getKey()]++ })", ""},
		{"f.Ctrl.Mutate(func(n *int) { log.Println(n); (*n)++ })", ""},
		{"f.Ctrl.Mutate(func(s *State) { s.Ready = !s.Other })", ""},
		{"f.Actions.Unknown(v)", ""},
		{"other.Ctrl.Set(8)", ""},
	} {
		intent, ok := c.compileIntent(tc.body, "v")
		if ok != (tc.kind != "") || intent.kind != tc.kind {
			t.Errorf("%s: got %q, %v", tc.body, intent.kind, ok)
		}
	}
}

const quantitiesFixture = `mod app
import "govex/flow"

type Actions struct {
	Adjust func(id string, delta int)
}

var stock = flow.%s("stock", map[string]int{"tea": 2, "coffee": 1}, func(ctrl flow.Controller[map[string]int]) Actions {
	return Actions{
		Adjust: func(id string, delta int) {
			ctrl.Mutate(func(s *map[string]int) { (*s)[id] += delta })
		},
	}
})

export component App() {
	flow items = stock
	return (
		<main>
			@go(for _, id := range []string{"tea", "coffee"} {
				<div data-gox-key={id}>
					<button type="button" onClick={() => items.Actions.Adjust(id, 2)}>Add</button>
					<span>{items.Data[id]}</span>
					<strong>{items.Data[id] * 3}</strong>
				</div>
			})
		</main>
	)
}
`

func TestCompileKeyedFlowAction(t *testing.T) {
	for _, factory := range []string{"DefineWithActions", "DefineSharedWithActions"} {
		code, err := CompileSource(fmt.Sprintf(quantitiesFixture, factory), DefaultOptions())
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{
			"RegisterFlowIntent(",
			"BigInt(v) + (2n)",
			"BigInt(v) * (3n)",
			`"data-gox-echo-click", items, "", id`,
			`"data-gox-echo-value", items, "", id`,
			`"data-gox-echo-view", items, "", id`,
			"ctx.RegisterHandler",
			"items.Actions.Adjust(id, 2)",
		} {
			if !strings.Contains(string(code), want) {
				t.Fatalf("%s missing %s:\n%s", factory, want, code)
			}
		}
	}
}
