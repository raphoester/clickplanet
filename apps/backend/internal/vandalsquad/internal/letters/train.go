package letters

import (
	"math"
	"math/rand/v2"
	"sync"
)

type Lesson struct {
	Epochs int
	// Letters drawn afresh each epoch, every class as often.
	Letters int
	Batch   int
	Workers int
	Seed    uint64
}

// The points of one letter of a class of Classes, painted as a player paints: none when it cannot be drawn.
type Draw func(r *rand.Rand, class int) []Point

// A network taught on letters drawn for it, and the mean loss of each epoch told as it ends.
func Train(lesson Lesson, draw Draw, told func(epoch int, loss float64)) Network {
	network := randomNetwork(rand.New(rand.NewPCG(lesson.Seed, 0))) //nolint:gosec // a seeded draw, so a lesson teaches the same network.
	learner := adamOf(network)
	workers := make([]worker, lesson.Workers)
	for i := range workers {
		workers[i] = worker{grads: emptyNetwork(), pass: &pass{}}
	}
	for epoch := range lesson.Epochs {
		loss, seen := 0.0, 0
		for start := 0; start < lesson.Letters; start += lesson.Batch {
			end := min(start+lesson.Batch, lesson.Letters)
			var wait sync.WaitGroup
			for w := range workers {
				wait.Go(func() {
					workers[w].learn(network, lesson, draw, epoch, start+w, end, len(workers))
				})
			}
			wait.Wait()
			total := emptyNetwork()
			count := 0
			for w := range workers {
				add(total, workers[w].grads)
				loss += workers[w].loss
				count += workers[w].count
			}
			seen += count
			if count > 0 {
				learner.step(network, total, count)
			}
		}
		told(epoch, loss/float64(max(seen, 1)))
	}
	return network
}

type worker struct {
	grads Network
	pass  *pass
	loss  float64
	count int
}

func (w *worker) learn(network Network, lesson Lesson, draw Draw, epoch, from, until, step int) {
	for _, p := range w.grads.params() {
		clear(p)
	}
	w.loss, w.count = 0, 0
	for k := from; k < until; k += step {
		class := k % classes
		r := rand.New(rand.NewPCG(lesson.Seed, uint64(epoch)<<32|uint64(k))) //nolint:gosec // a seeded draw, not a secret.
		points := draw(r, class)
		if len(points) == 0 {
			continue
		}
		w.pass.in = pictureOf(points)
		w.loss += network.learn(w.pass, class, w.grads)
		w.count++
	}
}

func add(total, grads Network) {
	from := grads.params()
	for i, p := range total.params() {
		for j := range p {
			p[j] += from[i][j]
		}
	}
}

const (
	rate   = 1e-3
	beta1  = 0.9
	beta2  = 0.999
	adamEp = 1e-8
)

type adam struct {
	m, v [][]float32
	t    int
}

func adamOf(network Network) *adam {
	a := &adam{}
	for _, p := range network.params() {
		a.m = append(a.m, make([]float32, len(p)))
		a.v = append(a.v, make([]float32, len(p)))
	}
	return a
}

func (a *adam) step(network, grads Network, count int) {
	a.t++
	fix1 := 1 - math.Pow(beta1, float64(a.t))
	fix2 := 1 - math.Pow(beta2, float64(a.t))
	g := grads.params()
	for i, p := range network.params() {
		m, v := a.m[i], a.v[i]
		for j := range p {
			grad := float64(g[i][j]) / float64(count)
			m[j] = float32(beta1*float64(m[j]) + (1-beta1)*grad)
			v[j] = float32(beta2*float64(v[j]) + (1-beta2)*grad*grad)
			p[j] -= float32(rate * (float64(m[j]) / fix1) / (math.Sqrt(float64(v[j])/fix2) + adamEp))
		}
	}
}
