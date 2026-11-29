package plan

import (
	"math"
	"testing"
)

// The flow model, anchored against the one the shipped network was measured
// with.
//
// Simulate walks the ops Build emits and solves for capacity and back-pressure;
// PropagateLoop is linear and reads the schedule. They answer the same question
// for every shape the linear one is valid on, and where they part company is
// exactly where the linear one says it stops (n > m, the dead-ended spare
// ports). A model that agreed with nothing would be a second implementation of
// the thing under test.

// The two loads every test here builds: a free output belt on every port, and
// the same rate on every input.
func freeOutputs(m int) []float64 {
	out := make([]float64, m)
	for i := range out {
		out[i] = 1
	}
	return out
}

func evenInputs(n int, load float64) []float64 {
	in := make([]float64, n)
	for i := range in {
		in[i] = load
	}
	return in
}

// TestPlainShapesMatchTheLinearModel. For n <= m nothing dead-ends, the network
// free flows, and every output carries S/max(N, M) -- which is what
// TestLoopbackShapesDeliverEvenOutputs asserts of PropagateLoop and what M2
// measures in the game (3->5 saturated delivers 782 items against a bare belt's
// 1306, which is three fifths).
func TestPlainShapesMatchTheLinearModel(t *testing.T) {
	for m := 1; m <= 8; m++ {
		for n := 1; n <= m; n++ {
			ops, pt, ok := Build(nil, edges(n, m), 100, 200)
			if !ok {
				t.Fatalf("%d->%d refused", n, m)
			}
			for _, load := range []float64{0.125, 0.5, 1.0} {
				del, tak, conv := Simulate(ops, evenInputs(n, load), freeOutputs(m))
				if !conv {
					t.Fatalf("%d->%d load %g: the flow model did not converge", n, m, load)
				}
				var s float64
				for _, v := range tak {
					s += v
				}
				if want := float64(n) * load; math.Abs(s-want) > 1e-9 {
					t.Fatalf("%d->%d load %g: the network took %g of the %g on offer, "+
						"and nothing should throttle it for n <= m", n, m, load, s, want)
				}
				rows, lin := PropagateLoop(evenInputs(n, load), pt)
				if !lin {
					t.Fatalf("%d->%d: PropagateLoop did not converge", n, m)
				}
				for j := 0; j < m; j++ {
					if math.Abs(del[j]-rows[j]) > 1e-9 {
						t.Fatalf("%d->%d load %g: output %d carries %g and the linear "+
							"model says %g", n, m, load, j, del[j], rows[j])
					}
				}
			}
		}
	}
}

// TestFlowConservesWhatItTakes. A network that delivered more than it took, or
// swallowed the difference, would make every exactness figure in prio_test.go a
// measurement of nothing.
func TestFlowConservesWhatItTakes(t *testing.T) {
	for _, nm := range [][2]int{{4, 4}, {3, 5}, {5, 3}, {8, 8}, {7, 2}, {1, 8}, {9, 15}} {
		n, m := nm[0], nm[1]
		ops, _, _ := Build(nil, edges(n, m), 0, 0)
		for _, load := range []float64{0.1, 0.5, 1.0} {
			del, tak, ok := Simulate(ops, evenInputs(n, load), freeOutputs(m))
			if !ok {
				t.Fatalf("%d->%d load %g: no convergence", n, m, load)
			}
			var in, out float64
			for _, v := range tak {
				in += v
			}
			for _, v := range del {
				out += v
			}
			if math.Abs(in-out) > 1e-9 {
				t.Fatalf("%d->%d load %g: %g in, %g out", n, m, load, in, out)
			}
		}
	}
}

// TestSaturatedDeadEndShapesDeliverFullBelts is the half of n > m the game
// measured first: M2's a5to3 rig is five inputs into three outputs, and as a
// butterfly with two spare ports dead-ended it delivered 1304 items to each of
// the three against a bare belt's 1306, at 0.00% spread. Since spreads every
// shape here but 4->1 is the priority construction with an empty priority
// tier, and the claim is the same.
func TestSaturatedDeadEndShapesDeliverFullBelts(t *testing.T) {
	for _, nm := range [][2]int{{5, 3}, {4, 1}, {7, 5}, {8, 3}, {3, 2}} {
		n, m := nm[0], nm[1]
		ops, _, _ := Build(nil, edges(n, m), 0, 0)
		del, _, ok := Simulate(ops, evenInputs(n, 1), freeOutputs(m))
		if !ok {
			t.Fatalf("%d->%d: no convergence", n, m)
		}
		for j, v := range del {
			if math.Abs(v-1) > 1e-9 {
				t.Fatalf("%d->%d saturated: output %d carries %g and every one of "+
					"them should carry a full belt", n, m, j, v)
			}
		}
	}
}

