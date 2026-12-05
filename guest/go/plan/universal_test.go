package plan

import (
	"math"
	"testing"
)

// The universal network: plan.go's "The universal network" block is the
// reason, and these hold it the way plan_test.go, prio_test.go and
// delay_test.go hold the other two constructions.

func univBuild(t *testing.T, es []Edge, ox, oy int32) ([]Op, Ports) {
	t.Helper()
	ops, pt, ok := BuildKind(nil, es, ox, oy, KindUniversal)
	if !ok {
		t.Fatalf("%d->%d refused", pt.N, pt.M)
	}
	return ops, pt
}

// TestEveryUniversalShapeFitsItsSlot is ShapeEdgesKind's promise that every
// shape up to UniversalMaxSide a side is built, over all 1024 of them: inside
// its extent, inside the slot, no two hidden entities on one tile, and every
// linked end wired once. A recv end with no partner would be a row of the
// butterfly nothing ever enters, which the flow model cannot see because it
// reads a missing feed as an idle one.
func TestEveryUniversalShapeFitsItsSlot(t *testing.T) {
	const ox, oy = 100, 200
	for n := 1; n <= UniversalMaxSide; n++ {
		for m := 1; m <= UniversalMaxSide; m++ {
			ops, pt := univBuild(t, edges(n, m), ox, oy)
			if want := n > 2 || m > 2; pt.Univ != want {
				t.Fatalf("%d->%d: Univ=%v", n, m, pt.Univ)
			}
			w, h := extentOf(pt)
			if w > SlotWidth || h > SlotHeight {
				t.Fatalf("%d->%d is %dx%d and a slot is %dx%d", n, m, w, h, SlotWidth, SlotHeight)
			}
			seen := map[[2]int32]int{}
			partners := map[int32]int{}
			for i, o := range ops {
				if o.Link == LinkInput {
					if o.Pair < 0 || ops[o.Pair].Link != LinkOutput {
						t.Fatalf("%d->%d: op %d is an input end with no output end for a partner", n, m, i)
					}
					partners[o.Pair]++
				}
				if o.Link == LinkOutput && o.Pair >= 0 {
					t.Fatalf("%d->%d: op %d is an output end carrying a Pair", n, m, i)
				}
				if o.Visible {
					continue
				}
				for _, tl := range tilesOf(o) {
					if j, dup := seen[tl]; dup {
						t.Fatalf("%d->%d: ops %d and %d both want tile %v", n, m, j, i, tl)
					}
					seen[tl] = i
					if x, y := int(tl[0]-ox), int(tl[1]-oy); x < 0 || x >= w || y < 0 || y >= h {
						t.Fatalf("%d->%d: op %d at %v is outside its %dx%d extent", n, m, i, tl, w, h)
					}
				}
			}
			for i, o := range ops {
				if o.Link == LinkOutput && partners[int32(i)] != 1 {
					t.Fatalf("%d->%d: output end %d (visible %v) is the partner of %d input ends",
						n, m, i, o.Visible, partners[int32(i)])
				}
			}
		}
	}
	for _, nm := range [][2]int{{33, 1}, {1, 33}, {33, 33}, {33, 31}} {
		if _, fits := ShapeEdgesKind(edges(nm[0], nm[1]), KindUniversal); fits {
			t.Fatalf("%d->%d is past UniversalMaxSide and fits", nm[0], nm[1])
		}
		if _, _, ok := BuildKind(nil, edges(nm[0], nm[1]), 0, 0, KindUniversal); ok {
			t.Fatalf("%d->%d is past UniversalMaxSide and builds", nm[0], nm[1])
		}
	}
}

// waterfill is the even split the universal part promises: `total` over
// capacities `caps`, every one given the same until it is full and the rest
// shared by those that are not.
func waterfill(total float64, caps []float64) []float64 {
	lo, hi := 0.0, 0.0
	for _, c := range caps {
		hi = math.Max(hi, c)
	}
	for it := 0; it < 100; it++ {
		mid := (lo + hi) / 2
		s := 0.0
		for _, c := range caps {
			s += math.Min(c, mid)
		}
		if s < total {
			lo = mid
		} else {
			hi = mid
		}
	}
	out := make([]float64, len(caps))
	for i, c := range caps {
		out[i] = math.Min(c, hi)
	}
	return out
}

