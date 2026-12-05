// Command bbb-univ-test builds UNIVERSAL balancers beside ordinary ones and
// counts what every input gives and every output takes.
//
// THE FEED AND THE SINK ARE THE OBSERVER'S OWN, every tick. A fed input's first
// belt tile gets one item inserted at the back of each lane whenever there is
// room, which saturates it and counts exactly what the balancer drew; an open
// output's last tile is counted and cleared, which is a sink that never backs
// up and counts exactly what it delivered. A SLOW output is cleared every 32nd
// tick only (a tile holds eight items, so about 15 items/s); a BLOCKED one is
// never cleared and backs up into the balancer. Counts are reported every 600
// ticks, per rig, per port.
//
// Two ordinary controls stand beside the universal rigs they mirror, because a
// universal rig that came out even means something only next to the ordinary
// one that does not.
//
//	ublk / oblk    4->4, one input fed, the third output blocked: GennP's
//	               report. Universal: the three open outputs a third each.
//	uidle / oidle  4->2, three inputs fed and one idle, outputs the bottleneck:
//	               universal draws the three alike.
//	uslow / oslow  2->3, both fed, the middle output slow: universal gives the
//	               two fast outputs equal shares and the slow one what it takes.
//	unm            6->4, all fed: inputs drawn alike, outputs full.
//	unmb           6->4, all fed, the second output blocked: the other three
//	               full and the inputs drawn alike. More inputs than outputs is
//	               built as 6->6 with two outputs blocked for good, so this is
//	               three blocked outputs in one network. It has no ordinary
//	               control: an ordinary 6->4 with that output blocked draws its
//	               six inputs alike too (measured 2026-12-03, 225 each).
//	udraw          3->4, all fed, the second and fourth outputs blocked: fewer
//	               inputs than outputs under back-pressure, so each input's
//	               first splitter shares with a return from a different
//	               output. The two open outputs full, the inputs drawn alike.
//	ujam           5->3 with every output blocked, so the network fills. At
//	               tick 2400 its idle fifth input is turned round into an
//	               output (the belt destroyed and a west belt laid): a 4->4,
//	               whose network is less than half the size, so what it cannot
//	               take back stands on delay lines. Nothing may reach the ground.
//	uadj / uladj / uuadj
//	               a universal part beside an ordinary / a lane-keeping / a
//	               universal part, a belt into the first and out of the second.
//	               Only the last is one balancer.
//	ufrep          an ordinary 1->1 whose two parts are script-fast-replaced
//	               with universal parts at tick 600 and back at 1800.
//	uprio / oprio  the remote priority call on a universal part (refused) and,
//	               as its control, on an ordinary one (accepted).
//	uover          a universal column of 32 inputs (the top one fed) and one
//	               output; at tick 600 a 33rd input belt is laid on its edgeless
//	               part. Refused, and the balancer keeps running.
//	umerge         two universal columns of 17 inputs (the top one fed) and one
//	               output each, and at tick 900 a part laid between them: a
//	               merge into 34 inputs, refused before either network comes
//	               down. umergeA and umergeB report the two columns.
//	uup            umerge again, bridged and refused inside on_init, so the
//	               save is UPGRADED with the refused merge's two networks
//	               standing; at tick 2700 the bridge is destroyed and the two
//	               columns are two balancers again. umergeC and umergeD report
//	               the two columns.
//	ufm            two universal 17->1 columns of two forces on adjacent
//	               rows; the same merge_forces makes them one cluster of 34->2,
//	               which is refused before either network comes down.
//	               umergeE and umergeF report the two columns.
//	ufor           two universal 1->1s on adjacent tiles of two forces, iron
//	               into one and copper into the other; merge_forces at tick 1800
//	               makes them one balancer, so both sinks then get both.
//
// Items on the ground are counted at the end in three bands: ujam's, ufrep's
// and everywhere else. ufrep's swaps are a script's fast replace, which raises
// no event for the part it replaces, so the network that loses its last part
// spills what it held; a player's replace is a mine first and fills the
// player's pocket instead.
//
// The benchmark phase loads the save as an UPGRADE (`bump_build`), so the
// rebuild-from-world has to find the universal parts by name and adopt their
// networks. It ASSERTS NOTHING. test/assert-univ.py decides.
package main

