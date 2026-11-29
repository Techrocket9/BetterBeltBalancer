package plan

import (
	"math"
	"testing"
)

// Delay lines: room added to a network without changing it. plan.go's "Delay
// lines" block is the reason; these hold the splice.

// delayShapes are a plain shape of each line count, a shape spreads builds, a
// priority shape, the tallest thing that fits, and the 64-line network, which
// has the fewest free rows of any.
func delayShapes() [][]Edge {
	return [][]Edge{
		edges(1, 1), edges(2, 2), edges(3, 3), edges(4, 4), edges(3, 5),
		edges(8, 8), edges(16, 16), edges(32, 32), edges(64, 64), edges(33, 17),
		edges(3, 2), edges(6, 4), edges(8, 7), edges(32, 31),
		prioEdges(4, 4, 1), prioEdges(8, 8, 3), prioEdges(32, 32, 7),
	}
}

// A delay line as the tests read it back out of the ops: where its head and
// tail are and how many belts stand between them.
type delayLine struct{ head, tail, belts int }

// delayLinesOf parses ops[base:], which must be nothing but delay lines: a
// head (an output end), belts, a tail (an input end), repeated.
func delayLinesOf(t *testing.T, ops []Op, base int) []delayLine {
	t.Helper()
	var out []delayLine
	for i := base; i < len(ops); {
		if ops[i].Proto != ProtoLinkedBelt || ops[i].Link != LinkOutput {
			t.Fatalf("op %d should be a delay line's head and is %+v", i, ops[i])
		}
		l := delayLine{head: i}
		for i++; i < len(ops) && ops[i].Proto == ProtoBelt; i++ {
			l.belts++
		}
		if i >= len(ops) || ops[i].Proto != ProtoLinkedBelt || ops[i].Link != LinkInput {
			t.Fatalf("the delay line at op %d has no tail", l.head)
		}
		l.tail = i
		i++
		if l.belts < 1 || l.belts > DelayRowBelts {
			t.Fatalf("the delay line at op %d carries %d belts", l.head, l.belts)
		}
		out = append(out, l)
	}
	return out
}

// TestDelayLinesStandOnFreeTilesInsideTheSlot. A delay line that shared a tile
// with the network would be a create_entity that returns nil, and one outside
// the slot would survive its own teardown.
func TestDelayLinesStandOnFreeTilesInsideTheSlot(t *testing.T) {
	const ox, oy = 100, 200
	for _, es := range delayShapes() {
		ops, pt, ok := Build(nil, es, ox, oy)
		if !ok {
			t.Fatalf("%d->%d q=%d refused", pt.N, pt.M, pt.QOut)
		}
		base := len(ops)
		room := DelayRoom(pt)
		if _, h := extentOf(pt); room != SlotHeight-h {
			t.Fatalf("%d->%d q=%d: room for %d lines under a network %d rows tall",
				pt.N, pt.M, pt.QOut, room, h)
		}
		// A short line first, then more belts than there is room for, so that
		// the second call starts from `have` and stops at the slot's last row.
		ops, a := DelayLines(ops, pt, 0, 5, ox, oy)
		ops, b := DelayLines(ops, pt, a, SlotHeight*SlotWidth, ox, oy)
		if a != 1 || a+b != room {
			t.Fatalf("%d->%d q=%d: %d and %d lines laid, room for %d", pt.N,
				pt.M, pt.QOut, a, b, room)
		}
		lines := delayLinesOf(t, ops, base)
		if len(lines) != room || lines[0].belts != 5 {
			t.Fatalf("%d->%d q=%d: %d lines, the first of %d belts; asked for "+
				"5 belts and then the rest of the room", pt.N, pt.M, pt.QOut,
				len(lines), lines[0].belts)
		}
		for _, l := range lines[1:] {
			if l.belts != DelayRowBelts {
				t.Fatalf("%d->%d q=%d: a line of %d belts where a full row was "+
					"asked for", pt.N, pt.M, pt.QOut, l.belts)
			}
		}
		seen := map[[2]int32]int{}
		for i, o := range ops {
			if o.Visible {
				continue
			}
			for _, tl := range tilesOf(o) {
				if j, dup := seen[tl]; dup {
					t.Fatalf("%d->%d q=%d: ops %d and %d both want tile %v",
						pt.N, pt.M, pt.QOut, j, i, tl)
				}
				seen[tl] = i
				if tl[0] < ox || tl[0] >= ox+SlotWidth || tl[1] < oy || tl[1] >= oy+SlotHeight {
					t.Fatalf("%d->%d q=%d: op %d at %v is outside the slot",
						pt.N, pt.M, pt.QOut, i, tl)
				}
			}
		}
	}
}

