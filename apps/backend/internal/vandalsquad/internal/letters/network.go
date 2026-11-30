package letters

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
)

// What the network tells apart. A reading folds the two cases of a letter into one.
const Classes = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

const (
	classes  = len(Classes)
	kernel   = 3
	first    = 16
	second   = 32
	half     = side / 2
	quarter  = side / 4
	flat     = second * quarter * quarter
	neurons  = 128
	floatLen = 4
)

var ErrInvalidModel = errors.New("not a model of this network")

type layer struct {
	w, b []float32
}

func layerOf(weights, biases int) layer {
	return layer{w: make([]float32, weights), b: make([]float32, biases)}
}

func (l layer) params() [][]float32 {
	return [][]float32{l.w, l.b}
}

// Two convolutions of 3 by 3, each pooled by 2, then two dense layers: 115,326 weights.
type Network struct {
	conv1, conv2, dense1, dense2 layer
}

func emptyNetwork() Network {
	return Network{
		conv1:  layerOf(first*kernel*kernel, first),
		conv2:  layerOf(second*first*kernel*kernel, second),
		dense1: layerOf(neurons*flat, neurons),
		dense2: layerOf(classes*neurons, classes),
	}
}

func (n Network) params() [][]float32 {
	var all [][]float32
	for _, l := range []layer{n.conv1, n.conv2, n.dense1, n.dense2} {
		all = append(all, l.params()...)
	}
	return all
}

func randomNetwork(r *rand.Rand) Network {
	n := emptyNetwork()
	fanIns := []int{kernel * kernel, first * kernel * kernel, flat, neurons}
	for i, l := range []layer{n.conv1, n.conv2, n.dense1, n.dense2} {
		bound := 1 / math.Sqrt(float64(fanIns[i]))
		for _, p := range l.params() {
			for j := range p {
				p[j] = float32((r.Float64()*2 - 1) * bound)
			}
		}
	}
	return n
}

// The weights, little endian float32, layer after layer, weights before biases.
func (n Network) Bytes() []byte {
	var out []byte
	for _, p := range n.params() {
		for _, v := range p {
			out = binary.LittleEndian.AppendUint32(out, math.Float32bits(v))
		}
	}
	return out
}

func NetworkOf(raw []byte) (Network, error) {
	n := emptyNetwork()
	at := 0
	for _, p := range n.params() {
		if len(raw) < at+len(p)*floatLen {
			return Network{}, fmt.Errorf("%w: %d bytes", ErrInvalidModel, len(raw))
		}
		for j := range p {
			p[j] = math.Float32frombits(binary.LittleEndian.Uint32(raw[at:]))
			at += floatLen
		}
	}
	if at != len(raw) {
		return Network{}, fmt.Errorf("%w: %d bytes", ErrInvalidModel, len(raw))
	}
	return n, nil
}

// One letter through the network, with what each layer gave, for learning from it.
type pass struct {
	in     picture
	c1     [first * side * side]float32
	p1     [first * half * half]float32
	at1    [first * half * half]int32
	c2     [second * half * half]float32
	p2     [flat]float32
	at2    [flat]int32
	h      [neurons]float32
	logits [classes]float32
}

func (n Network) forward(p *pass) {
	convolve(p.in[:], 1, side, n.conv1, first, p.c1[:])
	pool(p.c1[:], first, side, p.p1[:], p.at1[:])
	convolve(p.p1[:], first, half, n.conv2, second, p.c2[:])
	pool(p.c2[:], second, half, p.p2[:], p.at2[:])
	dense(p.p2[:], n.dense1, p.h[:], true)
	dense(p.h[:], n.dense2, p.logits[:], false)
}

func convolve(in []float32, ins, size int, l layer, outs int, out []float32) {
	for o := range outs {
		for y := range size {
			for x := range size {
				sum := l.b[o]
				for i := range ins {
					for ky := range kernel {
						yy := y + ky - 1
						if yy < 0 || yy >= size {
							continue
						}
						for kx := range kernel {
							xx := x + kx - 1
							if xx < 0 || xx >= size {
								continue
							}
							sum += l.w[((o*ins+i)*kernel+ky)*kernel+kx] * in[(i*size+yy)*size+xx]
						}
					}
				}
				out[(o*size+y)*size+x] = max(sum, 0)
			}
		}
	}
}