import (
	"github.com/Techrocket9/BetterBeltBalancer/guest/go/fkapi"
	"github.com/Techrocket9/BetterBeltBalancer/guest/go/obs/harness"
	"github.com/Techrocket9/fklua/guest/go/fk"
)

const (
	part     = "bbb-balancer-part"
	lanePart = "bbb-lane-balancer-part"
	univPart = "bbb-universal-balancer-part"
	belt     = "express-transport-belt"
	iron     = "iron-plate"
	copper   = "copper-plate"
	other    = "bbb-univ-other"
	surfName = "bbb-univ"

	modName    = "better-belt-balancer"
	prioMethod = "set-part-priority"

	window   = 600
	slowEach = 32
	turnAt   = 2400
	overAt   = 600
	mergeAt  = 900
	forceAt  = 1800
	splitAt  = 2700
	endTick  = 4800
)

var out = harness.Line{Tag: "[BBB-UNIV] "}

var north, east, south, west uint32

// rig is one balancer and its ports. ins and outs are one byte per row from
// the top: an input is 'F' (fed) or '-' (an idle belt) or ' ' (none), an
// output 'O' (open), 'S' (slow), 'X' (blocked) or ' ' (none).
type rig struct {
	Name, Part string
	Y          int
	Ins, Outs  string
	Item       string

	inE, outE  []fkapi.Object
	outKind    []byte
	inN, outN  []int64
	outI, outC []int64 // ufor: iron and copper per output, this window
	// Apart counts what reaches the output as iron and copper separately,
	// over the whole run (uup, whose two columns carry one item each).
	Apart       bool
	iron, copp  int64
	inAll       []int64
	outAll      []int64
	inRow, oRow []int
}

var rigs []*rig

// The rigs, top to bottom. Each band is far enough from the next that no
// rig's belts stand in another's two-tile neighbour gate.
var (
	ublk  = &rig{Name: "ublk", Part: univPart, Ins: "F---", Outs: "OOXO"}
	oblk  = &rig{Name: "oblk", Part: part, Ins: "F---", Outs: "OOXO"}
	uidle = &rig{Name: "uidle", Part: univPart, Ins: "FFF-", Outs: "OO  "}
	oidle = &rig{Name: "oidle", Part: part, Ins: "FFF-", Outs: "OO  "}
	uslow = &rig{Name: "uslow", Part: univPart, Ins: "FF ", Outs: "OSO"}
	oslow = &rig{Name: "oslow", Part: part, Ins: "FF ", Outs: "OSO"}
	unm   = &rig{Name: "unm", Part: univPart, Ins: "FFFFFF", Outs: "OOOO  "}
	unmb  = &rig{Name: "unmb", Part: univPart, Ins: "FFFFFF", Outs: "OXOO  "}
	udraw = &rig{Name: "udraw", Part: univPart, Ins: "FFF ", Outs: "OXOX"}
	ujam  = &rig{Name: "ujam", Part: univPart, Ins: "F----", Outs: "XXX  "}
	ufrep = &rig{Name: "ufrep", Part: part, Ins: "F", Outs: "O"}
	uprio = &rig{Name: "uprio", Part: univPart, Ins: "F", Outs: "O"}
	oprio = &rig{Name: "oprio", Part: part, Ins: "F", Outs: "O"}

	// Built by hand below, then counted like the rest: only the fed input
	// and the output are listed.
	uover   = &rig{Name: "uover", Part: univPart}
	umergeA = &rig{Name: "umergeA", Part: univPart}
	umergeB = &rig{Name: "umergeB", Part: univPart}
	umergeC = &rig{Name: "umergeC", Part: univPart}
	umergeD = &rig{Name: "umergeD", Part: univPart}
	umergeE = &rig{Name: "umergeE", Part: univPart}
	umergeF = &rig{Name: "umergeF", Part: univPart}
	ufref   = &rig{Name: "ufref", Part: univPart}
)

// The rigs built by hand rather than as a two-wide block.
var (
	adjY   [3]int
	adjOut [3]fkapi.Object
	adjN   [3]int64
	overY  int
	mergeY int
	upY    int
	forY   int
	refY   int
	forIn  [2]fkapi.Object
	forOut [2]fkapi.Object
	// forN[before/after][sink][iron/copper]
	forN [2][2][2]int64
	rows int
)