// TestUniversalOutputsAreEvenAtEveryLoad is the part's promise in the model:
// whatever the inputs offer and whatever the outputs will take, min of the two
// moves and the outputs get it in equal shares, every one capped by what it
// takes. Pseudo-random feeds and outputs over every shape to 12x12, with
// outputs closed, slowed and open.
//
// The input side is asserted only where nothing backs up. With the outputs the
// bottleneck the model draws the inputs of these loops unevenly where the game
// draws them evenly (the univ suite measures it: `uidle`, `unm` and `unmb` for
// more inputs than outputs, `udraw` for fewer with two outputs blocked), and the
// model has been wrong both ways on a backed-up loop: flowmodel_test.go's
// simulate settles a jammed recirculation by its own fixed point, not the
// engine's.
func TestUniversalOutputsAreEvenAtEveryLoad(t *testing.T) {
	seed := uint64(99)
	rnd := func() float64 {
		seed = seed*6364136223846793005 + 1442695040888963407
		return float64(seed>>11) / float64(1<<53)
	}
	cases := 0
	for n := 1; n <= 12; n++ {
		for m := 1; m <= 12; m++ {
			ops, pt := univBuild(t, edges(n, m), 0, 0)
			if !pt.Univ {
				continue
			}
			for trial := 0; trial < 40; trial++ {
				in, caps := make([]float64, n), make([]float64, m)
				s, cs := 0.0, 0.0
				for i := range in {
					switch trial % 4 {
					case 0:
						in[i] = rnd()
					case 1:
						if rnd() < 0.6 {
							in[i] = 1
						}
					case 2:
						in[i] = 0.3
					default:
						in[i] = 1
					}
					s += in[i]
				}
				for j := range caps {
					switch r := rnd(); {
					case r < 0.3:
					case r < 0.5:
						caps[j] = 0.1 + 0.8*rnd()
					default:
						caps[j] = 1
					}
					cs += caps[j]
				}
				cases++
				del, tak, ok := Simulate(ops, in, caps)
				if !ok {
					t.Fatalf("%d->%d in %.2f caps %.2f: no convergence", n, m, in, caps)
				}
				d := math.Min(s, cs)
				want := waterfill(d, caps)
				took, gave := 0.0, 0.0
				for i := range tak {
					took += tak[i]
				}
				for j := range del {
					gave += del[j]
					if math.Abs(del[j]-want[j]) > 1e-6 {
						t.Fatalf("%d->%d in %.2f caps %.2f delivers %.4f, even is %.4f",
							n, m, in, caps, del, want)
					}
				}
				if math.Abs(took-gave) > 1e-6 || math.Abs(gave-d) > 1e-6 {
					t.Fatalf("%d->%d in %.2f caps %.2f took %.4f and delivered %.4f of %.4f",
						n, m, in, caps, took, gave, d)
				}
				if s <= cs {
					for i := range tak {
						if math.Abs(tak[i]-in[i]) > 1e-6 {
							t.Fatalf("%d->%d in %.2f caps %.2f: room for all of it and input %d gave %.4f",
								n, m, in, caps, i, tak[i])
						}
					}
				}
			}
		}
	}
	if cases != 5600 {
		t.Fatalf("%d cases; the sample was 5600", cases)
	}
}

// TestABlockedOutputIsRebalancedByTheUniversalNetwork is
// TestABlockedOutputIsNotRebalancedUnderPartialLoad's rig on the universal
// part: the 4x4 at quarter load with its third output blocked gives the other
// three a third of a belt each where the plain one gives 1/4, 1/4 and 1/2.
func TestABlockedOutputIsRebalancedByTheUniversalNetwork(t *testing.T) {
	ops, _ := univBuild(t, edges(4, 4), 0, 0)
	out := freeOutputs(4)
	out[2] = 0
	del, _, ok := Simulate(ops, evenInputs(4, 0.25), out)
	if !ok {
		t.Fatal("no convergence")
	}
	for j, v := range del {
		want := 1.0 / 3
		if j == 2 {
			want = 0
		}
		if math.Abs(v-want) > 1e-9 {
			t.Fatalf("a universal 4x4 at quarter load with output 2 blocked delivers %v", del)
		}
	}
}

