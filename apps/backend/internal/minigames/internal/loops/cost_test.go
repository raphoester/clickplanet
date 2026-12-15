package loops

import (
	"math"
	"syscall"
	"testing"
	"time"
)

func cpuTime(b *testing.B) time.Duration {
	b.Helper()
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		b.Fatal(err)
	}
	return time.Duration(usage.Utime.Nano() + usage.Stime.Nano())
}

func crowded(b *testing.B) *Battle {
	b.Helper()
	teams := make([]int, 20)
	for k := range teams {
		teams[k] = k % 4
	}
	return NewBattle(squareField(b, len(teams)), teams, DefaultRules(), 11)
}

func BenchmarkACrowdedTick(b *testing.B) {
	battle := crowded(b)
	b.Logf("%d tiles", battle.field.Count())
	k := 0
	from := cpuTime(b)
	for b.Loop() {
		for pilot := range battle.pilots {
			battle.Command(pilot, Command{Want: float64(pilot) + math.Sin(float64(k)/15+float64(pilot))*2.5})
		}
		battle.Step(Tick)
		battle.Events()
		battle.Pilots()
		battle.Laid()
		k++
	}
	b.ReportMetric(float64(cpuTime(b)-from)/float64(b.N), "cpu-ns/op")
}

func BenchmarkACapture(b *testing.B) {
	battle := crowded(b)
	p := battle.pilots[0]
	from := cpuTime(b)
	for b.Loop() {
		p.Trail = append(p.Trail[:0], p.Tile)
		battle.capture(p)
	}
	b.ReportMetric(float64(cpuTime(b)-from)/float64(b.N), "cpu-ns/op")
}
