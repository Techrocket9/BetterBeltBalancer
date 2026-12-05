#!/usr/bin/env python3
"""Assert that the universal part stays even where the ordinary part does not.

    python3 test/assert-univ.py create.log run.log

Every rig is an express belt fed and drained by the observer itself, one item
per lane per tick, and its ports are counted every 600 ticks
(guest/go/obs/univ/main.go). A full belt is 450 items a window. What is
asserted, over the windows from tick 1200 on (the first window is the warm-up):

  * BLOCKED OUTPUT (`ublk`, GennP's report): one input into a 4->4 whose third
    output is blocked. The three open outputs take a third each; the ordinary
    control `oblk` gives the fourth output twice what it gives the first two.
  * IDLE INPUT (`uidle`): a 4->2 with three inputs fed and the outputs the
    bottleneck. The three are drawn alike; `oidle` draws one of them full and
    the other two at half.
  * SLOW OUTPUT (`uslow`): a 2->3 whose middle output is cleared every 32nd
    tick. It gets all it can take and the two fast outputs take equal shares;
    `oslow` gives one of them everything it can carry and the other the rest.
  * MORE INPUTS THAN OUTPUTS (`unm`, `unmb`): a 6->4, all fed, which the
    universal network builds as 6->6 with two outputs blocked for good. The six
    inputs are drawn alike, with every output open and with one blocked. There
    is no ordinary control: an ordinary 6->4 with that output blocked was
    measured drawing its inputs alike as well.
  * FEWER INPUTS THAN OUTPUTS, BACKED UP (`udraw`): a 3->4, all fed, with two
    outputs blocked. The open two run full and the three inputs are drawn
    alike.
  * A JAMMED NETWORK SHRUNK (`ujam`): a 5->3 with every output blocked fills,
    then its idle fifth input is turned into an open output, which makes a 4->4
    network half the size. Every item the old network held is accounted for
    (taken back, or kept on delay lines, or standing on the rig's own belts),
    none reaches the ground, and the open output then delivers more than the
    input feeds while the network empties.
  * THE KINDS ARE KEPT APART: a universal part beside an ordinary or a
    lane-keeping one is two balancers (`uadj`, `uladj` deliver nothing); two
    universal parts are one (`uuadj` delivers). `ufrep`'s two parts are
    script-fast-replaced by universal parts and back, and it keeps delivering.
  * PRIORITY IS REFUSED on a universal part (`uprio`), with its alert, and
    accepted on the ordinary control (`oprio`).
  * 32 A SIDE: a 33rd input on `uover` and a merge of two 17->1s into 34->2
    (`umerge`) are refused before the teardown, and every balancer involved
    keeps delivering.
  * FORCES: two universal 1->1s of two forces stay two balancers, and after
    merge_forces they are one (`ufor`: each sink then gets both items). Two
    17->1s of two forces on adjacent rows (`ufm`) become one 34->2 at the same
    merge, which is refused before either network comes down.
  * THE UPGRADE: the benchmark phase loads as an upgrade, and the rebuild
    adopts every standing universal network by name. `uup` is umerge refused
    inside on_init, so the upgrade meets one cluster with two networks under
    it: both are kept (not swept as an orphan), both columns keep delivering,
    and the cluster is refused again rather than adopted. Its bridge is
    destroyed at tick 2700 and both columns keep delivering, nothing spilled.
  * The final audit: the two refused clusters drifted (their old networks
    still stand, which is the point) and nothing else did.
"""

import re
import sys