// TestDelayLinesAreInSeriesInFrontOfTheInputs is the splice: every input end
// still has exactly one partner and every output end is exactly one input
// end's, the visible input now reaches its old partner through its lines and
// nothing else, and line j stands in front of input j mod N.
func TestDelayLinesAreInSeriesInFrontOfTheInputs(t *testing.T) {
	for _, es := range delayShapes() {
		ops, pt, _ := Build(nil, es, 0, 0)
		base := len(ops)
		var vis, was []int32
		for i, o := range ops {
			if o.Visible && o.Link == LinkInput {
				vis = append(vis, int32(i))
				was = append(was, o.Pair)
			}
		}
		lines := 2*pt.N + 1
		if r := DelayRoom(pt); lines > r {
			lines = r
		}
		// Full rows and then three belts, so the last line is a short one.
		ops, got := DelayLines(ops, pt, 0, (lines-1)*DelayRowBelts+3, 0, 0)
		if got != lines {
			t.Fatalf("%d->%d q=%d: asked for %d lines and got %d", pt.N, pt.M,
				pt.QOut, lines, got)
		}
		parsed := delayLinesOf(t, ops, base)
		lineAt := map[int32]int{}
		for j, l := range parsed {
			lineAt[int32(l.head)] = j
		}
		partner := map[int32]int{}
		for i, o := range ops {
			switch o.Link {
			case LinkInput:
				if o.Pair < 0 || ops[o.Pair].Link != LinkOutput {
					t.Fatalf("%d->%d q=%d: op %d is an input end with no output "+
						"end to pair with", pt.N, pt.M, pt.QOut, i)
				}
				partner[o.Pair]++
			case LinkOutput:
				if o.Pair >= 0 {
					t.Fatalf("%d->%d q=%d: op %d is an output end carrying a Pair",
						pt.N, pt.M, pt.QOut, i)
				}
			}
		}
		for idx, n := range partner {
			if n != 1 {
				t.Fatalf("%d->%d q=%d: op %d is the partner of %d input ends",
					pt.N, pt.M, pt.QOut, idx, n)
			}
		}
		// Follow each visible input through its lines to where it used to go.
		for k, vi := range vis {
			at, hops := ops[vi].Pair, 0
			for int(at) >= base {
				line, ok := lineAt[at]
				if !ok {
					t.Fatalf("%d->%d q=%d: input %d reaches op %d, which is not "+
						"the head of a line", pt.N, pt.M, pt.QOut, k, at)
				}
				if line%pt.N != k {
					t.Fatalf("%d->%d q=%d: line %d stands in front of input %d",
						pt.N, pt.M, pt.QOut, line, k)
				}
				at = ops[parsed[line].tail].Pair
				hops++
			}
			if at != was[k] {
				t.Fatalf("%d->%d q=%d: input %d ends at op %d and used to pair "+
					"with %d", pt.N, pt.M, pt.QOut, k, at, was[k])
			}
			want := lines / pt.N
			if k < lines%pt.N {
				want++
			}
			if hops != want {
				t.Fatalf("%d->%d q=%d: input %d runs through %d lines, want %d",
					pt.N, pt.M, pt.QOut, k, hops, want)
			}
		}
	}
}

// TestUndoDelayLinesPutsBuildsOpsBack, to the byte, from any batch boundary:
// an executor that could not create a batch must be left holding the network
// it had.
func TestUndoDelayLinesPutsBuildsOpsBack(t *testing.T) {
	for _, es := range delayShapes() {
		ops, pt, _ := Build(nil, es, 7, 9)
		want := opsDigest(ops)
		base := len(ops)
		if DelayRoom(pt) < 3 {
			continue
		}
		ops, _ = DelayLines(ops, pt, 0, 3, 7, 9)
		mid := opsDigest(ops)
		midLen := len(ops)
		ops, _ = DelayLines(ops, pt, 1, 2*pt.N*DelayRowBelts+1, 7, 9)
		ops = UndoDelayLines(ops, midLen)
		if opsDigest(ops) != mid {
			t.Fatalf("%d->%d q=%d: undoing the second batch did not restore the "+
				"first", pt.N, pt.M, pt.QOut)
		}
		ops = UndoDelayLines(ops, base)
		if opsDigest(ops) != want {
			t.Fatalf("%d->%d q=%d: undoing every delay line did not restore "+
				"Build's ops", pt.N, pt.M, pt.QOut)
		}
	}
}