var ironStack, copperStack fkapi.Value

func init() {
	fkapi.Subscribe(fkapi.EventOnTick)
	north = fkapi.DefinesDirectionNorth()
	east = fkapi.DefinesDirectionEast()
	south = fkapi.DefinesDirectionSouth()
	west = fkapi.DefinesDirectionWest()
}

func stackOf(item string) fkapi.Value {
	return fkapi.OfMap(
		fkapi.KeyValue{Key: fkapi.OfString("name"), Val: fkapi.OfString(item)},
		fkapi.KeyValue{Key: fkapi.OfString("count"), Val: fkapi.OfNumber(1)},
	)
}

// ---------------------------------------------------------------------------
// pieces
// ---------------------------------------------------------------------------

func surf() fkapi.LuaSurface { return harness.Surface(surfName) }

func put(s fkapi.LuaSurface, name string, x, y int, dir *uint32) fkapi.Object {
	return harness.Place(s, harness.Piece{Name: name, X: x, Y: y, Dir: dir, Raise: true})
}

func forcePut(s fkapi.LuaSurface, name string, x, y int, dir *uint32, force string) fkapi.Object {
	return harness.Place(s, harness.Piece{Name: name, X: x, Y: y, Dir: dir, Force: force, Raise: true})
}

// feedIn is an input belt into the part whose west face is at (0, y): three
// tiles when fed, the first of them returned retained; one tile when idle.
func feedIn(s fkapi.LuaSurface, y int, fed bool) fkapi.Object {
	if !fed {
		put(s, belt, -1, y, &east)
		return fkapi.Object{}
	}
	first := put(s, belt, -3, y, &east)
	put(s, belt, -2, y, &east)
	put(s, belt, -1, y, &east)
	return first.Retain()
}

// drainOut is an output belt leaving the part whose east face is at (x-1, y):
// three tiles, the last of them returned retained.
func drainOut(s fkapi.LuaSurface, x, y int) fkapi.Object {
	put(s, belt, x, y, &east)
	put(s, belt, x+1, y, &east)
	return put(s, belt, x+2, y, &east).Retain()
}

// block2 builds a rig as a two-wide block of parts: inputs on the west face of
// the west column, outputs on the east face of the east column, one belt a
// part (Factorio 2.1's rule).
func block2(s fkapi.LuaSurface, r *rig, y int) int {
	r.Y = y
	n := len(r.Ins)
	if len(r.Outs) > n {
		n = len(r.Outs)
	}
	for dy := 0; dy < n; dy++ {
		put(s, r.Part, 0, y+dy, nil)
		put(s, r.Part, 1, y+dy, nil)
	}
	for i := 0; i < len(r.Ins); i++ {
		switch r.Ins[i] {
		case 'F', '-':
			r.inE = append(r.inE, feedIn(s, y+i, r.Ins[i] == 'F'))
			r.inRow = append(r.inRow, i)
		}
	}
	for i := 0; i < len(r.Outs); i++ {
		if r.Outs[i] == ' ' {
			continue
		}
		r.outE = append(r.outE, drainOut(s, 2, y+i))
		r.outKind = append(r.outKind, r.Outs[i])
		r.oRow = append(r.oRow, i)
	}
	r.inN = make([]int64, len(r.inE))
	r.inAll = make([]int64, len(r.inE))
	r.outN = make([]int64, len(r.outE))
	r.outAll = make([]int64, len(r.outE))
	if r.Item == "" {
		r.Item = iron
	}
	rigs = append(rigs, r)
	return y + n + 6
}

// hand lists a hand-built rig's one fed input and one open output, so it is
// fed, drained and reported like the blocks.
func hand(r *rig, y int, in, o fkapi.Object) {
	r.Y = y
	r.inE, r.inRow = []fkapi.Object{in}, []int{0}
	r.outE, r.outKind, r.oRow = []fkapi.Object{o}, []byte{'O'}, []int{0}
	r.inN, r.inAll = make([]int64, 1), make([]int64, 1)
	r.outN, r.outAll = make([]int64, 1), make([]int64, 1)
	r.Item = iron
	rigs = append(rigs, r)
}

// ---------------------------------------------------------------------------
// the feed and the sink
// ---------------------------------------------------------------------------

