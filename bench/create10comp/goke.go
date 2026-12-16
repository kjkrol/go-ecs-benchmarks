package create10comp

import (
	"testing"
	"time"

	"github.com/kjkrol/goke/v3"
	"github.com/mlange-42/go-ecs-benchmarks/bench/comps"
)

func runGOKe(b *testing.B, n int) {
	ecs := goke.New()

	var c1 goke.Comp[comps.C1]
	var c2 goke.Comp[comps.C2]
	var c3 goke.Comp[comps.C3]
	var c4 goke.Comp[comps.C4]
	var c5 goke.Comp[comps.C5]
	var c6 goke.Comp[comps.C6]
	var c7 goke.Comp[comps.C7]
	var c8 goke.Comp[comps.C8]
	var c9 goke.Comp[comps.C9]
	var c10 goke.Comp[comps.C10]
	var factory *goke.Factory
	var query *goke.Query
	var remover *goke.Remover
	ecs.Setup(goke.SystemFn{OnInit: func(si *goke.SysInit) {
		factory = si.NewFactory(&c1, &c2, &c3, &c4, &c5, &c6, &c7, &c8, &c9, &c10)
		query = si.NewQueryBuilder(&c1).Build()
		remover = si.Remover()
	}})

	// removeSys is the untimed cleanup between iterations, never the
	// measured operation.
	removeSys := ecs.RegSys(goke.SystemFn{OnUpdate: func(cb *goke.CmdBuf, _ time.Duration) {
		query.All()
		for query.Next() {
			buf := query.BeginMigrate(cb)
			for _, id := range query.Cursor().IDs {
				buf.Add(id)
			}
			buf.Commit(remover)
		}
	}})
	ecs.SetPlan(func(ctx goke.RunCtx, d time.Duration) {
		ctx.Run(removeSys, d)
		_ = ctx.Sync()
	})

	factory.Create(n)
	for factory.Next() {
	}

	ecs.Tick(0)

	cursor := &factory.Cursor
	for b.Loop() {
		factory.Create(n)
		for factory.Next() {
			s1 := c1.Slice(cursor)
			s2 := c2.Slice(cursor)
			s3 := c3.Slice(cursor)
			s4 := c4.Slice(cursor)
			s5 := c5.Slice(cursor)
			s6 := c6.Slice(cursor)
			s7 := c7.Slice(cursor)
			s8 := c8.Slice(cursor)
			s9 := c9.Slice(cursor)
			s10 := c10.Slice(cursor)
			for i := range cursor.IDs {
				s1[i] = comps.C1{X: 1, Y: 2}
				s2[i] = comps.C2{X: 1, Y: 2}
				s3[i] = comps.C3{X: 1, Y: 2}
				s4[i] = comps.C4{X: 1, Y: 2}
				s5[i] = comps.C5{X: 1, Y: 2}
				s6[i] = comps.C6{X: 1, Y: 2}
				s7[i] = comps.C7{X: 1, Y: 2}
				s8[i] = comps.C8{X: 1, Y: 2}
				s9[i] = comps.C9{X: 1, Y: 2}
				s10[i] = comps.C10{X: 1, Y: 2}
			}
		}
		b.StopTimer()
		ecs.Tick(0)
		b.StartTimer()
	}
}