// TestDelayLinesChangeNoFlow. A delay line is belt in series, so the flow
// model must give the network with them the answer it gives the network
// without: every output's delivery and every input's intake, at a partial
// load, saturated, and with an output blocked.
func TestDelayLinesChangeNoFlow(t *testing.T) {
	for _, es := range [][]Edge{edges(3, 3), edges(4, 4), edges(3, 5), edges(8, 8),
		edges(3, 2), edges(6, 4), edges(8, 7), prioEdges(4, 4, 1), prioEdges(8, 8, 3)} {
		ops, pt, _ := Build(nil, es, 0, 0)
		bare := append([]Op(nil), ops...)
		ops, _ = DelayLines(ops, pt, 0, 2*pt.N*DelayRowBelts+1, 0, 0)
		blocked := freeOutputs(pt.M)
		blocked[pt.M-1] = 0
		for _, c := range []struct {
			in, out []float64
		}{
			{evenInputs(pt.N, 0.3), freeOutputs(pt.M)},
			{evenInputs(pt.N, 1), freeOutputs(pt.M)},
			{evenInputs(pt.N, 0.6), blocked},
		} {
			d0, t0, ok0 := Simulate(bare, c.in, c.out)
			d1, t1, ok1 := Simulate(ops, c.in, c.out)
			if !ok0 || !ok1 {
				t.Fatalf("%d->%d q=%d in %v: no convergence (%v, %v)", pt.N,
					pt.M, pt.QOut, c.in, ok0, ok1)
			}
			for j := range d0 {
				if math.Abs(d0[j]-d1[j]) > 1e-9 {
					t.Fatalf("%d->%d q=%d in %v: delivers %v bare and %v with "+
						"delay lines", pt.N, pt.M, pt.QOut, c.in, d0, d1)
				}
			}
			for i := range t0 {
				if math.Abs(t0[i]-t1[i]) > 1e-9 {
					t.Fatalf("%d->%d q=%d in %v: takes %v bare and %v with delay "+
						"lines", pt.N, pt.M, pt.QOut, c.in, t0, t1)
				}
			}
		}
	}
}

// TestDelayLinesHoldEveryGrowingEdit is the claim the guest rests on: whenever
// an edit adds a port, turns one around or moves a priority flag, the rows
// under the new network hold the whole difference in tiles from the old one, so
// even a predecessor that was full to the last position leaves nothing over.
// Every shape to 64x64 with every count of priority outputs that fits, and the
// six such edits of each.
//
// It also names the edit the lines exist for, so that the reason is not lost
// if the shapes move: 8->7 to 8->8 really is a smaller network.
func TestDelayLinesHoldEveryGrowingEdit(t *testing.T) {
	type shape struct{ n, m, q int }
	tiles := map[shape]int{}
	room := map[shape]int{}
	for n := 1; n <= MaxPorts; n++ {
		for m := 1; m <= MaxPorts; m++ {
			for q := 0; q < m; q++ {
				ops, pt, ok := Build(nil, prioEdges(n, m, q), 0, 0)
				if !ok {
					break // a priority shape past the slot: refused, not built
				}
				c := 0
				for i := range ops {
					c++
					if ops[i].Proto == ProtoSplitter {
						c++
					}
				}
				tiles[shape{n, m, q}] = c
				room[shape{n, m, q}] = DelayRoom(pt) * SlotWidth
			}
		}
	}
	worst := 0.0
	var wa, wb shape
	for a, ta := range tiles {
		for _, b := range []shape{
			{a.n, a.m + 1, a.q}, {a.n + 1, a.m, a.q}, // a port added
			{a.n - 1, a.m + 1, a.q}, {a.n + 1, a.m - 1, a.q}, // one turned around
			{a.n, a.m, a.q + 1}, {a.n, a.m, a.q - 1}, // a flag moved
		} {
			tb, ok := tiles[b]
			if !ok || tb >= ta {
				continue
			}
			if ta-tb > room[b] {
				t.Fatalf("%d->%d q=%d to %d->%d q=%d is %d tiles smaller and its "+
					"slot has %d tiles of free rows", a.n, a.m, a.q, b.n, b.m, b.q,
					ta-tb, room[b])
			}
			if f := float64(ta-tb) / float64(room[b]); f > worst {
				worst, wa, wb = f, a, b
			}
		}
	}
	// plan.go quotes this. Several edits tie for it, all of them an output of
	// a 32-input balancer turned into its thirty-third input: a 64-line
	// successor, which has eight free rows where a 32-line one has forty.
	if wa.n != 32 || wb.n != 33 || wb.m != wa.m-1 || worst < 0.88 || worst > 0.89 {
		t.Fatalf("the tightest growing edit is %d->%d q=%d to %d->%d q=%d at %.3f "+
			"of its free rows; plan.go says an output of a 32-input balancer "+
			"turned around, at 88%%", wa.n, wa.m, wa.q, wb.n, wb.m, wb.q, worst)
	}
	if tiles[shape{8, 8, 0}] >= tiles[shape{8, 7, 0}] {
		t.Fatal("8->8 is no smaller than 8->7; if no growing edit shrinks a " +
			"network any more, the delay lines have nothing left to do")
	}
}