// TestMoreInputsThanOutputsSplitEvenly is spreads' claim: a balancer with more
// inputs than outputs, every output free, delivers the same to each output at
// every load, whichever inputs are fed and however much.
//
// The plain network did not. It dead-ended N-M of its spare output ports, and a
// splitter whose one output is dead gives the whole of its input to the other,
// so a 6->4 fed two belts delivered 1/3, 1/3, 2/3, 2/3, and with one input fed
// it delivered 1/6, 1/6, 1/3, 1/3 where a balancer gives a quarter each. A
// player reported the 6->4 against 0.3.10; this test was red on that network at
// both loads, and the plain one is still pinned below where spreads does not
// reach (P = 64).
//
// Exhaustive over every subset of fed inputs at a fixed partial load for every
// shape to 8 inputs; for every n > m shape to 32 inputs, the even load at two
// fill levels, one input fed alone, and fractional loads from a fixed sample.
func TestMoreInputsThanOutputsSplitEvenly(t *testing.T) {
	even := func(n, m int, ops []Op, in []float64) {
		t.Helper()
		del, tak, ok := Simulate(ops, in, freeOutputs(m))
		if !ok {
			t.Fatalf("%d->%d in %v: no convergence", n, m, in)
		}
		var s, took float64
		for _, v := range in {
			s += v
		}
		for _, v := range tak {
			took += v
		}
		want := math.Min(s, float64(m)) / float64(m)
		for _, v := range del {
			if math.Abs(v-want) > 1e-6 {
				t.Fatalf("%d->%d in %v delivers %v; every output should carry %g",
					n, m, in, del, want)
			}
		}
		if math.Abs(took-math.Min(s, float64(m))) > 1e-6 {
			t.Fatalf("%d->%d in %v took %g of %g on offer", n, m, in, took, s)
		}
	}
	// Every subset of fed inputs at a third of a belt each, to eight inputs.
	for n := 3; n <= 8; n++ {
		for m := 2; m < n; m++ {
			ops, _, _ := Build(nil, edges(n, m), 0, 0)
			for mask := 1; mask < 1<<uint(n); mask++ {
				in := make([]float64, n)
				for i := range in {
					if mask&(1<<uint(i)) != 0 {
						in[i] = 1.0 / 3
					}
				}
				even(n, m, ops, in)
			}
		}
	}
	seed := uint64(0x6b6f)
	rnd := func() float64 {
		seed = seed*6364136223846793005 + 1442695040888963407
		return float64(seed>>11) / float64(1<<53)
	}
	for n := 3; n <= 32; n++ {
		for m := 2; m < n; m++ {
			ops, pt, _ := Build(nil, edges(n, m), 0, 0)
			if !spreads(pt) {
				t.Fatalf("%d->%d is built plain", n, m)
			}
			full := float64(m) / float64(n)
			even(n, m, ops, evenInputs(n, full/2))
			even(n, m, ops, evenInputs(n, full*0.9))
			one := make([]float64, n)
			one[n-1] = 1
			even(n, m, ops, one)
			for trial := 0; trial < 3; trial++ {
				in := make([]float64, n)
				var s float64
				for i := range in {
					in[i] = rnd()
					s += in[i]
				}
				if s > 0.9*float64(m) {
					for i := range in {
						in[i] *= 0.9 * float64(m) / s
					}
				}
				even(n, m, ops, in)
			}
		}
	}
	// Where spreads does not reach, the plain network is what is built and
	// the uneven split is what it does: a 40->33 at partial load is not even.
	ops, pt, _ := Build(nil, edges(40, 33), 0, 0)
	if spreads(pt) {
		t.Fatal("40->33 spreads; it is P = 64 and the construction does not fit")
	}
	del, _, ok := Simulate(ops, evenInputs(40, 0.5), freeOutputs(33))
	if !ok {
		t.Fatal("40->33 at half load: no convergence")
	}
	lo, hi := math.Inf(1), 0.0
	for _, v := range del {
		lo, hi = math.Min(lo, v), math.Max(hi, v)
	}
	if hi-lo < 1e-3 {
		t.Fatalf("40->33 at half load delivers %v evenly; the plain network at "+
			"P = 64 was recorded uneven, and if that changed the README's "+
			"exception should go", del)
	}
}

