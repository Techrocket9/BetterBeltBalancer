# The lane-keeping part

A second balancer part, `bbb-lane-balancer-part`, whose balancer never mixes a belt's two lanes: the left lane of every input is balanced over the left lane of every output, the right over the right. Asked for on the mod portal (thread "No mixing-option", Gamer433, 2026-11-10): a belt carrying copper cable on one lane and steel on the other, split where a splitter does not fit, should arrive at every output with the same item on the same side. Built 2026-11-10.

## The decision: a second part, not a mode

Three shapes were weighed (map setting, per-part flag, separate item). The mod's author chose the separate item, priced at twice the ordinary part, and refusing to interact with the ordinary part at all. What decided it:

- **It is chosen before placement**, which is what the request asked for (a mode flipped after placing on a live belt has already mixed it). A per-part flag cannot be: ALT + P acts on the part under the cursor.
- **Lane-keeping is a property of the whole network**, not of one part. A flag per part would need a rule for a cluster with some parts flagged; two kinds that never join need none.
- **The variation byte is already full of meaning.** Priority doubled the sheet 47 -> 94. An independent flag would double it again; a second prototype has its own sheet with the same 94 cells.
- **No migration surface.** Nothing older than this release has the part, so there is no Belt Balancer 2/3 adoption arm and no pre-existing save to keep a reading for.

## What makes it lane-keeping: one column

`plan.KeepLanes` turns every `ProtoLaneSplitter` op into a `ProtoBelt` on the same tile, same direction, and changes nothing else. The lane-splitter column at `colLaneSplit` is the ONLY place a network mixes lanes: S1 measured that vanilla splitters keep lanes ("without it a left-lane-only feed parks 4/0 on every output", `agents/spike-s1.md`), and belts and linked belts keep them by construction. A belt rather than a gap keeps the layout identical (recv at column 0, first stage at column 2), so a lane-keeping network has the ordinary one's shape, ports, slot footprint and entity count. `compile` calls it right after `plan.Build` when the root's group carries `laneBit`. It applies to the priority network too: its head and every tier line lay the same column.

**Whether the priority network's concentrator splitters keep lanes had never been measured** (the comment in `subAt` said so). The `lane` suite's `lprio` rig measured it on 2.1.24: a lane-keeping 1->2 with a priority output delivers iron only on the left and copper only on the right, 837/837 to the priority output and 0 to its sibling.

**The ordinary network does not just mix a split feed, it swaps it.** Measured by the `o12` control on the same feed (iron left, copper right, saturated): both outputs carry copper on the left and iron on the right, in every window. Worth knowing before anyone writes "mixes" as if it meant "averages".

## Keeping the two kinds apart: `laneBit`

The registry's `pforce` word carries `laneBit` (bit 31) for a lane-keeping part (`cluster.go`). Forces are capped at 64, so the bit is never a real force index. Every comparison that was "same force" is now "same force and same kind" without a line of its own: `AddPart`'s merge, `removePart`'s seeds, `rebuildComponent`, `compile`'s flood, `skin`'s neighbour mask (so the sprites do not fuse across kinds), the settings paste (`onSettingsPasted` refuses a different group), the carry pool's region claim, and the miner's-pocket claim. **It fails closed for comparisons**: a comparison nobody extended still keeps the kinds apart. **It does not fail loudly at the host**, which this note said until 2026-12-04: a group value that reaches the host unmasked is a force no entity has, a search by it finds nothing, and the caller decides what nothing means. `revertOne`'s belt search was that caller. It passed the note's force unmasked, found nothing and returned, so a belt refused beside a lane-keeping part (a second belt on a part, or a 65th) was never handed back to the player and stood unconnected. The `curs` suite's band (l) measured it on a lane-keeping and a universal row, red before the fix (the belt still standing, the cursor one short) and green after.

What crosses to the host is `realForce(g)`, at seven places: `createArgs`, `backArgs`, the force filter in `classifyEdges`, in `sedge.go`'s `edgesOnTile` and in `revertOne`, `forceOfCluster`'s compare, and the keybind's force compare in `priority.go`. What finds a part by name uses `partNameOf(g)`: `restyle`, `forceOfCluster`, `revertOne`, `reapFastReplaced`. The two world scans (`reconcileArea`'s box scan and `registerPartsOn`) scan both names and OR the bit in for the lane part. A force merge compares on `realForce`, carries the bit across in the remap, and remaps the carry pools for both groups.

The keybind and the paste ask `isPartEntity`, which is two `name_is` calls.

**A part of one kind built on a tile registered as the other** removes the registered one first (`main.go`, the part branch). The two prototypes share `fast_replaceable_group = "transport-belt"`, so one can replace the other. A player's gesture raises the mine before the build and never reaches this; a script's `fast_replace` raises nothing for the replaced entity (`fastreplace.go`), and without this the new part would be refused as a duplicate and the tile left registered as the old kind. `reconcileArea` likewise treats a tile whose world group differs from its registry group as gone and re-added.

**Several forces (2026-11-11).** The bit sits BESIDE the force rather than standing in for one, so two forces' lane parts never join each other any more than two forces' ordinary parts do, and a force merge keeps each part's kind. The `lane` suite's `lfor` rig measures both: two lane-keeping 1->1s on adjacent tiles, one per force, deliver only their own pairs (iron/copper and steel/plastic), and after `merge_forces` they are one lane-keeping 2->2 (`forces merged: 4 -> 1, 2 parts remapped`) whose left lanes carry iron and steel and right lanes copper and plastic, never crossed, the merge's carry taking 16 items back in on their lanes. Red proof: the remap writing `dst` without the bit leaves the merged parts ordinary-kind, so they never join and the ordinary side crosses its lanes (plastic 576 on the left, steel 578 on the right), and each sink keeps only its own pair. **One place grouped by group where it meant force**: sedge.go's `tellAffected`, the chat message listing balancers to rebuild after a 2.0 multi-edge save is opened on 2.1, would have sent a force two messages, one per kind. It groups by `realForce` now and finds a part on the first cluster's tile by that cluster's group. NOT MEASURED: a save with multi-edge lane-keeping balancers needs a 2.0 binary to build; `mig21` still passes on the change and tells each of its forces once.