// TestDelayBeltsIsAFixedPoint. The belts DelayBelts asks for hold the leftover
// with their linked ends counted, one belt fewer would not, and a line that
// then fills to the brim asks for exactly the same belts again. Without the
// last of those a backed-up balancer's delay lines grow a belt at every
// recompile, which is what the first cut did.
func TestDelayBeltsIsAFixedPoint(t *testing.T) {
	for lanes := 1; lanes <= 2; lanes++ {
		per := 4 * lanes
		// Written out again rather than called: eight a belt and eight a line
		// is the engine's measurement (DelayBelts' header), and a test that
		// asked plan.go for it would agree with any number put there.
		holds := func(b int) int {
			return per*b + per*((b+DelayRowBelts-1)/DelayRowBelts)
		}
		for want := 1; want <= 20000; want++ {
			b := DelayBelts(want, lanes)
			if b < 1 || holds(b) < want {
				t.Fatalf("lanes=%d: %d belts hold %d positions, asked to hold %d",
					lanes, b, holds(b), want)
			}
			if b > 1 && holds(b-1) >= want {
				t.Fatalf("lanes=%d: %d positions fit on %d belts and DelayBelts "+
					"asked for %d", lanes, want, b-1, b)
			}
			if again := DelayBelts(holds(b), lanes); again != b {
				t.Fatalf("lanes=%d: %d belts filled to the brim (%d positions) "+
					"come back as %d belts", lanes, b, holds(b), again)
			}
		}
		if DelayBelts(0, lanes) != 0 || DelayBelts(-3, lanes) != 0 {
			t.Fatalf("lanes=%d: nothing left over is no belts", lanes)
		}
	}
	// The numbers the suites see: one item is one belt, 69 are eight belts (a
	// line of ten entities), 248 are exactly one full row, and 256 are a row
	// and one belt more.
	for _, c := range [][2]int{{1, 1}, {16, 1}, {17, 2}, {46, 5}, {69, 8},
		{248, 30}, {249, 31}, {256, 31}} {
		if got := DelayBelts(c[0], 2); got != c[1] {
			t.Fatalf("%d positions want %d belts, DelayBelts says %d", c[0], c[1], got)
		}
	}
}

// TestDelayLinesDoNotAllocateOnAReusedBuffer, for Build's reason: the guest
// calls this inside a compile and an allocation per compile is permanent
// under -gc=leaking.
func TestDelayLinesDoNotAllocateOnAReusedBuffer(t *testing.T) {
	es := edges(8, 8)
	buf, pt, _ := Build(nil, es, 0, 0)
	base := len(buf)
	buf, _ = DelayLines(buf, pt, 0, 3*DelayRowBelts+7, 0, 0)
	n := testing.AllocsPerRun(100, func() {
		buf, _, _ = Build(buf, es, 0, 0)
		buf, _ = DelayLines(buf, pt, 0, 3*DelayRowBelts+7, 0, 0)
		buf = UndoDelayLines(buf, base)
	})
	if n != 0 {
		t.Fatalf("delay lines allocate %g times per call on a warm buffer", n)
	}
}
