# The interactive checklist

Eight things a headless Factorio cannot check, and the scenes the mod portal's animations are captured from. What a headless run cannot check is what a screen shows: where a message appears, what colour it is, whether a cursor shows a build preview or a red block, and whether a sound plays. The gestures themselves are driven by the headless suites, which build their rigs into a committed save that has a player in it and then click and mine from that player's own cursor; every count, every log line and every inventory below is asserted there. This checklist is what is left.

The `bbb-interactive-setup` mod stages a rig for gestures A to E beside spawn on a fresh world, so each of those costs about thirty seconds, stages the five demo scenes in a second column east of them, stages the lane-keeping part's rigs (L) in a third column east of those, and the universal part's rigs (U) in a fourth. `make interactive-install` builds and installs it; this file is the checklist it exists for. It stages and asserts nothing; the assertions are what you see and the `[BBB]` log lines listed below.

Gestures F and G need no staged rig. They need your own save and your own graphical client.

Every rig here is built to Factorio 2.1's rule: **a balancer part connects to one belt**. A 4-in/4-out balancer is eight parts, a west column carrying the inputs and an east column carrying the outputs, and the smallest balancer is two parts. That rule is also why two of the gestures work the way they do: a part that already has its belt cannot be given another, so a belt that is meant to change a balancer's port count has to land on a part with nothing against it. Both rigs that need one stage a spare part for exactly that purpose. The design behind the rule is in [`agents/single-edge.md`](../../agents/single-edge.md).

## Setup

```sh
make install                # the mod itself, into your Factorio mods directory
make interactive-install    # the rig-staging mod beside it
```

Enable both mods and start a new freeplay world with any settings (the setup mod disables the crash site and the intro). You spawn beside the five labelled gesture rigs with 50 express belts, 10 balancer parts, 10 lane-keeping balancer parts and 10 universal balancer parts in your inventory, and map tags mark every rig and every demo scene. When done, disable `bbb-interactive-setup`; nothing it stages survives into ordinary play.

Afterwards, grep `factorio-current.log` in your Factorio user directory for the lines named under each gesture. They are verbose-level `[BBB]` lines, so the mod must be the default build rather than `QUIET=1`.

The staged world itself is verified headlessly by `test/run.sh iact`, which fails on a rig that did not land, a rig that compiled to a shape other than the one intended, or any refusal at all. The refusals below are the gestures' doing; a rig that arrives already refused would waste your session. `test/run.sh curs` is the other half: the same gestures, driven from a cursor against a committed save with a player in it, asserted on the world and on the mod's own lines.

## A. Mining a balancer part by part (y = -24)

A saturated 4-in/4-out balancer over eight parts, two columns of four, with its outputs dead-ended so it stays full. Mine it one part at a time. At every step, not only at the last part, the drained items must land in your inventory rather than on the ground. A full inventory must still spill the remainder, which is vanilla's rule too. What this adds to the headless run is the feel of it: the items arriving stack by stack in a real inventory, with no pile on the floor behind you.

Log line: `offered ... items to player ... before the floor`.

## B. The belt at the edge (y = -12)

A saturated 2-in/2-out balancer over four parts, with a fifth part attached below it that carries no belt at all. Three gestures on the one rig.

**Grow it.** Lay a south-facing belt at (20, -9), on the spare part's south face. The machine goes from two ports to four.

**Shrink it again.** Mine that belt. The machine halves back to two ports, so the network it rebuilds cannot hold everything the teardown drained. What does not fit waits inside the machine, and none of it reaches your inventory or the floor: you get back the belt you mined and what was on it, and nothing else.

Log lines: `would not fit` and `kept ... more items on ... delay lines`, from the belt's removal, and no `offered ... items to player` line.

**Then ask a part for a second belt.** Lay a south-facing belt at (20, -13), against the north face of a part that already has its input belt on the west. Expected:

- red flying text at the refused belt saying a balancer part connects to one belt;
- the standard cannot-build sound;
- the belt back in your inventory a tick later;
- the balancer never stops, and nothing hits the ground.

Log lines: `carrying more than one belt` for the refusal, and `handed the refused piece` for the belt coming back. The hand-back line names the bound that fired in parentheses, which here is `(past the one-belt-per-part rule)`.

## C. The sixty-fifth belt (y = 0)

Sixty-four parts carrying one input belt each, one part below them carrying the single output, and one spare part above them at (20, -1) with nothing against it. P = 64, the limit exactly, and visibly running. Most of the input belts are bare single-tile stubs and only eight rows have sources behind them; that is deliberate, not clutter. Each stub is one of the sixty-four ports the gesture is about (the port count comes from the belts standing against the machine, fed or not), and sixty-four sources would bury the rig in chests for no extra evidence. The same goes for band D's two blocks. Lay one more belt against the spare part at (20, -2), facing south. Expected, all at once:

