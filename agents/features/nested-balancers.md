# A balancer inside another's box (2026-11-15)

**A network's bounding box is not its ownership.** Parts of one force that do not touch orthogonally are two clusters, so a C of parts can stand around an independent balancer, and that balancer's visible interfaces are inside the C's box. Two paths read the box as if it were the cluster, and both destroyed the inner balancer:

- **The teardown.** `teardownNet` swept the visible box and destroyed every linked belt in it, the inner balancer's included, draining their items into the C's carry pool. Nothing rebuilt the inner balancer, because its edge list had not moved, so its fingerprint still matched and the audit reported `drift=0`. Any recompile of the C did it (a belt added or removed at one of its edges).
- **Adoption on load.** `inspectNetwork` counted every interface in the box against the C's edge list. The count could not match, so the C was rebuilt rather than adopted on every mod upgrade, and that rebuild's teardown is the first path.

Reported by a fork (Lawlzer, `fix/concave-balancers-and-local-edits`, 2026-10-27), whose branch also rewrites the merge and edit paths. Only the ownership fix is taken here, re-derived on trunk rather than ported, and with no new saved state.

## The fix

**The partner says whose an interface is.** Every visible interface is linked to a belt in its own network's hidden slot, and the hidden surface is carved on a fixed grid, so the partner's position is a slot number (`slotAt`, compile.go). `teardownNet` sweeps the hidden slot first and the visible box second, so when the visible sweep asks, this network's own interfaces have no partner left, and any linked belt still linked into a different slot is another network's. `foreignInterface` spares only that provable case. No partner, an unreadable one, or one in the network's own slot comes down exactly as before. A network with slot 0 (rebuild-from-world could not follow a partner) spares nothing, as before.

`heldItems` (priority.go) counts the same set the teardown will drain. It runs before anything is swept, when this network's own interfaces still link into `ni.slot`, so the same test separates them.

**Adoption reads the cluster's parts, not its box.** `inspectNetwork` keeps only the interfaces standing on a tile whose part is in this cluster (`index`, then `find`). Every interface stands on the part tile that carries its edge, so this is exact. The slot is read from the first kept interface rather than from whatever the box query listed first.

**What still reads the box, deliberately.** The carry pool's successor test and spill centre (carry.go) are routing geometry rather than ownership, and `reconcileArea` tears down every cluster near its box anyway. `settle.go`'s single-tile sweep is the removed part's own tile.

## Verification

The `nest` rig in M2 (`guest/go/obs/m2/main.go`, `buildNest`) is a fourteen-part C open to the east with an independent two-part 1->1 in its mouth. The C gains an unfed input at tick 900, so it is torn down and rebuilt while the inner one runs, and both must deliver a full belt over the 1800 to 3540 window. Red on trunk before the fix: `nest 1304 0` under `m2`. `assert-upgrade.py` now requires `0 rebuilt`. Its old bound allowed one, which is how the adoption half passed it: red before the fix with `24 networks adopted as they stood, 1 rebuilt` and `nest 1306 0`. The commands and results are in the verification log.

## The field report (GitHub issue 4, 2026-11-06, against 0.3.7)

A train station whose 2x4 balancer had a two-part tail reaching under the end of a 25-part row, and fed that row's two input parts across two one-tile belts. Those two parts stood inside the 2x4's box, so this bug, met through a belt rather than a gap: the row's inputs went dead whenever robots finished the 2x4 after the row (any later compile of the 2x4 is a teardown), relaying a belt beside the row brought them back, and the 0.3.7 update stopped every station at once with items on the ground (the upgrade path, plus what a rebuild then spilled). The blueprint in the issue decodes to exactly that geometry; the screenshots are consistent with it.

M2's `relay` rig is that station cut down. Red with the fix's code reverted (`relay 0 0` under `m2`; `30 adopted, 2 rebuilt` and `relay 0 0` under `upg`), green on trunk. A one-off third leg, not in the estate because it needs a second guest build: a save written by the fix-reverted guest with the relay already broken at create, loaded by the shipped 0.3.11 package. The update repairs it: `31 networks adopted as they stood, 1 rebuilt` (the broken one; `creates=11`, a 2->2) and `relay 1306 1306` afterwards. So a reporter's already-broken stations come back on updating, with no relaying.
