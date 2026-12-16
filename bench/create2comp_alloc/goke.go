package create2compalloc

import (
	"testing"

	"github.com/kjkrol/goke/v3"
	"github.com/mlange-42/go-ecs-benchmarks/bench/comps"
)

func runGOKe(b *testing.B, n int) {
	for b.Loop() {
		b.StopTimer()
		ecs := goke.New()

		var pos goke.Comp[comps.Position]
		var vel goke.Comp[comps.Velocity]
		var factory *goke.Factory
		ecs.Setup(goke.SystemFn{OnInit: func(si *goke.SysInit) {
			factory = si.NewFactory(&pos, &vel)
		}})
		cursor := &factory.Cursor

		b.StartTimer()
		factory.Create(n)
		for factory.Next() {
			posSlice, velSlice := pos.Slice(cursor), vel.Slice(cursor)
			for i := range cursor.IDs {
				posSlice[i] = comps.Position{X: 1, Y: 2}
				velSlice[i] = comps.Velocity{X: 3, Y: 4}
			}
		}
	}
}