// feed puts one item at the back of each lane of a fed input's first tile,
// where there is room, and returns how many went in.
func feed(o fkapi.Object, stack fkapi.Value) int64 {
	if o == (fkapi.Object{}) {
		return 0
	}
	e := fkapi.LuaEntity{Object: o}
	n := int64(0)
	for i := uint32(1); i <= 2; i++ {
		l, err := e.GetTransportLine(i)
		if err != nil {
			continue
		}
		if ok, err := (fkapi.LuaTransportLine{Object: l}).InsertAtBack(stack, nil); err == nil && ok {
			n++
		}
	}
	return n
}

// drain counts and clears an output's last tile. With `items` it also counts
// iron and copper apart.
func drain(o fkapi.Object, items bool) (all, ir, cu int64) {
	e := fkapi.LuaEntity{Object: o}
	for i := uint32(1); i <= 2; i++ {
		l, err := e.GetTransportLine(i)
		if err != nil {
			continue
		}
		line := fkapi.LuaTransportLine{Object: l}
		c, err := line.GetItemCount(nil)
		if err != nil || c == 0 {
			continue
		}
		all += int64(c)
		if items {
			if v, err := line.GetItemCount(&ironName); err == nil {
				ir += int64(v)
			}
			if v, err := line.GetItemCount(&copperName); err == nil {
				cu += int64(v)
			}
		}
		_ = line.Clear()
	}
	return all, ir, cu
}

var ironName, copperName fkapi.Value

func step(tick uint64) {
	for _, r := range rigs {
		stack := ironStack
		if r.Item == copper {
			stack = copperStack
		}
		for i, o := range r.inE {
			n := feed(o, stack)
			r.inN[i] += n
			r.inAll[i] += n
		}
		for i, o := range r.outE {
			switch r.outKind[i] {
			case 'X':
				continue
			case 'S':
				if tick%slowEach != 0 {
					continue
				}
			}
			n, ir, cu := drain(o, r.Apart)
			r.outN[i] += n
			r.outAll[i] += n
			r.iron += ir
			r.copp += cu
		}
	}
	for i := range adjOut {
		feed(adjIn[i], ironStack)
		n, _, _ := drain(adjOut[i], false)
		adjN[i] += n
	}
	feed(forIn[0], ironStack)
	feed(forIn[1], copperStack)
	for i := range forOut {
		_, ir, cu := drain(forOut[i], true)
		ph := phase(tick, forceAt)
		forN[ph][i][0] += ir
		forN[ph][i][1] += cu
	}
}

var adjIn [3]fkapi.Object

// phase is 0 before a gesture's tick and 1 from it on.
func phase(tick, at uint64) int {
	if tick < at {
		return 0
	}
	return 1
}

func report(tick uint64) {
	w := tick / window
	for _, r := range rigs {
		out.Open("rate rig=").S(r.Name).S(" w=").U(w).S(" in=")
		for i, n := range r.inN {
			if i > 0 {
				out.S(",")
			}
			out.I(n)
			r.inN[i] = 0
		}
		out.S(" out=")
		for i, n := range r.outN {
			if i > 0 {
				out.S(",")
			}
			out.I(n)
			r.outN[i] = 0
		}
		out.End()
	}
}

func reportEnd() {
	for i, name := range [3]string{"uadj", "uladj", "uuadj"} {
		out.Open("adj rig=").S(name).S(" delivered=").I(adjN[i]).End()
	}
	for ph := 0; ph < 2; ph++ {
		for i := 0; i < 2; i++ {
			out.Open("forces phase=").I(int64(ph)).S(" sink=").I(int64(i)).
				S(" iron=").I(forN[ph][i][0]).S(" copper=").I(forN[ph][i][1]).End()
		}
	}
	s := surf()
	jam := groundIn(s, ujam.Y-3, ujam.Y+5+3)
	frep := groundIn(s, ufrep.Y-3, ufrep.Y+1+3)
	all := groundIn(s, -20, rows+20)
	out.Open("ground band=ujam items=").I(jam).End()
	out.Open("ground band=ufrep items=").I(frep).End()
	out.Open("ground band=rest items=").I(all - jam - frep).End()
}