- red flying text at the refused belt naming the 64-belt limit (at the belt, not over the machine's centre, which on a 34-row column is off screen);
- the standard cannot-build sound;
- the belt back in your inventory a tick later;
- the balancer never stops and nothing hits the ground.

Repeat with a full inventory: the message still appears and the belt stays standing, unconnected. A construction robot placing the belt from a ghost gets a force-wide chat message instead and the belt stands; that arm is asserted headlessly, so seeing it here is optional.

Log lines: `handed the refused piece` (the normal case), `could not be handed back` (the full-inventory case). Both name the bound that fired in parentheses, `(over the port limit)` here and `(past the one-belt-per-part rule)` in gesture B, so a returned piece says which rule sent it back.

## D. Bridging two balancers over the limit (y = 61, the gap)

Two 32-input balancers, both running, one tile apart, with one more input belt already standing beside the gap. Place one balancer part in the gap at (20, 61). The merged machine would need 65 inputs, over the limit, so expected:

- the same refusal feedback as C;
- the part back in your inventory;
- both balancers keep running, untouched, throughout (watch their output chests keep filling);
- nothing on the ground.

Log lines: the over-limit alert naming the merge, `would merge into a cluster this mod cannot build`, and no `[BBB] error:` anywhere.

At any point, `/bbb-audit` in the console prints cluster and network counts. While a refused merge stands, `drift=1 unbuilt=0 refused=1` is correct; `drift=0 unbuilt=1` would mean the merge tore the machines down.

## E. Fast replace, both ways (y = 90)

A four-part balancer with a belt line running east into the tile below its south-west corner, below that a five-part column fed on its top and bottom parts only, and below that again a fed belt line with no balancer near it.

**A part over a belt.** Hold a balancer part over the belt line's last tile at (20, 92). The cursor must show the fast-replace preview rather than a red block. Place it. Expected: the belt vanishes, the part takes the tile and joins the balancer above, the belt and whatever it was carrying arrive in your inventory, and the balancer is now three in and two out. Nothing on the ground.

The line stops there on purpose. A part dropped into the middle of a running line would take the belt behind it as an input and the belt ahead of it as an output, which is two belts on one part, and that is refused. Dropping a part into a line is a gesture that only works at the line's end now.

**A belt over a part.** Hold a south-facing express belt over (20, 98), the middle part of the column. The cursor must show the fast-replace preview rather than a red block. Place it. Expected: the part vanishes, the belt takes the tile, the part arrives in your inventory rather than on the ground, and the column becomes two balancers with the new belt an output of the upper one and an input of the lower one. Run `/bbb-audit`: `drift=0 unbuilt=0`, one more cluster and one fewer part than before. A tile still counted as a part with your belt standing on it is the defect this gesture exists to catch.

**A belt over a part the balancer is using.** Hold the same belt over (20, 96), the top of the column, which carries the balancer's input. Every part is replaceable, including the ones with a belt against them: each of those also holds a hidden belt piece of the mod's own, and both are replaced together. Expected: the part and the hidden piece both go, the belt takes the tile and feeds the part below it, the part arrives in your inventory, and the balancer keeps running one part shorter, because the belt now feeds it where the part used to.

**And the refusal that follows one.** Hold the belt over (20, 97) or (20, 99) instead, the parts either side of the middle. Each of those sits next to a part that already has its one belt, so the belt you lay becomes that part's second and, on Factorio 2.1, the balancer it belongs to cannot be built. Expected: the belt is placed and stays, the balancer stops, and `/bbb-audit` reports `refused=1` with one fewer network than clusters. What the machine was holding is on the ground beside it, because the part went before anything could ask whether what was left could still be built. Mining the belt clears the refusal; putting a part back on the tile is what makes the column a balancer again.

**And the drag.** Hold a stack of belts and drag along the column from (20, 96) downwards. Every part you cross is replaced, exactly as dragging a belt across a row of splitters replaces those. A drag that clips a balancer takes out the parts it clips.

**A part into the middle of a running line.** A fed belt line runs east through (20, 103), below the column and far enough from it that no balancer is involved. Hold a balancer part over (20, 103) and place it. The engine replaces the belt, and the part it leaves has the belt behind it as an input and the belt ahead of it as an output, which is two belts on one part and is refused. Expected, over two ticks:

- red flying text saying a balancer part connects to one belt, and the cannot-build sound;
- the part back in your inventory;
- the belt back on (20, 103), facing east, with the line running again;
- the same number of belts in your inventory as the moment before the click: the engine refunded you one when it mined the belt, and the belt that came back was paid for with it;
- whatever that belt was carrying still in your inventory, where the engine's own mine put it. The belt comes back empty.

A gap left in the line is the whole finding this gesture exists for, so look at the tile rather than only at the log.

If the belt item is not in your inventory when the part comes back (you dropped it, or your inventory was full when the engine mined it and it spilled), the gap stays and an alert line says which item was missing. That is deliberate: the belt is put back only when it can be paid for.

Log lines: `a belt-connectable fast-replaced the part at 20,98` for each replaced part, `compiled cluster ... 3->2` for the forward gesture, `carrying more than one belt` for the refusals, and `put the replaced belt at 20,103 back` for the mid-line gesture, with `had no ... to pay for the replaced belt` when it cannot be paid for. Only a refusal may produce a spill line, and no gesture here may produce a `[BBB] error:`.

## L. The lane-keeping part (x = 92)

Every rig here except the two at y = 4 and y = 10 is fed one express belt carrying iron plate on its left lane and copper plate on its right. The headless `lane` suite reads every lane of every output; what is left is what the screen shows and the gestures a script cannot make.

**The source yard (y = 28).** Six infinite sources in a row below the lane column, one each of iron plate, copper plate, steel plate, copper cable, electronic circuits and plastic bars, each ending in a two-belt stub running south. Run two of them into opposite sides of a belt and you have a split feed of whatever pair you want to try against a lane-keeping balancer. A save staged by an earlier version of the setup mod gets the yard the first time it is loaded with this one.

**The look, and what lane-keeping means (y = -24 and y = -16).** Two 1-in/2-out balancers on the same split belt: the ordinary part at y = -24 and the lane-keeping part at y = -16. The lane-keeping balancer's lit lines must be green where the ordinary one's are blue, and its four parts must read as one machine with no seams, at default zoom and zoomed out. Look at the output belts: the lane-keeping balancer's outputs carry iron on the left and copper on the right, like the feed; the ordinary one's carry the two swapped. Turn on alt-mode: the input and output arrows draw on both, and on the green part they must still be legible.

**Priority (y = -6).** Point at the lane-keeping part at (93, -6), which carries the top output, and press ALT + P. Expected: the part carries the priority mark, the top output takes the whole belt, the bottom output stops, and the top output still carries iron on the left and copper on the right. Press it again to take the priority away.

**Settings paste between kinds.** Give the ordinary part at (93, -24) priority with ALT + P, then shift + right-click it to copy its settings and shift + left-click the lane-keeping part at (93, -16) to paste. Expected: the lane-keeping part gains no priority mark and its balancer is unchanged. The two kinds share nothing, settings included. Paste between two lane-keeping parts (from (93, -6) once it has priority, onto (93, -16)) and the mark does carry.

**The two kinds side by side (y = 4).** A running lane-keeping 1-in/1-out over two parts, with two free tiles below it. Place an ordinary balancer part on (92, 5). Expected: it stays a separate one-part balancer, its outline is drawn all the way round, and the lane-keeping balancer's outline still runs between them; nothing about the running machine changes. Then place a lane-keeping part on (93, 5). Expected: it fuses into the green balancer with no seam. Run `/bbb-audit`: `drift=0 unbuilt=0`.

**Fast replace between kinds (y = 10).** A running ordinary 1-in/1-out over two parts. Hold a lane-keeping part over (92, 10). The cursor must show the fast-replace preview rather than a red block. Place it, then the same on (93, 10). Expected: each ordinary part goes to your inventory, the lane-keeping part takes its tile, and once both are replaced the balancer runs again with green lines. Holding an ordinary part over a lane-keeping one replaces it the same way.

**A recompile and a teardown under load (y = 18).** A lane-keeping 1-in/2-out whose outputs dead-end, so it is full. Lay three belts facing west from (91, 19), against the edgeless part, which gives the balancer a third output. Expected: the new belt fills with iron on one lane and copper on the other, in the same relation to its direction as the feed (on a belt running west, the left lane is the south one), and nothing lands on the ground. Then mine the balancer part by part: the items arrive in your inventory at every step, as in gesture A.

Log lines: `compiled cluster ... 1->2` and `1->3` for the y = 18 recompile, `took back ... items into its new network` for its carry, and no `[BBB] error:` anywhere.

## U. The universal part (x = 114)

The headless `univ` suite counts every port of every universal rig; what is left is what the screen shows and the gestures a script cannot make.

**The look, and what universal means (y = -24 and y = -16).** Two 4-in/4-out balancers, each fed one express belt on its top input, with the other three inputs idle and the third output dead-ended so it backs up: the ordinary part at y = -24 and the universal part at y = -16. The universal balancer's lit lines must be red where the ordinary one's are blue, and its eight parts must read as one machine with no seams, at default zoom and zoomed out. Look at the three open output belts: the universal balancer's are equally sparse, a third of the feed each; the ordinary one's bottom output is twice as dense as the two above it. Turn on alt-mode: the input and output arrows draw on both, and on the red part they must still be legible.

**Priority is refused (y = -16).** Point at the universal part at (115, -16), which carries the top output, and press ALT + P. Expected: a flying note says a universal balancer has no priority belts, the part gains no priority mark, and the balancer's outputs do not change. Then give the ordinary part at (115, -24) priority with ALT + P, copy its settings (shift + right-click) and paste them onto (115, -16) (shift + left-click). Expected: the universal part gains no mark and its balancer is unchanged. Press ALT + P on (115, -24) again to take the ordinary one's priority away.

**The two kinds side by side (y = -6).** A running universal 1-in/1-out over two parts, with two free tiles below it. Place an ordinary balancer part on (114, -5). Expected: it stays a separate one-part balancer, its outline is drawn all the way round, and the universal balancer's outline still runs between them. Then place a universal part on (115, -5). Expected: it fuses into the red balancer with no seam. Run `/bbb-audit`: `drift=0 unbuilt=0`.

**Fast replace between kinds (y = 0).** A running ordinary 1-in/1-out over two parts. Hold a universal part over (114, 0). The cursor must show the fast-replace preview rather than a red block. Place it, then the same on (115, 0). Expected: each ordinary part goes to your inventory, the universal part takes its tile, nothing lands on the ground, and once both are replaced the balancer runs again with red lines. Holding an ordinary part over a universal one replaces it the same way.

**The 33rd belt (y = 41).** A universal column of 34 parts at x = 114, y = 8 to 41: 32 inputs (the top one fed), one output at y = 40, and the bottom part edgeless. Lay a belt facing east on (113, 41). Expected: the belt is not connected, a note says a universal balancer connects at most 32 belts per side and this one would have 33, the belt comes back to your inventory, and the balancer keeps running. Mine the belt again and nothing else changes.

Log lines: `the part is universal, which has no priority` for ALT + P, `is universal with 33 inputs and 1 outputs, over its limit of 32 a side` and `handed the refused piece` for the 33rd belt, and no `[BBB] error:` anywhere.

## F. Adopting a Belt Balancer 2 or 3 save

No staged rig for this one, and no player needed either: the headless suite drives the whole conversion, against a stand-in and once by hand against the real Belt Balancer 2. What it cannot do is look at the result or hold a blueprint book.

Take a save of your own that uses Belt Balancer, Belt Balancer 2, Belt Balancer 3 or Belt Balancer Performance, with balancers running and items on the belts. Uninstall that mod, install this one, and load. Expected:

- one `[BBB] legacy: adopted N parts from M surfaces into K clusters` line, with `trigger=configuration_changed` if this mod was already installed and `trigger=init` if it arrived in the same edit;
- every balancer where it was, drawing this mod's plating rather than a hole;
- the belts around them still carrying what they were carrying;
- a stack of the old part in a chest still there, and placing this mod's parts;
- the balancer technology researched, so the recipe is available;
- no `[BBB] error:` anywhere.

On Factorio 2.1 those adopted balancers then stop, and that is the correct outcome rather than a fault: an incumbent's balancer connects several belts to one part by construction, which 2.1 does not allow, so each one is converted and then refused with the chat summary and the pings gesture G describes. What you get is a rebuild checklist, not a working machine. Rebuild each one with one belt per part and it runs.

Then place one of your old blueprints of a balancer. Its ghosts ask for this mod's part item, and each part a robot revives becomes one of this mod's parts a tick later. The swap itself is covered headlessly; what is not is the construction network and the blueprint that reach it.

Nothing at all should happen if you load with both mods still installed. The log says so once, naming the mod and its version.

## G. Opening a Factorio 2.0 save on Factorio 2.1

Also no staged rig, and also no player. The headless suite loads two committed 2.0 saves under 2.1 and asserts everything the mod does to them; what it cannot do is tell you whether the message reads well or whether the pings go where they say.

Take a save of your own built on Factorio 2.0 with balancers whose parts connect to more than one belt, which is every balancer built before this rule existed. Open it on Factorio 2.1 with this mod installed. Factorio itself gets there first: it deletes all but one belt-connectable per tile at load, silently and before any script runs, so the balancers arrive already crippled. Expected, once the save is open:

- one chat message per force that owns an affected balancer, saying how many need rebuilding and that each part now connects to one belt;
- a `[gps=...]` ping per balancer in that message. Click them: each must centre the map on a real balancer of yours, on the right surface, and on charted ground rather than on black. The mod charts the map around each balancer it pings, and a headless run cannot check that, so this is the only place it is checked at all;
- those balancers stopped, with what they were holding on the ground beside them;
- every part still standing and still yours, with nothing of the mod's own machinery left around them;
- `/bbb-audit` reporting `drift=0 unbuilt=0` with `refused=` equal to the number of balancers the message named.

Rebuild one of them one belt per part and it compiles and runs, which is the other half of the check.

Log lines: `[BBB] single-edge: N balancers were built with several belts per part`, one `[BBB] single-edge: told force ... about N balancers` per affected force, and a `torn down cluster` and `spilled ... items beside cluster` pair per balancer. No `[BBB] error:` anywhere.

## H. Turning off multiple belts per part, on Factorio 2.0

No staged rig, no player index needed, and one thing only a human can do: move the toggle. The headless suite drives every transition of this setting through a remote call and asserts the world either side of each one; what it cannot check is the Map settings screen itself.

Factorio 2.0 only. On 2.1 the setting is not defined and does not appear.

Open a 2.0 save whose balancers connect several belts to one part, so that the mod has turned "Allow multiple belts per balancer part" on for you at load. Let the balancers fill with items. Then open Settings, Mod settings, Map, and turn it off. Expected:

- the toggle goes back on by itself, and a chat message per owning force says how many balancers use several belts per part, that the save keeps working, that they will stop working on Factorio 2.1, and to rebuild them first;
- a `[gps=...]` ping per balancer in that message. Click them: each must centre the map on a real balancer of yours, on charted ground rather than on black. The mod charts the map around each balancer it pings, and a headless run cannot check that, so this is the only place it is checked at all;
- nothing on the ground anywhere, no balancer stopping even for a tick, and every item still in the machine it was in. This is the whole point of the check: refusing the change must not cost a single item;
- `/bbb-audit` reporting `drift=0 unbuilt=0 refused=0`, unchanged from before the keypress.

Then rebuild those balancers one belt per part, or take them apart, and turn it off again. This time it stays off, and laying a second belt against a part of a working balancer is refused with the usual red flying text.

Log lines: `[BBB] single-edge: multiple belts per part turned OFF; N standing balancers were built that way, so the flip is VETOED`, then `[BBB] single-edge: kept multiple belts per part enabled for this save`, a re-queue line, and one `told force ... N pings` per force. No `torn down cluster` and no `spilled` in that window, and no `[BBB] error:` anywhere.

## The demo scenes (x = 56)

Five saturated scenes in a second column east of the gesture rigs, staged so that the mod portal's animations can be captured again from a known world instead of from a save nobody kept. From north to south:

| scene | shape | parts |
|---|---|---|
| cross | 1 in, 3 out | 5, a plus whose four arms carry one belt each and whose centre carries none |
| compact column | 8 in, 8 out | 16, a 2 by 8 block, the smallest 8-to-8 the rule allows |
| c-shape | 8 in, 8 out | 18, a ten-part spine with two arms |
| c-shape | 8 in, 9 out | 19, the same with one more part on the top arm, which is a 16-port butterfly with loopbacks |
| long run | 8 in, 8 out | 16, a single row taking its inputs from the north and giving its outputs to the south, alternately |

Each one runs saturated from the moment the world is created. Capture with alt-mode off for the plain view and on for the input and output arrows. The 1-to-3 fan-out on a single part that earlier animations showed is not buildable under this rule, because one part cannot carry four belts; the cross is the same read.

## A false alarm to recognise

If a balancer ever compiles on top of ground items (only possible after something else has already littered the tiles), the engine relocates the items during entity placement: items lying on the part tiles are absorbed into the new interfaces' transport lines and ride through the machine to the outputs, conserved, and whatever exceeds the lines' capacity is nudged to the nearest free ground, which is the edge of the existing litter. That reads as fresh spill appearing at the litter's frontier, and it is not: the mod placed nothing on the ground and the guest log carries no spill line in that window. Measured by diffing two autosaves that bracket such a recompile: 204 plates left the part tiles, 89 landed on the frontier ring, all item names conserved.
