package create10comp

import (
	"testing"

	"github.com/akmonengine/volt"
	"github.com/mlange-42/go-ecs-benchmarks/bench/comps"
)

type voltConfig = volt.ComponentConfig[volt.ComponentInterface]

func runVolt(b *testing.B, n int) {
	world := volt.CreateWorld(1024)

	volt.RegisterComponent[comps.C1](world, &voltConfig{BuilderFn: func(component any, configuration any) {}})
	volt.RegisterComponent[comps.C2](world, &voltConfig{BuilderFn: func(component any, configuration any) {}})
	volt.RegisterComponent[comps.C3](world, &voltConfig{BuilderFn: func(component any, configuration any) {}})
	volt.RegisterComponent[comps.C4](world, &voltConfig{BuilderFn: func(component any, configuration any) {}})
	volt.RegisterComponent[comps.C5](world, &voltConfig{BuilderFn: func(component any, configuration any) {}})
	volt.RegisterComponent[comps.C6](world, &voltConfig{BuilderFn: func(component any, configuration any) {}})
	volt.RegisterComponent[comps.C7](world, &voltConfig{BuilderFn: func(component any, configuration any) {}})
	volt.RegisterComponent[comps.C8](world, &voltConfig{BuilderFn: func(component any, configuration any) {}})
	volt.RegisterComponent[comps.C9](world, &voltConfig{BuilderFn: func(component any, configuration any) {}})
	volt.RegisterComponent[comps.C10](world, &voltConfig{BuilderFn: func(component any, configuration any) {}})

	entities := make([]volt.EntityId, 0, n)
	for range n {
		e, err := volt.CreateEntityWithComponents8(world,
			comps.C1{X: 1, Y: 2}, comps.C2{X: 1, Y: 2}, comps.C3{X: 1, Y: 2}, comps.C4{X: 1, Y: 2},
			comps.C5{X: 1, Y: 2}, comps.C6{X: 1, Y: 2}, comps.C7{X: 1, Y: 2}, comps.C8{X: 1, Y: 2},
		)
		if err != nil {
			panic("Volt crashed")
		}
		volt.AddComponents2(world, e, comps.C9{X: 1, Y: 2}, comps.C10{X: 1, Y: 2})
		entities = append(entities, e)
	}
	for _, e := range entities {
		world.RemoveEntity(e)
	}
	entities = entities[:0]

	for b.Loop() {
		for range n {
			e, err := volt.CreateEntityWithComponents8(world,
				comps.C1{X: 1, Y: 2}, comps.C2{X: 1, Y: 2}, comps.C3{X: 1, Y: 2}, comps.C4{X: 1, Y: 2},
				comps.C5{X: 1, Y: 2}, comps.C6{X: 1, Y: 2}, comps.C7{X: 1, Y: 2}, comps.C8{X: 1, Y: 2},
			)
			if err != nil {
				panic("Volt crashed")
			}
			volt.AddComponents2(world, e, comps.C9{X: 1, Y: 2}, comps.C10{X: 1, Y: 2})
			entities = append(entities, e)
		}
		b.StopTimer()
		for _, e := range entities {
			world.RemoveEntity(e)
		}
		entities = entities[:0]
		b.StartTimer()
	}
}