func pool(in []float32, channels, size int, out []float32, at []int32) {
	half := size / 2
	for c := range channels {
		for y := range half {
			for x := range half {
				corner := int32((c*size+2*y)*size + 2*x)
				best := corner
				for _, k := range [3]int32{1, int32(size), int32(size) + 1} {
					if in[corner+k] > in[best] {
						best = corner + k
					}
				}
				out[(c*half+y)*half+x], at[(c*half+y)*half+x] = in[best], best
			}
		}
	}
}

func dense(in []float32, l layer, out []float32, relu bool) {
	for o := range out {
		sum := l.b[o]
		row := l.w[o*len(in) : (o+1)*len(in)]
		for i, v := range in {
			sum += row[i] * v
		}
		if relu {
			sum = max(sum, 0)
		}
		out[o] = sum
	}
}

func softmax(logits []float32) []float64 {
	top := logits[0]
	for _, v := range logits {
		top = max(top, v)
	}
	odds := make([]float64, len(logits))
	total := 0.0
	for i, v := range logits {
		odds[i] = math.Exp(float64(v - top))
		total += odds[i]
	}
	for i := range odds {
		odds[i] /= total
	}
	return odds
}

// Adds to grads what one letter of this class teaches, and answers its loss.
func (n Network) learn(p *pass, class int, grads Network) float64 {
	n.forward(p)
	odds := softmax(p.logits[:])
	var dLogits [classes]float32
	for i, v := range odds {
		dLogits[i] = float32(v)
	}
	dLogits[class]--

	var dH [neurons]float32
	backDense(p.h[:], dLogits[:], n.dense2, grads.dense2, dH[:])
	for i := range dH {
		if p.h[i] <= 0 {
			dH[i] = 0
		}
	}
	var dP2 [flat]float32
	backDense(p.p2[:], dH[:], n.dense1, grads.dense1, dP2[:])

	var dC2 [second * half * half]float32
	unpool(dP2[:], p.at2[:], p.c2[:], dC2[:])
	var dP1 [first * half * half]float32
	backConvolve(p.p1[:], first, half, dC2[:], second, n.conv2, grads.conv2, dP1[:])

	var dC1 [first * side * side]float32
	unpool(dP1[:], p.at1[:], p.c1[:], dC1[:])
	backConvolve(p.in[:], 1, side, dC1[:], first, n.conv1, grads.conv1, []float32{})
	return -math.Log(max(odds[class], 1e-12))
}

func backDense(in, dOut []float32, l, grads layer, dIn []float32) {
	for o, g := range dOut {
		if g == 0 {
			continue
		}
		grads.b[o] += g
		row, gRow := l.w[o*len(in):(o+1)*len(in)], grads.w[o*len(in):(o+1)*len(in)]
		for i, v := range in {
			gRow[i] += g * v
			dIn[i] += g * row[i]
		}
	}
}

func unpool(dPooled []float32, at []int32, activated, dOut []float32) {
	for k, g := range dPooled {
		if activated[at[k]] > 0 {
			dOut[at[k]] += g
		}
	}
}

func backConvolve(in []float32, ins, size int, dOut []float32, outs int, l, grads layer, dIn []float32) {
	for o := range outs {
		for y := range size {
			for x := range size {
				g := dOut[(o*size+y)*size+x]
				if g == 0 {
					continue
				}
				grads.b[o] += g
				for i := range ins {
					for ky := range kernel {
						yy := y + ky - 1
						if yy < 0 || yy >= size {
							continue
						}
						for kx := range kernel {
							xx := x + kx - 1
							if xx < 0 || xx >= size {
								continue
							}
							w := ((o*ins+i)*kernel+ky)*kernel + kx
							grads.w[w] += g * in[(i*size+yy)*size+xx]
							if len(dIn) > 0 {
								dIn[(i*size+yy)*size+xx] += g * l.w[w]
							}
						}
					}
				}
			}
		}
	}
}