// groundIn counts the items lying on the ground in rows [y0, y1).
func groundIn(s fkapi.LuaSurface, y0, y1 int) int64 {
	n := int64(0)
	for _, o := range harness.EntitiesInOfType(s, harness.Box(-40, float64(y0), 40, float64(y1)), "item-entity") {
		if _, c, ok := harness.GroundStack(o); ok {
			n += c
		}
	}
	return n
}

// ---------------------------------------------------------------------------
// the scheduled gestures
// ---------------------------------------------------------------------------

func setPrio(tag string, x, y int) {
	s := surf()
	idx, err := s.Index()
	if err != nil {
		harness.Fatal("reading the surface index", "for "+tag)
		return
	}
	v, st := fkapi.RemoteCall(modName, prioMethod,
		fkapi.OfNumber(float64(idx)), fkapi.OfNumber(float64(x)), fkapi.OfNumber(float64(y)),
		fkapi.OfBool(true))
	ok := st == fkapi.StatusOK && v.Tag == fkapi.TagBool && v.Bool
	out.Open("flag rig=").S(tag).S(" accepted=").B(ok).End()
}

// turn turns ujam's idle fifth input round: the belt is destroyed and a west
// belt three tiles long laid in its row, the last tile an open sink.
func turn() {
	s := surf()
	y := ujam.Y + 4
	if !harness.KillAt(s, -1, y, belt, "") {
		harness.Fatal("finding ujam's fifth input", fk.LastError())
	}
	put(s, belt, -1, y, &west)
	put(s, belt, -2, y, &west)
	last := put(s, belt, -3, y, &west).Retain()
	ujam.outE = append(ujam.outE, last)
	ujam.outKind = append(ujam.outKind, 'O')
	ujam.outN = append(ujam.outN, 0)
	ujam.outAll = append(ujam.outAll, 0)
	out.Open("turned rig=ujam tick=").U(harness.Tick()).End()
}

// swap fast-replaces ufrep's two parts with `name`, the way a script does it.
func swap(name string) {
	s := surf()
	for x := 0; x <= 1; x++ {
		if _, ok := harness.PlaceSoft(s, harness.Piece{Name: name, X: x, Y: ufrep.Y, FastReplace: true, Raise: true}); !ok {
			out.Open("ufrep-swap failed to=").S(name).S(" x=").I(int64(x)).End()
		}
	}
	frepReport()
}

// frepReport says what stands on ufrep's two tiles and what it has delivered.
func frepReport() {
	s := surf()
	univ, plain := 0, 0
	for x := 0; x <= 1; x++ {
		if _, ok := harness.FindOnTile(s, univPart, x, ufrep.Y); ok {
			univ++
		}
		if _, ok := harness.FindOnTile(s, part, x, ufrep.Y); ok {
			plain++
		}
	}
	out.Open("ufrep tick=").U(harness.Tick()).S(" universal=").I(int64(univ)).
		S(" ordinary=").I(int64(plain)).S(" delivered=").I(ufrep.outAll[0]).End()
}

func addOverInput() {
	put(surf(), belt, -1, overY+33, &east)
	out.Open("over-add tick=").U(harness.Tick()).S(" delivered=").I(uover.outAll[0]).End()
}

// addRefBelt lays a second belt into ufref's input part, from its north
// face: one belt a part, so the cluster is refused with its network standing.
func addRefBelt() {
	forcePut(surf(), belt, 0, refY-1, &south, other)
	out.Open("ref-add tick=").U(harness.Tick()).S(" delivered=").I(ufref.outAll[0]).End()
}

func bridge() {
	put(surf(), univPart, 0, mergeY+17, nil)
	out.Open("bridged tick=").U(harness.Tick()).S(" delivered=").I(umergeA.outAll[0]).
		S(",").I(umergeB.outAll[0]).End()
}

// unbridge destroys uup's bridge, raising the destroy, which splits the
// refused cluster back into its two columns.
func unbridge() {
	if !harness.KillAt(surf(), 0, upY+17, univPart, "") {
		harness.Fatal("finding uup's bridge", fk.LastError())
	}
	out.Open("split tick=").U(harness.Tick()).S(" delivered=").I(umergeC.outAll[0]).
		S(",").I(umergeD.outAll[0]).End()
}

func mergeForces() {
	src, okA := harness.ForceByName(other)
	dst, okB := harness.ForceByName(harness.PlayerForce)
	if okA && okB {
		if err := fkapi.Game.MergeForces(src, dst); err != nil {
			harness.Fatal("merge_forces", fk.LastError())
		}
	}
	out.Open("forces merged tick=").U(harness.Tick()).S(" ufref=").I(ufref.outAll[0]).End()
}