// TestABlockedOutputIsNotRebalancedUnderPartialLoad is the SECOND record of
// what the model says about the shipped plain network, and it is the sharper of
// the two: block one output of a 4x4 and feed it a quarter of a belt on each
// input, and the port that PAIRS with the blocked one at the last stage takes
// double while the other two take their quarter.
//
// It is the butterfly rather than a defect. The last stage's splitter has two
// output rows and one of them is blocked, so it gives the whole of its input to
// the other -- and its input is half the network's flow, not a quarter. Under
// SATURATION the same rig is exact, which is what M2's `block` rig measures in
// the game: 4 out with the fourth blocked delivers 1306 1304 1306.
//
// No rig anywhere drives a blocked output at partial load, so this is a model
// result and not a measurement. The priority network does not share it --
// TestABlockedOutputIsRebalancedByTheTiers -- because a tier balancer is square
// and recirculates where the plain network dead-ends.
func TestABlockedOutputIsNotRebalancedUnderPartialLoad(t *testing.T) {
	ops, _, _ := Build(nil, edges(4, 4), 0, 0)
	out := freeOutputs(4)
	out[2] = 0
	del, tak, ok := Simulate(ops, evenInputs(4, 0.25), out)
	if !ok {
		t.Fatal("no convergence")
	}
	var s float64
	for _, v := range tak {
		s += v
	}
	if math.Abs(s-1) > 1e-9 {
		t.Fatalf("took %g of the 1 belt on offer", s)
	}
	want := []float64{0.25, 0.25, 0, 0.5}
	for j, v := range del {
		if math.Abs(v-want[j]) > 1e-9 {
			t.Fatalf("a 4x4 at quarter load with output 2 blocked delivers %v; the "+
				"model has recorded %v", del, want)
		}
	}
	// ...and saturated it is exact, which is the half the game has measured.
	del, _, _ = Simulate(ops, evenInputs(4, 1), out)
	for j, v := range del {
		want := 1.0
		if j == 2 {
			want = 0
		}
		if math.Abs(v-want) > 1e-9 {
			t.Fatalf("saturated with output 2 blocked: output %d carries %g, want %g",
				j, v, want)
		}
	}
}

// TestTheDoubledNetworkIsThroughputUnlimited is twice's claim: wherever the
// plain network is two butterflies deep, any set of full input belts feeding
// any set of open output belts moves min(inputs, outputs) belts. Every link in
// the model carries one belt, which is the hidden belts running no faster than
// the player's; the game runs them faster, so this is the harder case.
//
// Exhaustive over every subset on both sides for every shape to 6x6 and for
// 8x8, and over a fixed pseudo-random sample at 16x16 and 32x32. And the
// exception pinned rather than remembered: at 64 lines, where twice is false,
// four adjacent inputs feeding four spread-out outputs move one belt of four.
func TestTheDoubledNetworkIsThroughputUnlimited(t *testing.T) {
	try := func(n, m int, ops []Op, im, om uint64) (took, want float64) {
		in, out := make([]float64, n), make([]float64, m)
		k, j := 0, 0
		for b := 0; b < n; b++ {
			if im>>uint(b)&1 == 1 {
				in[b] = 1
				k++
			}
		}
		for b := 0; b < m; b++ {
			if om>>uint(b)&1 == 1 {
				out[b] = 1
				j++
			}
		}
		_, tak, ok := Simulate(ops, in, out)
		if !ok {
			t.Fatalf("%d->%d in=%b out=%b: the flow model did not converge", n, m, im, om)
		}
		for _, v := range tak {
			took += v
		}
		return took, float64(min(k, j))
	}
	check := func(n, m int, ops []Op, im, om uint64) {
		if took, want := try(n, m, ops, im, om); took < want-1e-9 {
			t.Fatalf("%d->%d: inputs %0*b into outputs %0*b move %g belts of %g",
				n, m, n, im, m, om, took, want)
		}
	}
	exhaust := func(n, m int) {
		ops, pt, _ := Build(nil, edges(n, m), 100, 200)
		if !twice(pt.P) && pt.P > 2 {
			t.Fatalf("%d->%d (P=%d) is one butterfly deep", n, m, pt.P)
		}
		for im := uint64(1); im < 1<<uint(n); im++ {
			for om := uint64(1); om < 1<<uint(m); om++ {
				check(n, m, ops, im, om)
			}
		}
	}
	for n := 1; n <= 6; n++ {
		for m := 1; m <= 6; m++ {
			exhaust(n, m)
		}
	}
	exhaust(8, 8)

	// A linear congruential generator, so the sample is the same on every run.
	seed := uint64(1)
	next := func(lim int) int {
		seed = seed*6364136223846793005 + 1442695040888963407
		return int(seed>>33) % lim
	}
	for _, p := range []int{16, 32} {
		ops, _, _ := Build(nil, edges(p, p), 100, 200)
		if !twice(p) {
			t.Fatalf("P=%d is one butterfly deep", p)
		}
		for i := 0; i < 400; i++ {
			var im, om uint64
			for c := 1 + next(8); c > 0; c-- {
				im |= 1 << uint(next(p))
			}
			for c := 1 + next(8); c > 0; c-- {
				om |= 1 << uint(next(p))
			}
			check(p, p, ops, im, om)
		}
	}

	ops, _, _ := Build(nil, edges(64, 64), 100, 200)
	if twice(64) {
		t.Fatal("P=64 is two butterflies deep, and two do not fit the slot")
	}
	if took, _ := try(64, 64, ops, 0xf, 1|1<<16|1<<32|1<<48); math.Abs(took-1) > 1e-9 {
		t.Fatalf("64->64: four adjacent inputs into four outputs 16 apart move %g "+
			"belts; the README says a 64-line balancer can be held to one", took)
	}
}