# --- the observer's lines ----------------------------------------------------
LINE = re.compile(r"\[BBB-UNIV\] (.*)$")
RATE = re.compile(r"^rate rig=(\S+) w=(\d+) in=([\d,]*) out=([\d,]*)$")
FLAG = re.compile(r"^flag rig=(\S+) accepted=(\S+)$")
ADJ = re.compile(r"^adj rig=(\S+) delivered=(\d+)$")
FORCES = re.compile(r"^forces phase=(\d) sink=(\d) iron=(\d+) copper=(\d+)$")
GROUND = re.compile(r"^ground band=(\S+) items=(\d+)$")
FREP = re.compile(r"^ufrep tick=(\d+) universal=(\d+) ordinary=(\d+) delivered=(\d+)$")
OVERADD = re.compile(r"^over-add tick=(\d+) delivered=(\d+)$")
BRIDGED = re.compile(r"^bridged tick=(\d+) delivered=(\d+),(\d+)$")
SPLIT = re.compile(r"^split tick=(\d+) delivered=(\d+),(\d+)$")
ITEMS = re.compile(r"^items rig=(\S+) iron=(\d+) copper=(\d+)$")
REFADD = re.compile(r"^ref-add tick=(\d+) delivered=(\d+)$")
FMERGE = re.compile(r"^forces merged tick=(\d+) ufref=(\d+)$")
TURNED = re.compile(r"^turned rig=ujam tick=(\d+)$")

# --- the mod's own lines -----------------------------------------------------
PRIO_REFUSED = re.compile(
    r"\[BBB\] alert: priority refused for cluster \d+ at part -?\d+,-?\d+: "
    r"the part is universal")
OVER = re.compile(
    r"\[BBB\] alert: cluster \d+ is universal with (\d+) inputs and (\d+) outputs, "
    r"over its limit of 32 a side; refused BEFORE the teardown")
TOOK = re.compile(r"\[BBB\] cluster \d+ took back (\d+) items into its new network, "
                  r"(\d+) would not fit")
KEPT = re.compile(r"\[BBB\] cluster \d+ kept (\d+) more items on (\d+) delay lines?")
SPILL = re.compile(r"\[BBB\] spilled (\d+) items beside cluster")
MERGED = re.compile(r"\[BBB\] forces merged: \d+ -> \d+, (\d+) parts remapped")
AUDIT = re.compile(r"\[BBB\] audit clusters=(\d+) parts=(\d+) nets=(\d+) drift=(\d+) "
                   r"unbuilt=(\d+) refused=(\d+)")
REBUILT = re.compile(
    r"\[BBB\] rebuilt from world: (\d+) surfaces, (\d+) parts, (\d+) clusters "
    r"\((\d+) networks adopted, (\d+) rebuilt\)")

# THE WORLD, WRITTEN DOWN HERE rather than read off the guest (assert-prio.py
# says why). Thirteen two-wide blocks (92 parts), the three adjacency pairs
# (6), uover's column (34), umerge's two columns of 18 (36), uup's two columns,
# D's edgeless head and its bridge (38), ufm's two columns (36), ufor's four and
# ufref's two: 248 parts in 27 clusters, of which uadj and uladj are two
# one-sided clusters each. uup is ONE
# cluster at the upgrade, with two networks standing under it: it is not
# adopted, and its compile refuses it again without a teardown, so the rebuild
# line counts it as rebuilt.
PARTS, CLUSTERS, ONE_SIDED = 248, 27, 4
ADOPTED, REBUILT_N = CLUSTERS - ONE_SIDED - 1, ONE_SIDED + 1
# By the end umerge's bridge has added a part and uup's has gone; the force
# merge has made ufor's two clusters one and ufm's two one, umerge's bridge
# has made its two one, and uup is two again. umerge's and ufm's two networks
# each still stand under one cluster, so each counts once more than its
# cluster.
PARTS_END, CLUSTERS_END = PARTS, CLUSTERS - 2
NETS_END = CLUSTERS_END - ONE_SIDED + 2
REFUSED_END = 4     # uover, umerge, ufm, ufref

FULL = 450          # a full express belt, per 600-tick window
LATE = range(3, 9)  # the windows from tick 1200 to 4800
EVEN = 6            # the most two ports a universal rig keeps alike may differ
# ujam's belts that hold items when it is jammed: the fed input and the three
# blocked outputs, three tiles each, eight items a tile.
UJAM_BELTS = 4 * 3 * 8


def nums(s):
    return [int(x) for x in s.split(",")] if s else []


def read(path):
    with open(path, encoding="utf-8", errors="replace") as f:
        return f.read().splitlines()