func totals() {
	for _, r := range rigs {
		out.Open("total rig=").S(r.Name).S(" in=")
		for i, n := range r.inAll {
			if i > 0 {
				out.S(",")
			}
			out.I(n)
		}
		out.S(" out=")
		for i, n := range r.outAll {
			if i > 0 {
				out.S(",")
			}
			out.I(n)
		}
		out.End()
		if r.Apart {
			out.Open("items rig=").S(r.Name).S(" iron=").I(r.iron).
				S(" copper=").I(r.copp).End()
		}
	}
}

func auditNow(tag string) {
	harness.Audit(surf(), -16, 0)
	out.Open("audited tag=").S(tag).End()
}

var schedule = []harness.Step{
	{Tick: 5, Do: func() { setPrio("uprio", 1, uprio.Y) }},
	{Tick: 5, Do: func() { setPrio("oprio", 1, oprio.Y) }},
	{Tick: overAt, Do: addOverInput},
	{Tick: overAt, Do: addRefBelt},
	{Tick: mergeAt, Do: bridge},
	{Tick: 600, Do: func() { swap(univPart) }},
	{Tick: 1800, Do: func() { swap(part) }},
	{Tick: turnAt, Do: turn},
	{Tick: forceAt, Do: mergeForces},
	{Tick: splitAt, Do: unbridge},
	{Tick: endTick, Do: func() { frepReport(); totals(); reportEnd() }},
	{Tick: endTick + 2, Do: func() { auditNow("final") }},
}

// ---------------------------------------------------------------------------
// the rigs
// ---------------------------------------------------------------------------