// TestUniversalReadsNoPriorityFlag: a flag left on an edge (a part that was
// prioritised before the guest refused it, or a pasted one) changes nothing
// about the universal network, on either side.
func TestUniversalReadsNoPriorityFlag(t *testing.T) {
	for _, c := range [][3]int{{4, 4, 1}, {3, 5, 2}, {8, 7, 3}, {2, 2, 1}, {12, 9, 8}} {
		want, wpt := univBuild(t, edges(c[0], c[1]), 10, 20)
		es := prioEdges(c[0], c[1], c[2])
		es[0].Prio = true // an input, which the other kind refuses outright
		got, gpt := univBuild(t, es, 10, 20)
		if gpt != wpt || gpt.QIn != 0 || gpt.QOut != 0 {
			t.Fatalf("%v: shape %+v with flags, %+v without", c, gpt, wpt)
		}
		if opsDigest(got) != opsDigest(want) {
			t.Fatalf("%v: the flags moved the network", c)
		}
	}
}

// TestTheSmallestUniversalShapesArePlain: up to two lines a side the network is
// one splitter, which is already exact, so the universal part lays exactly
// what the ordinary one does.
func TestTheSmallestUniversalShapesArePlain(t *testing.T) {
	for n := 1; n <= 2; n++ {
		for m := 1; m <= 2; m++ {
			got, _ := univBuild(t, edges(n, m), 10, 20)
			want, _, _ := Build(nil, edges(n, m), 10, 20)
			if opsDigest(got) != opsDigest(want) {
				t.Fatalf("%d->%d: the universal part lays a different network", n, m)
			}
		}
	}
}

// TestUniversalDelayLinesHoldEveryGrowingEdit is
// TestDelayLinesHoldEveryGrowingEdit over the universal shapes: every edit
// that adds a port or turns one around, between two shapes the part builds,
// leaves the successor free rows for the whole difference in tiles. The kind
// never changes in a recompile (a universal part never joins another kind), so
// these are all the edits there are.
func TestUniversalDelayLinesHoldEveryGrowingEdit(t *testing.T) {
	type shape struct{ n, m int }
	tiles := map[shape]int{}
	room := map[shape]int{}
	for n := 1; n <= UniversalMaxSide; n++ {
		for m := 1; m <= UniversalMaxSide; m++ {
			ops, pt := univBuild(t, edges(n, m), 0, 0)
			c := len(ops)
			for i := range ops {
				if ops[i].Proto == ProtoSplitter {
					c++
				}
			}
			tiles[shape{n, m}] = c
			room[shape{n, m}] = DelayRoom(pt) * SlotWidth
			if _, h := extentOf(pt); DelayRoom(pt) != SlotHeight-h {
				t.Fatalf("%d->%d: room for %d lines under a network %d rows tall", n, m, DelayRoom(pt), h)
			}
		}
	}
	worst := 0.0
	var wa, wb shape
	for a, ta := range tiles {
		for _, b := range []shape{{a.n, a.m + 1}, {a.n + 1, a.m}, {a.n - 1, a.m + 1}, {a.n + 1, a.m - 1}} {
			tb, ok := tiles[b]
			if !ok || tb >= ta {
				continue
			}
			if ta-tb > room[b] {
				t.Fatalf("%d->%d to %d->%d is %d tiles smaller and its slot has %d tiles of free rows",
					a.n, a.m, b.n, b.m, ta-tb, room[b])
			}
			if f := float64(ta-tb) / float64(room[b]); f > worst {
				worst, wa, wb = f, a, b
			}
		}
	}
	// plan.go quotes this. Several edits tie for it, all of them an input of a
	// 17-input balancer with 16 outputs or fewer turned into an output: a
	// 32-line successor of a 64-line network.
	if wa.n != 17 || wb.n != 16 || wb.m != wa.m+1 || wb.m > 16 || worst < 0.54 || worst > 0.56 {
		t.Fatalf("the tightest growing edit is %v to %v at %.3f of its free rows; "+
			"plan.go says an input of a 17-input balancer turned around, at 55%%",
			wa, wb, worst)
	}
}

