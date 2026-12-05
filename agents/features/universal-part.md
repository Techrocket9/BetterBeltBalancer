# The universal part

A third balancer part, `bbb-universal-balancer-part`, red, whose network stays even where the ordinary one cannot: an output that is blocked or slow, an input that runs dry. Two portal reports asked for it, against 0.3.10: GennP's 4x4 fed one belt with one output blocked (the other three got 25%, 25% and 50%), and pacak's 6->4 fed below saturation (216/216/436/436). Built 2026-12-03 on `feat/universal-part` and released in 0.3.11 and 0.2.11 on 2026-12-04.

## The decision: an opt-in part, at a price

Every design that made the blocked-output case even had a cost: hidden belts faster than real ones (the shared-line prototype, which lost half a 90/s belt's throughput and mixed lanes), or more entities, more items standing in the machine and slower warm-up on every balancer. The mod's author rejected each of those as a compromise on the ordinary part and chose, on 2026-12-03:

- the ordinary and lane-keeping parts get every fix that costs nothing (`master` 8173e66: the even split for more inputs than outputs, and delay lines), and nothing else;
- the loop-back network goes into a new part a player chooses where they need it, red, three times the ordinary part's cost, with its own research.

Three further decisions, asked and answered the same day:

- **ALT + P on a universal part is refused**, with a flying note. The network already shares among the outputs that can take it, so a priority output has no meaning there.
- **A belt that would take a universal balancer past 32 on a side is refused** (not connected, with a note), the way the 65th belt is refused on an ordinary one.
- The name is "Universal balancer part".

## The network (`plan.KindUniversal`)

The long form is the comment above `Kind` in `guest/go/plan/plan.go`. In short:

- **Every output is a priority splitter over two lines** of one butterfly: priority on the real output, the other side a return that re-enters the butterfly on a row of its own. What an output does not take is split again over every line.
- **L = 2 * NextPow2(max(N, M)) lines**, twice the plain butterfly, so each line carries at most half a belt and a return always has a line of its own. Nothing merges or side-loads, so the network does not depend on the hidden belts outrunning the real ones, and lanes are never crossed by a merge.
- **More inputs than outputs is built N->N with N-M outputs blocked for good**: their splitters have no real side.
- **`univRow` puts input k on row 2k and a return on every odd row between**, so every input shares its first-stage splitter with a return, never with another input or an empty row. Backed up, every input faces the same competitor and is drawn alike.
- **Two belts or fewer a side is one splitter**, already exact, and is built plain (`pt.Univ` is false below P = 4).
- **It fits every shape to 32 a side** (64 lines are 64 rows and 20 columns) and no further: 128 lines do not fit a slot.

`plan.BuildKind(dst, edges, ox, oy, kind)` builds either family; `plan.Build` is `BuildKind(..., KindPlain)`, so the ordinary and lane-keeping networks and their goldens are unchanged. `plan.ShapeEdgesKind` is the shape for a kind: for a universal one it counts the sides, reads no priority flag, and says `fits` false past 32. `DelayRoom` measures a universal network by `univExtent`.

### What the host tests hold (`guest/go/plan/universal_test.go`)

- Every shape 1..32 by 1..32 fits its slot, without a tile collision, with every input's ends paired and every output the partner of exactly one link; 33 on a side is refused.
- The flow model at every load: n, m <= 12, 40 random loads each with blocked, slow, idle and partial ports (5,600 cases), outputs equal to the water-fill of what the open outputs can take, conservation, and inputs fully drawn whenever the outputs can take everything. The flow model is not trusted for input draw under back-pressure, so the input side of that is measured in the game instead.
- GennP's case in the model: a 4x4 at a quarter belt each with output 2 blocked gives 1/3, 1/3, 0, 1/3.
- Every growing edit keeps its leftover on delay lines, 55% of the free rows at the worst (an input of a 17-input balancer turned into an output: 64 lines to 32), and the delay lines stand on free tiles.
- Deterministic, allocation-free on a reused buffer, and the entity counts below.

### What the prototype measured in the game

On Factorio 2.1.24, before the guest was wired, with a scratch harness that built the network directly and counted every port (both lanes) against the water-fill ideal:

- Every combination of fed/idle inputs and open/blocked outputs of a 3x3 (49), a 4x4 (225), and samples of 3x6 (120), 6x3 (120) and 5x5 (150): outputs exact in all 664.
- 160 random rigs (1 to 12 a side, feeds of full, half, quarter and one lane, outputs open, blocked, slow and half speed): outputs exact in all; inputs exact in 158, the other two still filling at tick 12,000 (they drew more than their outputs took).
- With the real belts as fast as the hidden ones, at 120 and at 240 items/s: GennP's shape gives each open output a third, and a 4x4 with one output blocked, all four fed, gives the other three a full belt each and draws the inputs alike.

### What the game suite measures (`univ`)

[`agents/verification/suites/univ.md`](../verification/suites/univ.md). Per 600 ticks, a full express belt being 450:

| rig | universal | ordinary control |
|---|---|---|
| 4->4, one fed, third output blocked | 150, 150, 0, 150 | 112, 112, 0, 224 |
| 4->2, three fed, outputs the bottleneck | draws 300, 300, 300 | draws 224, 224, 450 |
| 2->3, middle output slow | 375, 152, 375 | 450, 152, 300 |
| 6->4, all fed, second output blocked | draws 225 each; 450, 0, 450, 450 | the same (no control; see below) |
| 3->4, all fed, second and fourth outputs blocked | draws 300, 300, 300; 450, 0, 450, 0 | not run |

An ordinary 6->4 with its second output blocked also draws its six inputs alike (225 each, measured in the suite's second run), because `spreads` builds more-inputs-than-outputs shapes on the priority construction. The suite keeps the universal rig and dropped the control.

On Factorio 2.0.77 (2026-12-04, a `release/2.0` recut of this branch) the suite's create and run logs match the 2.1.24 run line for line, 563 and 631 lines with only heap, stats and timing lines masked.

## Keeping the kinds apart: `univBit`

The lane part's pattern, extended (`agents/features/lane-part.md`, "Keeping the two kinds apart"). The registry's `pforce` word carries `univBit` (bit 30) beside `laneBit` (bit 31); `kindBits` is both, and `realForce` masks both, so a comparison nobody extended still keeps the kinds apart and a group that reaches the host unmasked is a force index the engine refuses. `partKinds` is the one table of name and bit, and every place that scanned two names loops over it: `kindBitOf` (the part branch in `main.go`), `reconcileArea`, `registerPartsOn`, and the force merge's carry remap. The merge carries the kind across with `dst | (pforce[i] & kindBits)`.

A universal part beside an ordinary or lane-keeping one is two balancers, and a universal part replaced by another kind (or the reverse) is a removal and an add, exactly as between the other two.

## No priority

Three doors, all closed:

- `setPartPriority` refuses `on` for a universal part, logs `the part is universal, which has no priority; the flag was not set`, and flies `bbb.priority-universal` to a player. Taking a flag off still goes through, because that direction cannot hurt.
- `recoverPriority` (skin.go) never reads a badged sprite cell on a universal part as a flag.
- `classifyEdges` never reads `pprio` for a universal cluster, so nothing downstream of the edge list sees one.

## 32 a side

`overLimitShape(edges, group)` asks `ShapeEdgesKind` for the group's kind, so the refusal happens before the teardown, exactly where the 64-port refusal does, and the standing network is untouched. `refuseShape` sends every universal refusal to `refuseOverLimit`, which picks `bbb.over-universal-limit` (and `-unconnected`) and the limit 32; the log line is `cluster N is universal with N inputs and M outputs, over its limit of 32 a side; refused ...`. The merge pre-pass's size threshold (`csize*4 > MaxPorts/2`, i.e. 32 edges) already covers the universal bound, so a merge a part makes into a 34-input universal balancer is refused before either network comes down (the suite's `umerge`).

The bound makes a refused merge cheap to reach: two 17->1s, where the ordinary part needs two balancers of more than 32 ports. A part a player places is handed back at once, so what leaves a refused merge standing is a robot, a script, or a player whose inventory is full. The adversarial reviews of 2026-12-04 found paths that went wrong from that state, all older than this part and all fixed for every kind:

- **An upgrade with a refused merge standing destroyed one balancer's items.** A fresh heap has no `stranded` list, the rebuild records one slot per cluster (the one its first interface leads to), and `sweepOrphanSlots` destroyed the other slot as an orphan without giving its items back. The half left without a network was dead, and the cluster, its interfaces matching the merged edge list, was adopted as if it were one balancer, so it was never refused again and the audit called it clean. `keepStranded` (lifecycle.go) now asks an unclaimed slot's linked belts where they lead before sweeping it, and a slot whose interfaces stand on a live cluster's parts is put back as that cluster's stranded network. The suite's `uup` is the state, refused inside `on_init`: before the fix `swept 1025 orphaned hidden entities`, its second column delivered 0 over the whole run, and the final audit missed the refusal; after it, both columns deliver, the rebuild counts the cluster as rebuilt rather than adopted, and the refusal is logged again. The keys are not the halves' old roots (a fresh heap's ids are new), so a half that splits off later is torn down and rebuilt with its items carried rather than skipped: `uup`'s bridge is destroyed at tick 2700 and each half takes back all 1,118 items it held.

  The second review found the first cut of `keepStranded` left the cluster's OWN network as `inspectNetwork` recorded it: under the root, with the whole cluster's box, in whichever slot its first interface led to. On the split that box opened a pool over both halves, and a half whose root had no network of its own (its smallest node an edgeless part) took a share of the other's items. `uup` was rebuilt to be that layout, its D column under an edgeless head and fed copper where C is fed iron: before the fix D's root took back 1,677 items, its own 1,118 and 559 of C's, and delivered 296 iron. Now every kept network, the root's included, is keyed under the smallest node carrying one of its own interfaces with the box of those interfaces, and on a split a kept network that is the only one under a root it is not keyed by is handed to that root (`reclaimStranded`), whose compile tears it down as its own: C delivers 2,139 iron and no copper, D 2,141 copper and no iron.
- **A force merge past the bound tore both networks down and spilled what they held.** `onForcesMerged` ran `flushDead` before remapping the registry, so the pre-pass saw no merge. It now remaps and re-derives first, the absorbed roots look to `spareOverLimitMerges` exactly like a part's merge, and both networks are stranded; their `netInfo` force is remapped beside the carry pools. The suite's `ufm` (two 17->1s of two forces on adjacent rows): before the fix 894 items spilled beside each column and both stopped at 434 delivered; after it, `left 2 standing network(s) alone`, a refusal before the teardown, and both columns deliver to the end.
- **A force merge tore down a source-force cluster that was already refused**, though it touched nothing of the other force, and the compile refused it again with nothing standing. Such a cluster is no longer torn down: its stored force is remapped and it is compiled like any other, which refuses it before the teardown (`ufref`, a universal 1->1 of the second force refused at tick 600 by a second belt: before, 10 items spilled at the merge and it stopped at 1,318 delivered; after, it runs to the end). And the bridging-tile shortcut no longer judges a force merge, which can add a second belt to a part without placing one; fixed by reading, not measured ([`over-limit-merge.md`](over-limit-merge.md)).

An AREA CLONE that joins two balancers past a bound still tears both down first. Its teardown has to come before the area sweep that removes the copied interfaces, so the same reordering does not apply; `over-limit-merge.md` records it, and a clone that large is a mod's or the map editor's.

## What it costs

Entities, from `TestUniversalEntityCount` (universal against ordinary):

| shape | universal | ordinary |
|---|---|---|
| 1->4 | 71 | 35 |
| 4->4 | 80 | 44 |
| 3->5 | 185 | 116 |
| 8->8 | 200 | 128 |
| 8->7 | 198 | 194 |
| 12->9 | 462 | 498 |
| 18->17 | 1076 | 1234 |
| 32->32 | 1120 | 832 |

0.87 to 2.03 times: fewer than the ordinary part where that one builds the priority construction for more inputs than outputs, about twice where it builds a plain butterfly.

Items standing: the suite's 4->2 with three inputs fed absorbed 745 items before it ran at its rate, against 425 for the ordinary control.

Warm-up when most outputs are blocked: what a blocked output does not take goes round again, so a balancer with few open outputs and a thin feed takes a long time to reach its rate. The suite's 32->1 and 17->1, each fed one belt, deliver 38 to 40, then 148 to 151, 228 to 233, 282 to 287, 323 to 330, 355 to 361, 380 to 385 and 398 to 402 a window: about 89% of the belt after 80 seconds. A shape with outputs to match its inputs reaches its rate inside the first window.

Tick cost, measured 2026-12-04 on Factorio 2.1.24 (M3 Pro, base only) with this branch's 0.3.10 zip: three interleaved reps of control, ordinary and universal per geometry, each cell 3 runs of 3600 ticks, every run gated on no `smm2recomp` process (`BENCH_QUIET_PATTERN`, [`bench/README.md`](../../bench/README.md); one run of 270 redone). Rows are tagged `univ-ab` in `bench/baselines/results.tsv`. Per balancer, µs per tick above the no-mod control: the median of the three same-rep differences at the larger `n`, which the slope between the two `n` agrees with to 0.15 everywhere:

| rig | ordinary | universal |
|---|---|---|
| 4x4 idle (n 200) | 0.09 | 0.12 |
| 4x4 saturated, every output open (n 200) | 0.11 (0.03 to 0.22 by rep) | 0.45 |
| 8x8 saturated (n 100) | 0.75 | 1.34 |
| 4x4 saturated, one output blocked (n 200, `--blocked 1`) | 0.42 | 1.03 |
| 4x4 saturated, three outputs blocked (n 200, `--blocked 3`) | 0.32 | 0.74 |

Outcomes first: delivered items match the ordinary arm to 0.1% in every cell and balance is at most 1.004. The universal part costs 1.8 to 2.5 times the ordinary part where the ordinary's own figure is clear of the noise, and a blocked output is its dearest state measured (1.03 against 0.45 with all open), because what that output refuses goes round the loop. Every bench input is fed, so the partial-feed blocked case where the ordinary part splits unevenly is not among these cells. One cell: `BENCH_QUIET_PATTERN=smm2recomp bench/run.sh --mod <zip> --part-name bbb-universal-balancer-part --scenario saturated --blocked 1 -n 200 -k 4 --runs 3`.

## Data stage and art

- `data/entity.go`: `part(tune.UniversalPartName, tune.UniversalPartIcon, univPartVariants)`, the same 1x1 prototype with its own sheet.
- `tune/plan.go`: the item, and the recipe `IngredientOf(part, 3)`, so three ordinary parts under every preset and every typed recipe. Its own research `bbb-universal-balancer`, after `bbb-balancer` at its cost through `CostOfTech: balancerTech`, as the lane part's. Held by `TestTheUniversalPartCostsThreeOrdinaryParts` and `TestTheUniversalResearchCostsWhatTheBalancerResearchCostsAfterIt`, and in the shipped dump by `test/check-datastage.py`'s `univ_tech_wrong`.
- Locale: entity, item, recipe and technology names and descriptions, the two over-limit messages and the priority refusal, every element under the 200-byte ceiling. The lane part's description gained "It does not join other kinds of part."
- The 2.0.77 dump goldens are re-captured for it (2026-12-04): against a control recut without the part, the dump gains the item, recipe, entity and technology and nothing else, on both mod sets. On 2.1.24 the quality mod adds its recycling recipe as well.
- The red sheet and icon are a hue rotation of the blue ones, `make graphics-universal` (`tools/make-graphics.py --universal`, 166 degrees: the lane rotation's band moved to red). See `adaptive-graphics.md`.

## Not verified

- **The look in a graphical client.** Headless Factorio opens no sprite file.
- **The rest of the refused-merge state, which the third review of 2026-12-04 mapped and which is older than this part**: see [`over-limit-merge.md`](over-limit-merge.md), "What a refused merge still gets wrong". The universal part's bound makes that state cheap to reach.
- **A refused merge that broke the one-belt rule, across an upgrade** (the second review's finding, older than this part, not changed). The rebuild reads any tile carrying two belts as a cluster built to the old multi-edge rule: on 2.1 it condemns the cluster and tells players a balancer built to the old rule was removed (whether the network recorded under the root then comes down depends on whether `keepStranded` moved it to another key, which depends on node ids: moved, both networks stand and the sentence is false; not moved, that one spills); on 2.0 with the setting off it grandfathers the save and turns the multi-edge setting on. A bridging part's tile carries no interface where an old-rule tile carries one or two, which would tell that case apart, but a refused second belt left standing because the hand-back found no room looks exactly like a 2.1 old-rule remnant. Reached by a robot or a script, or a player with a full inventory.
- **A part swapped to another kind by a script that raises no event** keeps the other kind's network across an upgrade: adoption compares interfaces with edges and does not ask what kind of network stands behind them. Inside the failure envelope (an edit nobody was told about), found by the review, not changed.
- **Input draw under back-pressure in general.** The suite measures it for more inputs than outputs (`uidle`, `unm`, `unmb`) and for one shape with fewer (`udraw`). `udraw`'s assertion has not been shown able to fail: with the inputs moved to consecutive rows it still drew 300 each, where `uidle` went to 225, 225, 450.
- **A player's own fast replace** of an ordinary balancer by universal parts. The suite's swap is a script's `fast_replace`, which raises nothing for the replaced part, so the cluster that loses its last part spills what it held (6 items each way in `ufrep`). A player's replace mines first, and the miner's pocket takes it. Same as the lane part.