//go:wasmexport fk_on_init
func onInit() {
	ironStack, copperStack = stackOf(iron), stackOf(copper)
	ironName, copperName = fkapi.OfString(iron), fkapi.OfString(copper)

	// The surface is sized for the tallest layout below, which is computed
	// as it is laid (310 rows); 340 is above it.
	s := harness.Flat{
		Name:        surfName,
		MapWidth:    512,
		MapHeight:   512,
		ChunkCenter: fkapi.MapPosition{X: 0, Y: 160},
		ChunkRadius: 7,
		X0:          -20,
		Y0:          -12,
		X1:          20,
		Y1:          352,
		Tile:        "grass-1",
	}.Make()
	rigs = rigs[:0]

	y := 0
	for _, r := range []*rig{ublk, oblk, uidle, oidle, uslow, oslow, unm, unmb, udraw, ujam,
		ufrep, uprio, oprio} {
		y = block2(s, r, y)
	}

	// uadj, uladj, uuadj: two parts side by side, a fed belt into the west one
	// and an output from the east one.
	for i, kind := range [3]string{part, lanePart, univPart} {
		adjY[i] = y
		put(s, univPart, 0, y, nil)
		put(s, kind, 1, y, nil)
		adjIn[i] = feedIn(s, y, true)
		adjOut[i] = drainOut(s, 2, y)
		y += 4
	}
	y += 2

	// uover: a universal column of 34 parts. Rows 0..31 carry an input on
	// their west face (row 0 fed), row 32 an output on its east face, row 33
	// nothing until tick 600.
	overY = y
	for dy := 0; dy < 34; dy++ {
		put(s, univPart, 0, y+dy, nil)
	}
	hand(uover, y, feedIn(s, y, true), drainOut(s, 1, y+32))
	for dy := 1; dy < 32; dy++ {
		feedIn(s, y+dy, false)
	}
	y += 34 + 6

	// umerge: two universal 17->1s (twoColumns), bridged at tick 900. Joined
	// they would be 34->2.
	mergeY = y
	twoColumns(s, y, umergeA, umergeB)
	y += 36 + 6

	// uup: the same two columns, bridged below once they are built, with two
	// differences. D carries copper, and its column starts one row lower under
	// an EDGELESS part, so that D's first node after the upgrade has no
	// interface. The upgrade registers parts in the order a whole-surface
	// search returns them, which was measured (2026-12-04) as two rows at a
	// time down the surface, newest first within each pair; so the head is
	// placed after D's column. Before 2026-12-04 this layout was where the
	// split after the upgrade handed half of C's iron to D.
	upY = y
	column(s, y, umergeC, harness.PlayerForce)
	column(s, y+19, umergeD, harness.PlayerForce)
	put(s, univPart, 0, y+18, nil)
	umergeD.Item = copper
	umergeC.Apart, umergeD.Apart = true, true
	y += 37 + 6

	// ufm: two 17->1 columns of two forces with no gap between them; parts of
	// two forces never join, so they are two balancers until the merge.
	harness.CreateForce(other)
	column(s, y, umergeE, harness.PlayerForce)
	column(s, y+17, umergeF, other)
	y += 34 + 6

	// ufor: two universal 1->1s, one per force, on adjacent rows.
	forY = y
	for i := 0; i < 2; i++ {
		f := harness.PlayerForce
		if i == 1 {
			f = other
		}
		forcePut(s, univPart, 0, y+i, nil, f)
		forcePut(s, univPart, 1, y+i, nil, f)
		forIn[i] = forcePut(s, belt, -3, y+i, &east, f).Retain()
		forcePut(s, belt, -2, y+i, &east, f)
		forcePut(s, belt, -1, y+i, &east, f)
		forcePut(s, belt, 2, y+i, &east, f)
		forcePut(s, belt, 3, y+i, &east, f)
		forOut[i] = forcePut(s, belt, 4, y+i, &east, f).Retain()
	}
	y += 2 + 6

	// ufref: a universal 1->1 of the other force, touching nothing. At tick
	// 600 a second belt into its input part refuses it with its network
	// standing; at the force merge it must stay standing.
	refY = y
	forcePut(s, univPart, 0, y, nil, other)
	forcePut(s, univPart, 1, y, nil, other)
	refIn := forcePut(s, belt, -3, y, &east, other).Retain()
	forcePut(s, belt, -2, y, &east, other)
	forcePut(s, belt, -1, y, &east, other)
	forcePut(s, belt, 2, y, &east, other)
	forcePut(s, belt, 3, y, &east, other)
	hand(ufref, y, refIn, forcePut(s, belt, 4, y, &east, other).Retain())
	y += 1 + 6
	rows = y
	if rows > 340 {
		harness.Fatal("the layout is taller than the surface", "grow Y1 above")
	}

	auditNow("t0")
	// uup's bridge, after the audit above has built both columns: this audit
	// drains it, the merge is refused, and the save is written with the two
	// networks standing under one cluster.
	put(s, univPart, 0, upY+17, nil)
	auditNow("uup-bridged")
	out.Open("layout rows=").I(int64(rows)).End()
	out.Open("init complete").End()
}

// twoColumns is umerge's shape: two universal 17->1 columns with one empty
// row between them, which is the gap a bridge fills.
func twoColumns(s fkapi.LuaSurface, y int, a, b *rig) {
	column(s, y, a, harness.PlayerForce)
	column(s, y+18, b, harness.PlayerForce)
}

// column is one universal 17->1 of one force: 17 parts with an input on every
// west face (the top one fed), and one more part east of the bottom one
// carrying the output.
func column(s fkapi.LuaSurface, base int, r *rig, force string) {
	for dy := 0; dy < 17; dy++ {
		forcePut(s, univPart, 0, base+dy, nil, force)
	}
	forcePut(s, univPart, 1, base+16, nil, force)
	in := forcePut(s, belt, -3, base, &east, force).Retain()
	forcePut(s, belt, -2, base, &east, force)
	forcePut(s, belt, -1, base, &east, force)
	forcePut(s, belt, 2, base+16, &east, force)
	forcePut(s, belt, 3, base+16, &east, force)
	o := forcePut(s, belt, 4, base+16, &east, force).Retain()
	hand(r, base, in, o)
	for dy := 1; dy < 17; dy++ {
		forcePut(s, belt, -1, base+dy, &east, force)
	}
}

//go:wasmexport fk_on_event
func onEvent(id, ptr uint32) {
	if id != fkapi.EventOnTick {
		return
	}
	tick := fkapi.ReadOnTick(ptr).Tick
	if tick > 0 && tick <= endTick {
		step(tick)
		if tick%window == 0 {
			report(tick)
		}
	}
	harness.Run(schedule, tick)
}

func main() {}