def main(create_log, run_log):
    create, run = read(create_log), read(run_log)
    obs_create = [m.group(1) for l in create for m in [LINE.search(l)] if m]
    obs = [m.group(1) for l in run for m in [LINE.search(l)] if m]
    fail = []

    if "init complete" not in obs_create:
        fail.append("the observer never finished building its world")

    rates = {}
    for l in obs:
        m = RATE.match(l)
        if m:
            rates.setdefault(m.group(1), {})[int(m.group(2))] = (nums(m.group(3)),
                                                                 nums(m.group(4)))

    def late(rig):
        got = rates.get(rig, {})
        missing = [w for w in LATE if w not in got]
        if missing:
            fail.append("%s: no rate for windows %s" % (rig, missing))
        return [(w, got[w][0], got[w][1]) for w in LATE if w in got]

    def alike(rig, w, what, vals, floor):
        if max(vals) - min(vals) > EVEN or min(vals) < floor:
            fail.append("%s w=%d: %s %s, want alike within %d and each at least %d"
                        % (rig, w, what, vals, EVEN, floor))

    # Blocked output.
    for w, ins, outs in late("ublk"):
        alike("ublk", w, "open outputs", [outs[0], outs[1], outs[3]], FULL // 3 - 10)
        if outs[2] or ins[0] < FULL - 2:
            fail.append("ublk w=%d: in=%s out=%s; the blocked output takes nothing and "
                        "the one input is drawn full" % (w, ins, outs))
    for w, ins, outs in late("oblk"):
        if outs[3] < outs[0] * 3 // 2:
            fail.append("oblk w=%d: out=%s; the ordinary control came out even, so "
                        "ublk proves nothing" % (w, outs))

    # Idle input.
    for w, ins, outs in late("uidle"):
        alike("uidle", w, "fed inputs", ins[:3], 2 * FULL // 3 - 10)
        if ins[3] or min(outs) < FULL - 5:
            fail.append("uidle w=%d: in=%s out=%s; the idle input gives nothing and "
                        "both outputs run full" % (w, ins, outs))
    for w, ins, outs in late("oidle"):
        if ins[2] - ins[0] < 150:
            fail.append("oidle w=%d: in=%s; the ordinary control drew its inputs "
                        "alike, so uidle proves nothing" % (w, ins))

    # Slow output.
    for w, ins, outs in late("uslow"):
        alike("uslow", w, "fast outputs", [outs[0], outs[2]], 350)
        if min(ins) < FULL - 2:
            fail.append("uslow w=%d: in=%s; both inputs are drawn full" % (w, ins))
        # The slow output is cleared every 32nd tick, eight items at a time:
        # 18 or 19 clearings a window, 144 or 152, which is what it gets (both
        # arms).
        if outs[1] < 140:
            fail.append("uslow w=%d: out=%s; the slow output gets what it can take"
                        % (w, outs))
    for w, ins, outs in late("oslow"):
        if abs(outs[0] - outs[2]) < 100:
            fail.append("oslow w=%d: out=%s; the ordinary control's fast outputs "
                        "came out alike, so uslow proves nothing" % (w, outs))

    # More inputs than outputs.
    for w, ins, outs in late("unm"):
        alike("unm", w, "inputs", ins, 4 * FULL // 6 - 10)
        if min(outs) < FULL - 5:
            fail.append("unm w=%d: out=%s; every output runs full" % (w, outs))
    for w, ins, outs in late("unmb"):
        alike("unmb", w, "inputs", ins, 3 * FULL // 6 - 10)
        if outs[1] or min(outs[0], outs[2], outs[3]) < FULL - 5:
            fail.append("unmb w=%d: out=%s; the blocked output takes nothing and "
                        "the other three run full" % (w, outs))

    # Fewer inputs than outputs, backed up.
    for w, ins, outs in late("udraw"):
        alike("udraw", w, "inputs", ins[:3], 2 * FULL // 3 - 10)
        if outs[1] or outs[3] or min(outs[0], outs[2]) < FULL - 5:
            fail.append("udraw w=%d: out=%s; the blocked outputs take nothing and "
                        "the open two run full" % (w, outs))

    # The jammed network, shrunk.
    turned = [int(m.group(1)) for l in obs for m in [TURNED.match(l)] if m]
    if turned != [2400]:
        fail.append("ujam was turned at ticks %s, want [2400]" % turned)
    jam = rates.get("ujam", {})
    before = [jam[w][0][0] for w in range(1, 5) if w in jam]
    if len(before) != 4 or before[-1] >= FULL:
        fail.append("ujam drew %s before the turn; it must have filled and stopped "
                    "inside the fourth window" % before)
    took = [(int(m.group(1)), int(m.group(2))) for l in run for m in [TOOK.search(l)] if m]
    kept = [(int(m.group(1)), int(m.group(2))) for l in run for m in [KEPT.search(l)] if m]
    if len(took) != 1 or len(kept) != 1:
        fail.append("ujam: took-back lines %s and delay-line lines %s; the turn is the "
                    "one recompile that leaves more than its successor holds"
                    % (took, kept))
    else:
        (back, over), (held, lines) = took[0], kept[0]
        if held != over or lines < 1:
            fail.append("ujam: %d items would not fit and %d were kept on %d delay "
                        "lines; every one of them must be kept" % (over, held, lines))
        if before and back + held + UJAM_BELTS != sum(before):
            fail.append("ujam: fed %d before the turn, but %d taken back, %d kept and "
                        "%d on the rig's belts is %d" % (sum(before), back, held,
                                                         UJAM_BELTS,
                                                         back + held + UJAM_BELTS))
    after = [(jam[w][0][0], jam[w][1]) for w in range(5, 9) if w in jam]
    if len(after) != 4 or any(len(o) != 4 for _, o in after):
        fail.append("ujam: windows after the turn %s; want four, each with four "
                    "outputs" % after)
    else:
        if any(o[0] or o[1] or o[2] for _, o in after):
            fail.append("ujam: a blocked output delivered after the turn: %s" % after)
        if any(o[3] < FULL - 20 for _, o in after[1:]):
            fail.append("ujam: the new output %s; it runs full once the turn's window "
                        "is past" % [o[3] for _, o in after])
        fed, got = sum(i for i, _ in after), sum(o[3] for _, o in after)
        if got < fed + 400:
            fail.append("ujam: after the turn %d fed and %d delivered; what the old "
                        "network held has to come out too" % (fed, got))

    ground = {m.group(1): int(m.group(2)) for l in obs for m in [GROUND.match(l)] if m}
    spilled = sum(int(m.group(1)) for l in run for m in [SPILL.search(l)] if m)
    if set(ground) != {"ujam", "ufrep", "rest"}:
        fail.append("ground bands reported: %s" % sorted(ground))
    elif ground["ujam"] or ground["rest"] or ground["ufrep"] > spilled:
        fail.append("ground: %s with %d items spilled; nothing may lie beside ujam or "
                    "anywhere but ufrep, whose scripted swaps spill" % (ground, spilled))

    # The kinds are kept apart.
    adj = {m.group(1): int(m.group(2)) for l in obs for m in [ADJ.match(l)] if m}
    if adj.get("uadj") != 0 or adj.get("uladj") != 0:
        fail.append("adjacent kinds delivered %s; a universal part beside an ordinary "
                    "or lane-keeping one is two balancers, so nothing gets through"
                    % adj)
    if adj.get("uuadj", 0) < 3000:
        fail.append("uuadj delivered %s; two universal parts are one balancer"
                    % adj.get("uuadj"))
    frep = [tuple(int(m.group(i)) for i in range(1, 5)) for l in obs
            for m in [FREP.match(l)] if m]
    if [f[:3] for f in frep] != [(600, 2, 0), (1800, 0, 2), (4800, 0, 2)]:
        fail.append("ufrep (tick, universal, ordinary): %s, want universal at 600 "
                    "and ordinary at 1800 and 4800" % [f[:3] for f in frep])
    elif not (frep[0][3] > 300 and frep[1][3] > frep[0][3] + 400
              and frep[2][3] > frep[1][3] + 1000):
        fail.append("ufrep delivered %s by those ticks; it must keep delivering "
                    "after each swap" % [f[3] for f in frep])

    # Priority.
    flags = {m.group(1): m.group(2) for l in obs for m in [FLAG.match(l)] if m}
    if flags != {"uprio": "false", "oprio": "true"}:
        fail.append("priority flags accepted: %s; want refused on the universal part "
                    "and accepted on the ordinary one" % flags)
    if sum(1 for l in run if PRIO_REFUSED.search(l)) != 1:
        fail.append("the universal part's priority refusal was not logged once")

    # 32 a side.
    over = [(int(m.group(1)), int(m.group(2))) for l in run for m in [OVER.search(l)] if m]
    # uup's first: the rebuild's compile refuses it without a word to anybody
    # and requeues it, and the first ordinary flush refuses it again and speaks
    # (lifecycle.go, rebuildingFromWorld). Then uover's, umerge's and ufm's.
    if over != [(34, 2), (34, 2), (33, 1), (34, 2), (34, 2)]:
        fail.append("over-limit refusals %s, want uup's 34->2 twice over the upgrade, "
                    "then uover's 33->1, umerge's 34->2 and ufm's 34->2" % over)
    add = [(int(m.group(1)), int(m.group(2))) for l in obs for m in [OVERADD.match(l)] if m]
    brg = [tuple(int(m.group(i)) for i in range(1, 4)) for l in obs
           for m in [BRIDGED.match(l)] if m]
    tot = {}
    for l in obs:
        m = re.match(r"^total rig=(\S+) in=([\d,]*) out=([\d,]*)$", l)
        if m:
            tot[m.group(1)] = (nums(m.group(2)), nums(m.group(3)))
    if len(add) != 1 or "uover" not in tot or tot["uover"][1][0] < add[0][1] + 1000:
        fail.append("uover: %s delivered at the refusal and %s by the end; it keeps "
                    "running" % (add, tot.get("uover")))
    if len(brg) != 1 or any(tot.get(r, ([], [0]))[1][0] < brg[0][i] + 1000
                            for i, r in ((1, "umergeA"), (2, "umergeB"))):
        fail.append("umerge: %s delivered at the bridge and %s, %s by the end; both "
                    "keep running" % (brg, tot.get("umergeA"), tot.get("umergeB")))

    # Forces.
    forces = {(int(m.group(1)), int(m.group(2))): (int(m.group(3)), int(m.group(4)))
              for l in obs for m in [FORCES.match(l)] if m}
    a0, b0 = forces.get((0, 0), (0, 1)), forces.get((0, 1), (1, 0))
    if not (a0[0] and not a0[1] and b0[1] and not b0[0]):
        fail.append("ufor before the merge: sinks got %s and %s (iron, copper); each "
                    "force's balancer carries only its own item" % (a0, b0))
    for s in (0, 1):
        got = forces.get((1, s), (0, 0))
        if not got[0] or not got[1]:
            fail.append("ufor after the merge: sink %d got %s (iron, copper); one "
                        "balancer feeds both items to both sinks" % (s, got))
    merged = [int(m.group(1)) for l in run for m in [MERGED.search(l)] if m]
    if merged != [22]:
        fail.append("forces-merged lines report %s parts remapped; the second force "
                    "has ufor's two universal parts, ufm's eighteen and ufref's two"
                    % merged)
    # ufref: refused at tick 600 by a second belt into one part, its network
    # standing, and touching nothing of the surviving force at the merge. The
    # merge must leave it standing (before 2026-12-04 it tore it down, the
    # compile refused it again, and what it held spilled).
    radd = [int(m.group(2)) for l in obs for m in [REFADD.match(l)] if m]
    fm = [int(m.group(2)) for l in obs for m in [FMERGE.match(l)] if m]
    rend = tot.get("ufref", ([], [0]))[1][0]
    if len(radd) != 1 or len(fm) != 1:
        fail.append("ufref: %d second belts and %d force merges, want one each"
                    % (len(radd), len(fm)))
    # A full belt is 0.75 items a tick: 900 between tick 600 and the merge at
    # 1800, and 2250 from there to the end.
    elif fm[0] < radd[0] + 600 or rend < fm[0] + 1800:
        fail.append("ufref: delivered %d at its refusal, %d at the merge and %d by "
                    "the end; a refused balancer keeps running through both"
                    % (radd[0], fm[0], rend))
    # ufm: the merge makes one 34->2, which is refused BEFORE the teardown, so
    # both columns keep running on the networks they had (about 2190 each over
    # the run; torn down at tick 1800 they stop near 420). Nothing spilled is
    # the rest band's ground count, asserted above.
    for r in ("umergeE", "umergeF"):
        if tot.get(r, ([], [0]))[1][0] < 1500:
            fail.append("ufm: %s delivered %s over the run; a force merge past 32 a "
                        "side leaves both networks running" % (r, tot.get(r)))

    # The upgrade.
    rb = [tuple(int(m.group(i)) for i in range(2, 6)) for l in run
          for m in [REBUILT.search(l)] if m]
    want = (PARTS, CLUSTERS, ADOPTED, REBUILT_N)
    if rb != [want]:
        fail.append("rebuilds (parts, clusters, adopted, rebuilt) %s, want [%s]: every "
                    "standing network adopted but uup's, and the one-sided clusters, "
                    "which have none, rebuilt" % (rb, want))

    # uup: refused inside on_init, upgraded with both networks standing, and
    # both columns still delivering. Before the fix the rebuild kept one slot
    # per cluster and swept the other as an orphan, items and all.
    upover = [(int(m.group(1)), int(m.group(2))) for l in create
              for m in [OVER.search(l)] if m]
    if upover != [(34, 2)]:
        fail.append("create-phase refusals %s, want uup's 34->2 once" % upover)
    split = [tuple(int(m.group(i)) for i in range(1, 4)) for l in obs
             for m in [SPLIT.match(l)] if m]
    if len(split) != 1:
        fail.append("uup's bridge was destroyed %d times, want once" % len(split))
    else:
        for i, r in ((1, "umergeC"), (2, "umergeD")):
            at, end = split[0][i], tot.get(r, ([], [0]))[1][0]
            # A 17->1 fed one belt is still warming up (872 by tick 2700,
            # measured); a column whose network was swept delivers nothing.
            if at < 500:
                fail.append("uup: %s delivered %d before the split; a refused "
                            "merge's two networks both survive the upgrade" % (r, at))
            if end < at + 1000:
                fail.append("uup: %s delivered %d at the split and %d by the end; "
                            "each column keeps running as its own balancer"
                            % (r, at, end))
    # And each column delivers only its own item, before the split and after
    # it: C is fed iron and D copper. The split rebuilds both halves, and what
    # each network held must go back into that half and no other.
    items = {m.group(1): (int(m.group(2)), int(m.group(3))) for l in obs
             for m in [ITEMS.match(l)] if m}
    c, d = items.get("umergeC"), items.get("umergeD")
    if c is None or d is None:
        fail.append("uup: no item counts for umergeC and umergeD")
    elif c[1] or d[0] or not c[0] or not d[1]:
        fail.append("uup: umergeC delivered %d iron and %d copper, umergeD %d iron "
                    "and %d copper; each half keeps its own items" % (c + d))

    # The final audit.
    audits = [tuple(int(m.group(i)) for i in range(1, 7)) for l in run
              for m in [AUDIT.search(l)] if m]
    want = (CLUSTERS_END, PARTS_END, NETS_END, REFUSED_END, 0, REFUSED_END)
    if not audits or audits[-1] != want:
        fail.append("final audit (clusters, parts, nets, drift, unbuilt, refused) %s, "
                    "want %s: uover, umerge, ufm and ufref refused with their "
                    "networks standing, uup two balancers again"
                    % (audits[-1] if audits else None, want))

    if fail:
        print("univ: FAIL")
        for f in fail:
            print("  " + f)
        return 1
    print("univ: ok -- blocked, idle, slow and n>m rigs even against their ordinary "
          "controls; ujam took back %s; kinds, priority, the 32 bound, forces and "
          "the upgrade as required" % (took,))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1], sys.argv[2]))