// TestUniversalDelayLinesStandOnFreeTiles: the rows DelayRoom hands out for a
// universal shape are under its network and inside the slot, at the sizes
// with the fewest of them.
func TestUniversalDelayLinesStandOnFreeTiles(t *testing.T) {
	const ox, oy = 100, 200
	for _, nm := range [][2]int{{3, 3}, {4, 4}, {5, 3}, {17, 9}, {32, 32}, {32, 17}, {17, 32}} {
		ops, pt := univBuild(t, edges(nm[0], nm[1]), ox, oy)
		room := DelayRoom(pt)
		ops, got := DelayLines(ops, pt, 0, SlotHeight*SlotWidth, ox, oy)
		if got != room || room == 0 {
			t.Fatalf("%v: %d lines laid, room for %d", nm, got, room)
		}
		seen := map[[2]int32]int{}
		for i, o := range ops {
			if o.Visible {
				continue
			}
			for _, tl := range tilesOf(o) {
				if j, dup := seen[tl]; dup {
					t.Fatalf("%v: ops %d and %d both want tile %v", nm, j, i, tl)
				}
				seen[tl] = i
				if tl[0] < ox || tl[0] >= ox+SlotWidth || tl[1] < oy || tl[1] >= oy+SlotHeight {
					t.Fatalf("%v: op %d at %v is outside the slot", nm, i, tl)
				}
			}
		}
	}
}

// TestUniversalBuildIsDeterministic, for TestBuildIsDeterministic's reason.
func TestUniversalBuildIsDeterministic(t *testing.T) {
	for i := 0; i < 100; i++ {
		n, m := 3, 5
		if i%2 == 1 {
			n, m = 7, 4
		}
		a, _ := univBuild(t, edges(n, m), 10, 20)
		b, _ := univBuild(t, edges(n, m), 10, 20)
		if opsDigest(a) != opsDigest(b) {
			t.Fatalf("%d->%d differs between runs", n, m)
		}
	}
}

// TestUniversalBuildDoesNotAllocateOnAReusedBuffer, for
// TestBuildDoesNotAllocateOnAReusedBuffer's reason.
func TestUniversalBuildDoesNotAllocateOnAReusedBuffer(t *testing.T) {
	for _, es := range [][]Edge{edges(8, 8), edges(3, 5), edges(12, 9), edges(32, 32)} {
		buf, pt, _ := BuildKind(nil, es, 0, 0, KindUniversal)
		base := len(buf)
		n := testing.AllocsPerRun(50, func() {
			buf, _, _ = BuildKind(buf, es, 0, 0, KindUniversal)
			buf, _ = DelayLines(buf, pt, 0, 3*DelayRowBelts+7, 0, 0)
			buf = UndoDelayLines(buf, base)
		})
		if n != 0 {
			t.Fatalf("%d->%d allocates %g times per call on a warm buffer", pt.N, pt.M, n)
		}
	}
}

// TestUniversalEntityCount records what the part costs against the ordinary
// one. Over every shape the universal network is built for, it is 0.87 times
// the ordinary entities at the least (18->17, where the ordinary network is the
// priority construction's three butterflies) and 2.03 times at the most (1->4,
// the smallest butterfly doubled and every output a splitter).
func TestUniversalEntityCount(t *testing.T) {
	for _, c := range []struct{ n, m, univ, plain int }{
		{4, 4, 80, 44},
		{8, 8, 200, 128},
		{32, 32, 1120, 832},
		{3, 5, 185, 116},
		{8, 7, 198, 194},
		{12, 9, 462, 498},
		{1, 4, 71, 35},
		{18, 17, 1076, 1234},
	} {
		u, _ := univBuild(t, edges(c.n, c.m), 0, 0)
		p, _, _ := Build(nil, edges(c.n, c.m), 0, 0)
		if len(u) != c.univ || len(p) != c.plain {
			t.Errorf("%d->%d is %d entities universal and %d ordinary; the record is %d and %d",
				c.n, c.m, len(u), len(p), c.univ, c.plain)
		}
	}
}