## The carry keeps lanes

A recompile drains the network into a pool and reinserts it (`carry.go`). For a lane-keeping network every group carries a `lane` (1 left, 2 right): `drain` sets `tallyLane` per transport line from `laneOf(i)`, and `takeCarry` reinserts each lane's groups through a `lineWalk` restricted to that lane's lines. An ordinary pool has lane 0 throughout and takes one pass, exactly as before.

`laneOf` resolves the left-line defines BY NAME (`left_line`, `secondary_left_line`, `left_underground_line`, `left_split_line`, `secondary_left_split_line`); anything else is a right line. No number is written down.

**Red proof, 2026-11-10, 2.1.24**: with `drain`'s lane tally forced off, the window after the recompile shows copper on the left lane of `l12-west` (3 sightings) and `ljam-west` (7), and iron on the right (1 and 3). With it on, zero in every window.

The priority toggle's capacity guard (`prioFitsWhatIsStanding`) counts a lane-keeping network as twice its fuller lane (`heldItems`), because a successor with room R takes back R/2 per lane.

## The orphan sweep looks for linked belts now

`sweepOrphanSlots` found occupied hidden slots by their lane splitters, one per used input port. A lane-keeping network has none, so an orphaned one would never have been swept, and a slot above the highest the scan saw would have been handed out again over the entities still in it. A claimed lane network was never at risk (claimed slots are skipped). The scan reads linked belts now: every network has them, about three times as many entities, on a path that runs once per rebuild; the dedup checks the last slot first. The `lane` suite's `lorph` rig is the orphan: a lane-keeping 1->1 destroyed silently after `on_init` compiled it, and the upgrade's rebuild sweeps its 3 entities (recv, belt, send).

## Data stage and art

- `data/entity.go`: `part(name, icon, sheet)` emits both prototypes; the lane part uses `graphics/entity/lane-balancer-part-variants.png`.
- `tune/plan.go`: the item and the recipe, `IngredientOf(part, 2)`. The ingredient is the ordinary part, so twice the price holds under every preset and every typed recipe.
- **Its own research, `bbb-lane-balancer` (2026-11-11), after `bbb-balancer` and at its cost**, declared in the plan with `CostOfTech: balancerTech` (FkRecipes go/v0.1.3, added for this). The library copies what `bbb-balancer` ENDS UP costing, after its tier, fallback, pack filter and the typed fields, and makes it the sole prerequisite, so the equality holds under every value of the four cost settings by construction; it logs nothing of its own, and the lane research's tooltip gets one sentence pointing at the ordinary research when that one carries a cost note. v0.1.2 had no way to say it: `CostOf` cannot see the plan's own technology, a second technology on `bbb-tech-cost` is refused, and a declared `Unit` beside `AfterTech` probes its own pack in every game (a data-guest workaround that copied the emitted unit with `fkdata.Get` was built, gated and then replaced by the library route before commit; the friction is in `agents/fkrecipes-migration.md`). Held by `TestTheLaneResearchCostsWhatTheBalancerResearchCostsAfterIt` over every tier, a typed count, the fallback and a packless fallback (red-proven with a declared `Unit` + `AfterTech`: 20 x 15 s against 200 x 30 s on the logistics-2 tier, and two log lines of its own in the packless game), and in the shipped dump by `test/check-datastage.py`'s `lane_tech_wrong` on every technology arm.
- **A 0.3.9 save** keeps the lane recipe it was given by `bbb-balancer`: Factorio does not re-derive a force's unlocked recipes when a technology's effects change, so a force that researched `bbb-balancer` under 0.3.9 can still craft the lane part, and `bbb-lane-balancer` stands unresearched beside it. Harmless (researching it unlocks what is already unlocked) and not migrated.
- Locale: entity, item, recipe and technology names, three descriptions (196, 160 and 95 bytes, under the 200-byte element ceiling).
- The green sheet and icon are a hue rotation of the committed blue ones, `make graphics-lane` (`tools/make-graphics.py --lane`): pixels of hue 168-205 degrees moved -68 degrees with a smooth band edge, everything warm, grey or slate untouched (58,161 of 393,216 sheet pixels). See `adaptive-graphics.md`.
- **The dump goldens move**: on 2.1.24 four new prototypes (entity, item, recipe, and the quality mod's derived recycling recipe) and one new unlock each on `bbb-balancer` and `recycling`; on 2.0.77 the first three and the `bbb-balancer` unlock. `mod_settings_sha256` does not move (no setting).

## Not verified

- **The look in a graphical client.** Headless Factorio opens no sprite file. The preview at half scale was looked at; the game has not been.
- **A player's ALT + P, paste and fast-replace gestures between kinds.** Behind the player wall like the rest of priority's doors. The scripted fast replace in both directions is the `lane` suite's `frep` rig. The interactive checklist's section L (`test/interactive/README.md`, staged at x = 92 by `bbb-interactive-setup`) is where a human walks them, with the look.
- **Factorio 2.0 is verified** (2026-11-10, 2.0.77, as a recut worktree): both `make test` arms green with `lane` reading the 2.1 numbers to the item, and the 2.0.77 goldens re-captured. On 2.0 the dump has no recycling recipe for the lane part.
