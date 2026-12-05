# `univ` -- `test/assert-univ.py`, the universal part stays even where the ordinary one does not

The nineteenth suite, base only. Every rig is express belt, fed and drained by the observer itself (`guest/go/obs/univ`): a fed input's first tile gets one item at the back of each lane whenever there is room, an open output's last tile is counted and cleared every tick, a slow one every 32nd tick, a blocked one never. Every port is counted per 600-tick window, so a full belt is 450. Assertions read the windows from tick 1200 to 4800. The benchmark phase loads the save as an UPGRADE (`bump_build`), so the rebuild-from-world has to find the universal parts by name and adopt their networks.

It answers the same on either engine: on Factorio 2.0.77 (2026-12-04, a `release/2.0` recut of `feat/universal-part`) its create and run logs match the 2.1.24 run line for line, heap, stats and timing lines masked.

| rig | what it is | what is asserted |
|---|---|---|
| `ublk` / `oblk` | 4->4, one input fed, the third output blocked (GennP's report) | the three open outputs within 6 of each other and at least 140 (measured 150, 150, 150); the control's fourth output at least 1.5x its first (112, 112, 224) |
| `uidle` / `oidle` | 4->2, three inputs fed, one idle, the outputs the bottleneck | the three drawn within 6 and at least 290 (300 each); the control draws one of them 150 or more harder (224, 224, 450) |
| `uslow` / `oslow` | 2->3, both fed, the middle output slow | the two fast outputs within 6 and at least 350 (375, 375); the slow one at least 140 (it is cleared every 32nd tick, 18 or 19 times a window, so 144 or 152, and that is what it gets on both arms); the control's fast outputs differ by 100 or more (450, 300) |
| `unm` | 6->4, all fed | inputs within 6 (300 each), every output full |
| `unmb` | 6->4, all fed, the second output blocked | inputs within 6 (225 each), the other three outputs full. No control: an ordinary 6->4 with that output blocked was measured drawing 225 each too |
| `udraw` | 3->4, all fed, the second and fourth outputs blocked (n<m backed up) | inputs within 6 and at least 290 (300, 300, 300), the blocked two at 0, the open two within 5 of 450 (450, 450) |
| `ujam` | 5->3 with every output blocked, so it fills; at tick 2400 its idle fifth input is turned into an open output (a 4->4, half the lines) | the network fills inside the fourth window; one took-back line and one delay-line line, every item that did not fit kept; fed before the turn = taken back + kept + 96 on the rig's own belts, exactly (1628 = 688 + 844 + 96); no blocked output delivers after; the new output runs full after its first window and delivers 400 or more beyond what is fed while the network empties; no item on the ground in its band |
| `uadj` / `uladj` / `uuadj` | a universal part beside an ordinary / a lane-keeping / a universal part, a belt into the first and out of the second | the first two deliver nothing; the last delivers 3000 or more |
| `ufrep` | an ordinary 1->1 whose two parts are script-fast-replaced by universal parts at tick 600 and back at 1800 | the kinds standing at 600, 1800 and 4800, and the sink keeps filling after each swap. A script's replace spills what the cluster losing its last part held (6 items a swap), so its band is the one place items may lie, never more than the spill lines say |
| `ufref` | a universal 1->1 of the second force touching nothing; at tick 600 a second belt into its input part from the north | refused with its network standing, and running through the force merge: 600 or more between the belt and the merge, 1800 or more after it (402, 1302, 3552); nothing on the ground |
| `uprio` / `oprio` | the remote priority call at tick 5 | refused on the universal part with its alert, accepted on the ordinary one |
| `uover` | a universal column of 32 inputs (one fed) and one output; at tick 600 a 33rd input belt | refused before the teardown (`universal with 33 inputs and 1 outputs, over its limit of 32 a side`), and it delivers 1000 or more after |
| `umerge` (`umergeA`, `umergeB`) | two universal 17->1 columns (one input fed each), bridged at tick 900 | refused (`34 inputs and 2 outputs`), and both deliver 1000 or more after (2188, 2187) |
| `uup` (`umergeC`, `umergeD`) | umerge again, C fed iron and D fed copper, D's column one row lower under an edgeless head part placed after it (so it is D's first node after the upgrade); bridged during `--create` right after the `t0` audit, so the save carries one cluster with two networks under it into the upgrade; the bridge destroyed at tick 2700 | the create log refuses it once (`34 inputs and 2 outputs`); the run log refuses it twice more (the rebuild's own compile, logged and requeued, and the re-judge on the next flush); each column 500 or more before the split and 1000 or more after it (1118 taken back into each half at the split, 2139 and 2141 by the end); C delivers no copper and D no iron over the whole run (2139 iron, 2141 copper) |
| `ufm` (`umergeE`, `umergeF`) | two universal 17->1 columns on adjacent rows, one per force, so `merge_forces` at tick 1800 makes them one 34->2 | refused like `umerge`, and each column 1500 or more over the run (2188, 2188); nothing on the ground |
| `ufor` | two universal 1->1s on adjacent tiles, one per force, iron into one and copper into the other; `merge_forces` at tick 1800 | before, each sink gets only its own item; after, both get both; `22 parts remapped` (ufor's two, ufm's eighteen and ufref's two) |

Plus: the rebuild reads `248 parts, 27 clusters (22 networks adopted, 5 rebuilt)` (the four one-sided clusters have no network; uup's is rebuilt, not adopted, because the upgrade meets two networks under it), and the final audit `clusters=25 parts=248 nets=23 drift=4 unbuilt=0 refused=4` (uover, umerge, ufm and ufref refused with their networks standing; umerge's and ufm's two networks each both count; uup is not among them because its bridge is gone). The run's over-limit refusals are exactly (34,2), (34,2), (33,1), (34,2), (34,2) in that order: uup twice, uover, umerge, ufm. The cluster and part counts are written into the script, not read off the guest. The layout is 318 rows on a surface whose usable span is 340; the observer stops with a fatal line if it grows past that. Ground: 0 everywhere but ufrep, whose scripted swaps spill 9 in all.

What it measures beside the assertions: `uover` and `umerge`, a 32->1 and a 17->1 fed one belt each, warm up slowly (38 to 40, 148 to 151, 228 to 233, then 282, 323, 355, 380 and 398 to 402 a window), because what a blocked output does not take goes round again.

Red proofs, 2026-12-03, 2.1.24, each in its own copy of the tree:

- `planKind` always `KindPlain` (the universal part builds the ordinary network): `ublk`, `uidle` and `uslow` read exactly their controls' numbers, no over-limit refusal is logged, and the audit reads `nets=16 drift=0 refused=0`.
- `registerPartsOn` scanning only the first two kinds (the upgrade's rebuild never sees a universal part): every universal rig delivers nothing.
- `DelayRoom` measuring a universal network as a plain one: the turn's delay lines are laid over the network, and the run fails on `[BBB] error: create_entity returned nil for a delay line's bbb-linked-belt`.
- `setPartPriority`'s universal refusal skipped: `uprio` is accepted and no refusal is logged.
- The force merge's remap keeping `laneBit` and dropping `univBit`: the second force's part comes over as an ordinary part, so `ufor` stays two balancers (sink 1 gets copper only, 2246) and the audit reads 21 clusters, not 20.

Red proofs, 2026-12-04, 2.1.24, for three defects an Opus review found in code the ordinary and lane-keeping parts share (see [`agents/features/universal-part.md`](../../features/universal-part.md)):

- `keepStranded` taken out of `sweepOrphanSlots` (the upgrade keeps one network per cluster and sweeps the other as an orphan): 1025 entities swept, items and all, and `umergeD` delivers 0 for the rest of the run.
- `onForcesMerged` in its old order, `flushDead()` before the remap (the merge tears both networks down, then refuses the 34->2): `spilled 894 items` beside each column, and both end the run at 434 delivered against 2188 on the fixed guest.
- `univRow` pairing input k with consecutive rows rather than with a return in its first splitter: `uidle` fails (225, 225, 450); `udraw` stays even, so its own assertion was not shown able to fail.

And from the second review, the same day:

- `keepStranded` leaving the cluster's own network under the root with the whole cluster's box, and `reclaimStranded` without the hand-over (the first cut of the fix above), on the rebuilt `uup`: at the split D's root takes back 1677 items, its own 1118 and 559 of C's, and D delivers 296 iron; C ends at 1816.
- `onForcesMerged` tearing down every source-force cluster: `ufref` is torn down at the merge, refused again, and 10 items spill; it delivers 1302 by the merge and 1318 by the end, and the final audit reads `nets=22 drift=3`.
