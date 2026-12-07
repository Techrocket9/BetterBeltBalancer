#!/usr/bin/env python3
"""Assert the compiled network's behaviour from Factorio's own log.

The test mod logs what each output chest held at tick 1800 and tick 3540 and
nothing else; every judgement is here. Rates are measured over the WINDOW
between the two samples rather than from zero, because a balancer has a pipeline
(several linked-belt hops at ~32 items of fill each) and the items sitting in it
at tick 1800 would otherwise read as throughput the balancer never delivered.

`ctrl` is a bare express belt run under the same conditions in the same save. It
is the yardstick: "full throughput" means each output matches what one saturated
express belt delivered in the same window, as measured by the engine, not by
arithmetic on a number off a wiki.

    python3 test/assert-m2.py create.log run.log
"""

import re
import sys

SAMPLE = re.compile(r"\[BBB-M2\] t=(\d+) rig=(\w+) out=\[([-\d ]*)\]")
LOSS = re.compile(r"\[BBB-M2\] loss before=(\d+) after=(\d+) returned=(-?\d+)")
RETURNED = re.compile(r"\[BBB\] torn down cluster \d+, returned (\d+) items")
TOOKBACK = re.compile(r"\[BBB\] cluster \d+ took back (\d+) items")
COMPILED = re.compile(
    r"\[BBB\] compiled cluster (\d+) (\d+)->(\d+) over (\d+) ports, (\d+) entities"
)
TIMING = re.compile(r"\[BBB-M2\] timing (.+?) Duration: ([\d.]+)ms")
LANE = re.compile(r"\[BBB-M2\] lane t=(\d+) out=(\d+) left=(\d+) right=(\d+)")
CURVELANE = re.compile(
    r"\[BBB-M2\] curvelane t=(\d+) out=(\d+) left=(\d+) right=(\d+)")
AUDIT = re.compile(
    r"\[BBB\] audit clusters=(\d+) parts=(\d+) nets=(\d+) drift=(\d+) unbuilt=(\d+)"
    r"(?: refused=(\d+))?")
SEDGE_REFUSED = re.compile(
    r"\[BBB\] alert: cluster (\d+) has (\d+) parts? carrying more than one belt")
CURVEFLIP = re.compile(
    r"\[BBB-M2\] curveflip tag=(\w+) wanted=(\w+) accepted=(\w+) value=(\w+)")
CURVERULE = re.compile(
    r"\[BBB\] curved exits: a belt across a balancer's face is (.+?); "
    r"(\d+) clusters re-queued")
TORNDOWN = re.compile(r"\[BBB\] torn down cluster (\d+), returned (\d+) items")
SPILLED = re.compile(r"\[BBB\] spilled (\d+) items beside cluster (\d+)")
GROW = re.compile(r"\[BBB-M2\] grow rig=(\w+) output (\d+) added at tick (\d+)")
NOFIT = re.compile(
    r"\[BBB\] cluster (\d+) took back (\d+) items into its new network, "
    r"(\d+) would not fit")
KEPT = re.compile(
    r"\[BBB\] cluster (\d+) kept (\d+) more items on (\d+) delay lines?")
JAM = re.compile(r"\[BBB-M2\] jam (drop|restore) at tick (\d+)")
BARE_3TO3 = 42  # entities of a 3->3 with no delay line on it

T0, T1 = 1800, 3540

# The curve-setting band's four report ticks: the 400-tick window with the rule
# OFF, and the 400-tick window after it comes back. See the schedule at the
# bottom of guest/go/obs/m2/main.go for why the second one does not open behind
# the rebuild that produced it.
OFF0, OFF1 = 3620, 4020
ON0, ON1 = 4260, 4660

# What the rigs BUILD, written down here rather than read off the guest's own
# summary. Twenty-five clusters, two columns of parts per row -- see the layout
# block at the top of guest/go/obs/m2/main.go. The last two are the curve band:
# `curve`, a 2->2 over four parts, and `sload`, a 1->1 over two with a third
# edgeless part carrying the belt that must NOT become a port. The nest band
# adds two more: a fourteen-part C and the two-part balancer inside it, and
# `relay` two more, a ten-part balancer feeding a four-part one. The two
# 6->4 rigs in the shape band are twelve parts each, and the grow band's 8->7
# is sixteen and its two 3->2s six each.
#
# It is a statement about the SAVE and not about the compiler, which is the
# whole reason it is a constant: a rig that quietly lost a row, or that was
# rebuilt one column wide in the old multi-edge idiom, moves this number, and
# nothing the guest reports about itself could say so.
WANT_CLUSTERS, WANT_PARTS = 32, 245

# Every profiler window this suite is supposed to publish, by its LABEL.
#
# See the timing block at the bottom of this file for why these are asserted
# rather than merely printed. Written down here for the same reason
# WANT_CLUSTERS is: it is a statement about what the observer is supposed to
# MEASURE, and nothing the observer reports about itself could say that one of
# these went missing.
WANT_TIMINGS = [
    "raw 32 create_entity on the hidden surface",
    "raw find_entities_filtered (N hits)",
    "idle tick pair, nothing pending",
    "sat4 teardown+rebuild(-1 input)",
    "sat4 teardown+rebuild(full)",
    "sat8 teardown+rebuild(-1 input)",
    "sat8 teardown+rebuild(full)",
    "loss recompile (audit-forced, whole-save re-classification)",
]

# rig -> (live outputs, what the total should be in units of one saturated belt,
#         how much spread between live outputs is allowed)
#
# The spread bound is a FRACTION of the mean over the window. A physical splitter
# balancer is exact up to the granularity of an item, and each window carries
# ~1300 items per output, so 1% is loose by an order of magnitude and still
# catches anything structurally wrong -- a mis-wired stage shows up as 2:1, not
# as 1.005:1.
EXPECT = [
    #  rig       live  belts-in  spread
    ("sat4", 4, 4.0, 0.01),
    ("sat8", 8, 8.0, 0.01),
    # 3 inputs spread over 5 outputs: each gets 3/5 of a belt, and the point is
    # that P=8 with loopbacks on the spare ports loses none of it.
    ("a3to5", 5, 3.0, 0.01),
    # 4 inputs into 1 output: the output is the bottleneck, so it runs full and
    # the three spare ports dead-end without disturbing it.
    ("a4to1", 1, 1.0, 0.01),
    # ONE input feeding four outputs. The case that kills chest designs --
    # Techrocket9 measured one output draining >9,000 items while its peers got
    # ~80 on the loaders-into-a-shared-chest approach.
    ("starve", 4, 1.0, 0.02),
    # Three live outputs; the fourth has nowhere to go and must neither drag the
    # others down nor unbalance them.
    ("block", 3, 3.0, 0.01),
    # Three inputs until tick 900, four after. The window is entirely after the
    # recompile, so this asks: did the rebuilt network come back at full rate?
    ("regrow", 4, 4.0, 0.01),
    # Parts on one surface, network on another, feed and drain on the first.
    ("xsurf", 4, 4.0, 0.01),
    # --- the grow band -----------------------------------------------------
    # 8->7 and 3->2, saturated and therefore backed up, each given one more
    # OUTPUT at tick 900. The window is after it: the 8->8 and the 3->3 they
    # became must run every output at a full belt. What the edit did with the
    # items the smaller network could not take back is asserted below.
    ("g8to7", 8, 8.0, 0.01),
    ("g3to2", 3, 3.0, 0.01),

    # --- the shape band ----------------------------------------------------
    # The smallest square shape that is not a power of two: P=4 with one
    # loopback. plan.PropagateLoop puts every row at S/max(N,M) = 1 belt.
    ("sq3", 3, 3.0, 0.01),
    # 2 in, 3 out: P=4, one loopback, and every output gets 2/3 of a belt.
    ("a2to3", 3, 2.0, 0.01),
    # 5 in, 3 out, saturated. Built plain this shape had TWO DEAD-ENDED output
    # ports, and a dead end backs up, blocks its splitter's other side and
    # re-routes the flow -- a saturation nonlinearity, exact here because the
    # three real ports are the only way out. Since spreads it is the priority
    # construction with an empty priority tier: three outputs, one full belt
    # each, the same claim of a different network.
    ("a5to3", 3, 3.0, 0.01),
    # 6 in, 4 out, PARTIAL LOAD: the case a player reported. Built plain, the
    # two outputs sharing a last splitter with a dead-ended spare port took a
    # double share whenever the inputs were not saturated: one input fed gave
    # 1/6, 1/6, 1/3, 1/3 of a belt in the flow model, and six inputs at a third
    # of a belt each gave 1/3, 1/3, 2/3, 2/3. The bound is starve's 2%, for
    # starve's reason: a quarter of a belt is ~330 items a window.
    ("a6to4s", 4, 1.0, 0.02),
    ("a6to4t", 4, 2.0, 0.02),
    # 9 in, 9 out: P=16, four butterfly stages and THREE jumper blocks. Nothing
    # in any suite had ever gone past P=8.
    ("n9m9", 9, 9.0, 0.01),
    # A literal feedback loop: the third output belt curls through the world and
    # comes back into the north face, so the machine is 3->3 and one in and one
    # out are the same belt. In steady state the loop carries L, every output
    # carries (2+L)/3 and the loop's output is its input, so L=1 and each real
    # output is exactly one belt. A network that jams instead of settling reads
    # as a rate collapse here.
    ("fdbk", 2, 2.0, 0.01),

    # --- the edge-type band ------------------------------------------------
    # classifySide keys on the entity's `type`, and until these three rigs
    # existed only "transport-belt" had ever been exercised in a real Factorio.
    # Undergrounds: an output half against the part on the way in, an input half
    # against it on the way out -- both arms of the belt_to_ground_type branch.
    ("uio", 2, 2.0, 0.01),
    # Vanilla express splitters spanning both parts, in and out. A splitter is
    # two tiles wide and each half is its own edge; that was a comment in
    # classifySide and nothing else.
    ("spio", 2, 2.0, 0.01),
    # Loaders directly against the part -- and the first 1->1 network (P=1, no
    # stages at all, five entities) any suite has ever run items through.
    ("lio", 1, 1.0, 0.01),
    # LANE SPLITTERS against the part, and this rig is its own red proof: it was
    # written and run BEFORE the guest could see one, and it delivered **0 0**
    # while every other rig here was green and the audit reported
    # `21 clusters, 20 networks, drift=0 unbuilt=0`. That is the shape the whole
    # band is about -- a belt-connectable family the classifier does not name is
    # SILENTLY not an edge, and a fingerprint over an empty edge list matches
    # the world perfectly, so nothing but a rate can see it.
    #
    # It also took TWO changes, not the one that was obvious. See the note on
    # the audit block at the bottom.
    ("lsio", 2, 2.0, 0.01),

    # --- the curve band ----------------------------------------------------
    # A 2->2 whose two outputs are CORNER belts: one turning north off an east
    # face, one turning east off a south face. A belt across a face used to be
    # nothing at all -- the incumbent's accepted limitation, inherited -- and is
    # an output now, because the engine bends it towards its only perpendicular
    # feeder as soon as we feed it. The claim this row makes is that such a port
    # is a FULL port and that two of them balance: 2.000x at the same 1% bound
    # every straight rig is held to. Whether it really CURVES rather than
    # side-loads is a per-lane question and is asserted below.
    ("curve", 2, 2.0, 0.01),

    # --- the nest band -----------------------------------------------------
    # Two independent 1->1 balancers, one inside the other's bounding box, and
    # the outer one rebuilt at tick 900. The two slots are the outer and the
    # inner output, a full belt each. An inner slot at zero is a teardown that
    # swept the outer box and took the inner interfaces with it; under the `upg`
    # suite it is also an adoption that read the box rather than the parts.
    ("nest", 2, 2.0, 0.01),
    # One balancer feeding another through two one-tile belts, the second one's
    # input parts inside the first one's box, and the first rebuilt at tick 900:
    # the station from GitHub issue 4. The two slots are the second balancer's
    # outputs. Zero is the first one's teardown taking the second one's inputs.
    ("relay", 2, 2.0, 0.01),
]


def read(paths):
    samples, lines = {}, []
    for path in paths:
        with open(path, errors="replace") as f:
            for raw in f:
                lines.append(raw)
                m = SAMPLE.search(raw)
                if m:
                    counts = [int(v) for v in m.group(3).split()]
                    samples.setdefault(m.group(2), {})[int(m.group(1))] = counts
    return samples, lines


def main():
    samples, lines = read(sys.argv[1:])
    fail = []

    if "ctrl" not in samples or T0 not in samples["ctrl"] or T1 not in samples["ctrl"]:
        print("the control belt never reported -- did the test mod run at all?")
        return 1

    belt = samples["ctrl"][T1][0] - samples["ctrl"][T0][0]
    if belt <= 0:
        print("the control belt delivered %d items -- nothing is moving" % belt)
        return 1
    print("one saturated express belt over t=%d..%d: %d items\n" % (T0, T1, belt))

    hdr = "%-8s %-5s %-32s %7s %8s %7s" % (
        "rig", "live", "per-output delta", "total", "vs belt", "spread")
    print(hdr)
    print("-" * len(hdr))

    for rig, live, mult, tol in EXPECT:
        if rig not in samples or T0 not in samples[rig] or T1 not in samples[rig]:
            fail.append("%s: never reported" % rig)
            continue
        a, b = samples[rig][T0], samples[rig][T1]
        deltas = [b[i] - a[i] for i in range(len(b)) if a[i] >= 0 and b[i] >= 0]
        if len(deltas) != live:
            fail.append("%s: %d live outputs, expected %d" % (rig, len(deltas), live))
            continue
        total = sum(deltas)
        mean = total / float(live)
        spread = (max(deltas) - min(deltas)) / mean if mean else 1.0
        ratio = total / float(belt)
        shown = " ".join(str(d) for d in deltas)
        if len(shown) > 32:
            shown = shown[:29] + "..."
        print("%-8s %-5d %-32s %7d %7.3fx %6.2f%%"
              % (rig, live, shown, total, ratio, spread * 100))

        if spread > tol:
            fail.append(
                "%s: outputs spread %.2f%% (%s), over the %.0f%% bound -- the "
                "network is not balancing" % (rig, spread * 100, deltas, tol * 100)
            )
        # Throughput. A balancer that balances perfectly at half rate is still
        # broken, and that is the shape a hidden bottleneck takes.
        if ratio < mult * 0.98:
            fail.append(
                "%s: delivered %.3f belts, expected %.1f -- something in the "
                "network is throttling" % (rig, ratio, mult)
            )
        if ratio > mult * 1.02:
            fail.append(
                "%s: delivered %.3f belts, expected %.1f -- more came out than "
                "went in" % (rig, ratio, mult))

    # --- the rigs whose outputs are not uniform ------------------------------
    #
    # EXPECT's tuple says "every live output should be the same"; these three
    # are interesting precisely because they should not be, so each states its
    # own arithmetic. NOTHING here is allowed to be vague: a bound that would
    # pass on a network that did the wrong thing is worse than no bound.

    def deltas(rig):
        if rig not in samples or T0 not in samples[rig] or T1 not in samples[rig]:
            fail.append("%s: never reported" % rig)
            return None
        a, b = samples[rig][T0], samples[rig][T1]
        return [b[i] - a[i] for i in range(len(b))]

    # tslow: 4 in, 4 out, but the fourth OUTPUT ROW is a normal-tier belt --
    # exactly a third of express, and the sink loader behind it is still
    # express, so the belt is the only limiter. This is a RATE-LIMITED port
    # rather than a dead one, and the claim is that it neither drags the other
    # three down nor unbalances them: a balancer that equalised on the slow
    # port's rate would deliver 4/3 belts in total instead of 10/3.
    d = deltas("tslow")
    if d is not None:
        fast, slow = d[:3], d[3]
        fmean = sum(fast) / 3.0
        fspread = (max(fast) - min(fast)) / fmean if fmean else 1.0
        print("tslow    3 express outputs %s (%.3fx belt each, spread %.2f%%), "
              "1 normal-tier output %d (%.3fx belt)"
              % (fast, fmean / belt, fspread * 100, slow, slow / float(belt)))
        if fspread > 0.01:
            fail.append("tslow: the three express outputs spread %.2f%% (%s) -- a "
                        "rate-limited fourth port must not unbalance the rest"
                        % (fspread * 100, fast))
        if not 0.98 <= fmean / belt <= 1.02:
            fail.append("tslow: each express output delivered %.3f belts, expected "
                        "1.0 -- the balancer throttled itself to the slow port"
                        % (fmean / belt))
        # A normal belt is 0.03125 tiles/tick against express's 0.09375.
        if not 0.98 / 3 <= slow / float(belt) <= 1.02 / 3:
            fail.append("tslow: the normal-tier output delivered %.3f belts, "
                        "expected 1/3 -- that port is not running at its own "
                        "belt's rate" % (slow / float(belt)))

    # pass: a working 2->2 with a belt line running east along the top part's
    # NORTH face. From that face `dir` is north and `back` is south, so an
    # east-facing belt is neither and falls through classifySide: not an edge.
    # The two claims are that the balancer is unaffected and that the passing
    # line loses nothing to it.
    d = deltas("pass")
    if d is not None:
        bal, thru = d[:2], d[2]
        bmean = sum(bal) / 2.0
        bspread = (max(bal) - min(bal)) / bmean if bmean else 1.0
        print("pass     balancer outputs %s (%.3fx belt total, spread %.2f%%), "
              "the line going PAST it %d (%.3fx belt)"
              % (bal, sum(bal) / float(belt), bspread * 100, thru, thru / float(belt)))
        if bspread > 0.01:
            fail.append("pass: balancer outputs spread %.2f%% (%s)"
                        % (bspread * 100, bal))
        if not 1.96 <= sum(bal) / float(belt) <= 2.04:
            fail.append("pass: the balancer delivered %.3f belts, expected 2.0 -- "
                        "a belt merely going past its north face changed it"
                        % (sum(bal) / float(belt)))
        if not 0.98 <= thru / float(belt) <= 1.02:
            fail.append("pass: the line running PAST the cluster delivered %.3f "
                        "belts, expected 1.0 -- the balancer classified it as an "
                        "edge and is taking items out of it" % (thru / float(belt)))

    # lane: THE ONE RIG CHEST TOTALS CANNOT JUDGE.
    #
    # Both inputs are side-loaded, so each is half a belt on ONE lane. A vanilla
    # splitter is lane-PRESERVING, so a network built without the lane-splitter
    # stage delivers all of it on one lane of every output -- at exactly the
    # same rate, into exactly the same chests. What separates the two is where
    # the items are STANDING, which is why the test mod logs per-lane occupancy.
    #
    # RED-PROVEN, and the numbers are the point. With plan.go's head section
    # building a ProtoBelt where it builds a ProtoLaneSplitter -- one token,
    # same op count, same positions -- both outputs go from left=30 right=30
    # over five samples to left=60 right=0, and these two assertions are the
    # ONLY thing in the whole suite that fails. The chests are untouched:
    # 653 653 and 1.000x belt in both arms, to the item. That is the claim.
    d = deltas("lane")
    if d is not None:
        total = sum(d)
        print("lane     side-loaded inputs (half a belt each, one lane): outputs "
              "%s, %.3fx belt total" % (d, total / float(belt)))
        if not 0.98 <= total / float(belt) <= 1.02:
            fail.append("lane: delivered %.3f belts, expected 1.0 (two inputs of "
                        "half a belt each) -- the side-loading is not producing "
                        "the feed this rig is about" % (total / float(belt)))
    lanes = {}
    for raw in lines:
        m = LANE.search(raw)
        if m:
            lanes.setdefault(int(m.group(2)), []).append(
                (int(m.group(1)), int(m.group(3)), int(m.group(4))))
    if not lanes:
        fail.append("lane: no per-lane sample was ever logged, so the lane-"
                    "fidelity claim is untested -- chest totals cannot see it")
    for out in sorted(lanes):
        rows = lanes[out]
        left = sum(l for _, l, _ in rows)
        right = sum(r for _, _, r in rows)
        both = sum(1 for _, l, r in rows if l > 0 and r > 0)
        print("         output %d over %d samples: left=%d right=%d, both lanes "
              "occupied on %d of them" % (out, len(rows), left, right, both))
        if left == 0 or right == 0:
            fail.append(
                "lane: output %d had %d items on its left lane and %d on its "
                "right over %d samples. A one-lane feed came out on one lane: "
                "the lane-splitter stage is not doing its job, and no chest "
                "total in this suite can see it" % (out, left, right, len(rows)))
            continue
        if both < len(rows) - 1:
            fail.append(
                "lane: output %d had both lanes occupied on only %d of %d "
                "samples -- the lanes are not being kept fed" % (out, both, len(rows)))
        minority = min(left, right) / float(left + right)
        if minority < 0.2:
            fail.append(
                "lane: output %d is %.1f%% on one lane (left=%d right=%d). The "
                "lane splitter should halve a one-lane feed, not merely leak "
                "onto the other lane" % (out, 100 * (1 - minority), left, right))

    # --- the curve band: a corner is a FULL port, and a side-load is none ----
    #
    # The chest totals above already say `curve` delivers 2.000x and balances.
    # What they cannot say is whether each port is really a CURVE. A belt fed
    # only from the side carries both lanes; a belt side-loaded onto a straight
    # run carries one, at half the rate -- and two half-lane ports feeding two
    # chests would read as 1.0x rather than 2.0x, so a total does catch the gross
    # case. It does not catch a port that is somehow full on one lane, and it
    # says nothing at all about WHY the number is right. These do.
    curvelanes = {}
    for raw in lines:
        m = CURVELANE.search(raw)
        if m:
            curvelanes.setdefault(int(m.group(2)), []).append(
                (int(m.group(1)), int(m.group(3)), int(m.group(4))))
    if not curvelanes:
        fail.append("curve: no per-lane sample was ever logged, so the claim "
                    "that a curved exit is a full port is untested -- the chest "
                    "totals cannot tell a curve from anything else that fills")
    for out in sorted(curvelanes):
        rows = curvelanes[out]
        left = sum(l for _, l, _ in rows)
        right = sum(r for _, _, r in rows)
        both = sum(1 for _, l, r in rows if l > 0 and r > 0)
        print("curve    exit %d over %d samples: left=%d right=%d, both lanes "
              "occupied on %d of them" % (out, len(rows), left, right, both))
        if left == 0 or right == 0:
            fail.append(
                "curve: exit %d had %d items on its left lane and %d on its "
                "right over %d samples. A curved exit carries BOTH lanes; one "
                "empty lane is what a side-load looks like, and it is the one "
                "thing the totals above cannot see"
                % (out, left, right, len(rows)))
            continue
        if both < len(rows) - 1:
            fail.append(
                "curve: exit %d had both lanes occupied on only %d of %d "
                "samples -- the corner is not being kept fed on both lanes"
                % (out, both, len(rows)))
        minority = min(left, right) / float(left + right)
        if minority < 0.3:
            fail.append(
                "curve: exit %d is %.1f%% on one lane (left=%d right=%d). A "
                "corner should be near even; this is the shape a half-lane port "
                "makes" % (out, 100 * (1 - minority), left, right))

    # sload: the side-loaded belt that must never become a port.
    #
    # ITS SECOND CHEST IS THE ASSERTION AND ZERO IS THE ONLY PASSING VALUE. The
    # belt's rear is fed by a DEAD belt with no source at all, so nothing in the
    # world can put an item on that run except an interface of ours on the
    # edgeless part it stands against. Its first chest is what stops the zero
    # being vacuous: the balancer beside it has to be delivering a full belt at
    # the same time.
    d = deltas("sload")
    if d is not None:
        print("sload    balancer %d items (%.3fx belt), side-loaded run %d items"
              % (d[0], d[0] / float(belt), d[1]))
        if not 0.98 <= d[0] / float(belt) <= 1.02:
            fail.append("sload: the balancer beside the side-loaded belt "
                        "delivered %.3f belts, expected 1.0 -- a rig that is not "
                        "running cannot say anything about what it declined"
                        % (d[0] / float(belt)))
        if d[1] != 0:
            fail.append("sload: %d items reached the side-loaded run's own "
                        "chest. Its rear is fed by a dead belt, so the only "
                        "thing that could have put them there is an output "
                        "interface on the edgeless part -- a half-lane port, "
                        "which is what the rule declines" % d[1])

    # --- item conservation across a recompile -------------------------------
    # The teardown that matters is the one the check itself provoked, which is
    # the last one logged before the check reported. Other rigs tear down during
    # the same run and their numbers are not this rig's.
    loss, returned, last = None, None, None
    took, lasttook = None, None
    for raw in lines:
        m = RETURNED.search(raw)
        if m:
            last = int(m.group(1))
            continue
        m = TOOKBACK.search(raw)
        if m:
            lasttook = int(m.group(1))
            continue
        m = LOSS.search(raw)
        if m:
            loss = (int(m.group(1)), int(m.group(2)), int(m.group(3)))
            returned, took = last, lasttook
    print()
    if loss is None:
        fail.append("the item-conservation check never ran")
    else:
        before, after, delta = loss
        print("recompile of a FULL network, both surfaces counted, no tick "
              "elapsed: %d items before, %d after (%+d); the teardown drained %s "
              "out of the hidden network and the rebuild put %s back INSIDE it"
              % (before, after, delta,
                 returned if returned is not None else "nothing",
                 took if took is not None else "nothing"))
        if returned in (None, 0):
            fail.append("the teardown drained nothing, so this proves nothing")
        elif took in (None, 0):
            # A recompile is not a removal (guest/go/carry.go). The items came
            # out of a network whose cluster is still standing, so they belong
            # in the one that replaced it -- not beside it on the floor.
            fail.append(
                "the teardown drained %d items out of a full network and the "
                "rebuild took none of them back: a recompile must reinsert"
                % returned)
        elif delta != 0:
            fail.append(
                "%d items went missing across a recompile of a full network "
                "(%d before, %d after, both surfaces counted, no tick elapsed). "
                "The guest drained %d out of the network; whatever it could not "
                "put back is a player-facing bug the incumbent does not have."
                % (-delta, before, after, returned)
            )

    # --- the grow band: an output added to a backed-up balancer --------------
    #
    # A shape with more inputs than outputs is the priority construction with an
    # empty priority tier (plan.spreads), and the same balancer with one more
    # output is the plain butterfly, which is SMALLER. So this edit, which is
    # the one a player makes to relieve a balancer that is backed up, rebuilds
    # into a network with less room than the one that came down. Before the
    # delay lines it left 69 items over on the 8->7 and 46 on the 3->2 and put
    # them on the ground, where the butterflies those shapes used to be took
    # everything back. Three claims, and the first is the one a player sees:
    #
    #   1. NOTHING IS SPILLED anywhere before the curve band, which spills once
    #      on purpose and is asserted on its own below.
    #   2. THE EDIT REALLY LEFT SOMETHING OVER, or this rig tests nothing. If
    #      the shapes change so that neither rebuild is short of room, this
    #      fails and says so rather than passing for no reason.
    #   3. EVERY ITEM LEFT OVER WAS KEPT, on delay lines, by the same cluster.
    grows = [m.groups() for m in (GROW.search(l) for l in lines) if m]
    curve_start = len(lines)
    for i, raw in enumerate(lines):
        if CURVEFLIP.search(raw) and "tag=off" in raw:
            curve_start = i
            break
    before_curve = lines[:curve_start]
    early_spills = [m.groups() for m in (SPILLED.search(l) for l in before_curve) if m]
    nofit = {m.group(1): int(m.group(3))
             for m in (NOFIT.search(l) for l in before_curve) if m}
    kept = {m.group(1): (int(m.group(2)), int(m.group(3)))
            for m in (KEPT.search(l) for l in before_curve) if m}
    if sorted(g[0] for g in grows) != ["g3to2", "g8to7", "gjam"]:
        fail.append("the grow band added outputs to %s, expected g8to7, g3to2 "
                    "and gjam" % sorted(g[0] for g in grows))
    else:
        print("grow     an output added to a backed-up 8->7 and 3->2: %d cluster(s) "
              "left %s items over, %s kept on %s delay lines, %d spilled"
              % (len(nofit), sorted(nofit.values()),
                 sorted(k[0] for k in kept.values()),
                 sorted(k[1] for k in kept.values()), len(early_spills)))
    if early_spills:
        fail.append("items were spilled before the curve band (%s): a recompile "
                    "that nobody mined anything out of must keep what it "
                    "inherits inside the machine"
                    % ", ".join("%s beside cluster %s" % sp for sp in early_spills))
    if len(nofit) < 3:
        fail.append("only %d cluster(s) were left holding more than they had room "
                    "for, expected the 8->8 and both 3->3s: the grow band no "
                    "longer exercises the delay lines" % len(nofit))
    for cid, n in sorted(nofit.items()):
        if cid not in kept:
            fail.append("cluster %s was left with %d items it had no room for and "
                        "laid no delay lines" % (cid, n))
        elif kept[cid][0] != n:
            fail.append("cluster %s was left with %d items and kept %d on its "
                        "delay lines" % (cid, n, kept[cid][0]))

    # `gjam`: HOW MUCH THE LINES GROW ON A BALANCER THAT STAYS FULL. Its outputs
    # go nowhere, so its delay lines cannot drain, and each remove-and-restore of
    # an input belt is two rebuilds that drain the lines with everything else
    # and lay them again.
    #
    # A line is whole belts, eight items each, so a rebuild rounds its leftover
    # UP to a belt and the jam fills the difference. Measured here: the 2->3
    # takes back 334 and the 3->3 352, the leftovers run 66, 54, 74, 62, 82, 70,
    # and what the machine holds goes up by exactly eight items a pair, one belt.
    # That is the bound, and it is the rounding: plan.DelayBelts counts the
    # line's two linked ends, so the ends' room is not added again each time.
    # Before it did, every rebuild grew the line by the ends as well, and with
    # whole-row lines the stress phase of `m3` grew one by 20 to 40 items a
    # rebuild. Nothing reaches the ground; the butterfly these shapes used to be
    # put the 18 items the smaller network cannot hold on the floor at every
    # drop.
    #
    # What is read is the ENTITY COUNT of the network each rebuild compiles.
    jam_built = {"drop": [], "restore": []}
    phase = None
    for raw in lines:
        m = JAM.search(raw)
        if m:
            phase = m.group(1)
            continue
        if "[BBB-M2]" in raw:
            phase = None
            continue
        m = COMPILED.search(raw)
        if m and phase:
            jam_built[phase].append(("%s->%s" % (m.group(2), m.group(3)),
                                     int(m.group(5))))
            phase = None
    restored, dropped = jam_built["restore"], jam_built["drop"]
    print("gjam     a jammed 3->3 with delay lines, an input removed and restored "
          "four times: %s entities after each restore, %s after each drop"
          % (" ".join(str(e) for _, e in restored),
             " ".join(str(e) for _, e in dropped)))
    if [s for s, _ in restored] != ["3->3"] * 4 or [s for s, _ in dropped] != ["2->3"] * 4:
        fail.append("gjam compiled %s after its restores and %s after its drops, "
                    "expected four 3->3s and four 2->3s" % (restored, dropped))
    else:
        for what, seq in (("3->3", [e for _, e in restored]),
                          ("2->3", [e for _, e in dropped])):
            steps = [b - a for a, b in zip(seq, seq[1:])]
            if any(st < 0 or st > 1 for st in steps):
                fail.append("gjam's %s was %s entities over its four rebuilds: a "
                            "balancer that stays full may gain one belt of delay "
                            "line per remove-and-restore, the rounding of a line "
                            "made of whole belts, and no more" % (what, seq))
        if restored[0][1] <= BARE_3TO3:
            fail.append("gjam's 3->3 is %d entities, which is a 3->3 with no "
                        "delay line on it: the rig is not jammed, so it says "
                        "nothing about how the lines grow" % restored[0][1])

    # --- the networks that were built ---------------------------------------
    built = {}
    for raw in lines:
        m = COMPILED.search(raw)
        if m:
            built["%s->%s" % (m.group(2), m.group(3))] = (int(m.group(4)), int(m.group(5)))
    for shape, want_ports in (("4->4", 4), ("8->8", 8), ("3->5", 8), ("4->1", 4),
                              # P = next_pow2(max(N, M)) for each new shape, so
                              # a rig that quietly compiled to the wrong size --
                              # an edge missed, an edge invented -- fails here
                              # before its throughput is even looked at.
                              ("3->3", 4), ("2->3", 4), ("5->3", 8), ("6->4", 8),
                              ("9->9", 16), ("1->1", 1)):
        if shape not in built:
            fail.append("no %s network was ever compiled" % shape)
        elif built[shape][0] != want_ports:
            fail.append("%s was compiled over %d ports, expected %d"
                        % (shape, built[shape][0], want_ports))
    if built:
        print("\nnetworks compiled:")
        for k in sorted(built):
            print("  %-6s %3d entities over %2d ports" % (k, built[k][1], built[k][0]))

    # --- the final audit ------------------------------------------------------
    # Nothing has touched the world since tick 900, so the registry and the
    # world must agree exactly. This is where `pass` is really decided: a
    # classifier that read the belt going past a cluster's north face as an edge
    # would have a fingerprint the world does not match, and would say so here.
    audits = [tuple(0 if g is None else int(g) for g in m.groups())
              for m in (AUDIT.search(l) for l in lines) if m]
    if not audits:
        fail.append("no audit was ever logged, so nothing checked the registry "
                    "against the world")
    else:
        clusters, parts, nets, drift, unbuilt, refused = audits[-1]
        print("\nfinal audit: %d clusters, %d parts, %d networks, drift=%d, "
              "unbuilt=%d, refused=%d"
              % (clusters, parts, nets, drift, unbuilt, refused))
        if drift or unbuilt:
            fail.append("the final audit found drift=%d unbuilt=%d over %d "
                        "clusters, on a world nothing has touched since tick 900"
                        % (drift, unbuilt, clusters))
        # THE GEOMETRY THE SAVE WAS SUPPOSED TO BUILD. Every rig here is laid
        # out to Factorio 2.1's one-belt-per-part rule, which doubles the part
        # columns; a rig built the old way still delivers nothing and would fail
        # on its rate, but a rig that lost a ROW delivers a plausible number on
        # the outputs it still has. This is the line that sees that.
        if (clusters, parts) != (WANT_CLUSTERS, WANT_PARTS):
            fail.append("the save holds %d clusters over %d parts and the rigs "
                        "build %d over %d -- a rig is not the shape this suite "
                        "thinks it is"
                        % (clusters, parts, WANT_CLUSTERS, WANT_PARTS))
        # Every cluster in this save has belts on both sides of it, so every one
        # of them must have compiled to a network. A cluster with no network is
        # a cluster whose edges the classifier did not recognise -- which is
        # exactly what `lsio` was before the lane-splitter case existed, and
        # this is the ONLY line in the suite that would have said so without a
        # throughput number: 21 clusters, 20 networks, drift=0, unbuilt=0.
        #
        # THE EDGE CLASSIFIER HAS TWO GATES AND ONLY ONE OF THEM IS OBVIOUS.
        # `classifySide`'s switch is the second; the first is the `type` array
        # `find_entities_filtered` carries, applied by the engine in C++ before
        # the guest sees anything. Adding "lane-splitter" to the switch alone
        # moved NOTHING -- lsio still read 0 0 and the audit still read 21/20 --
        # because the entity was never returned to be switched on. Both lists
        # are in guest/go/compile.go and nothing but this rig makes them agree.
        if nets != clusters:
            fail.append("%d of %d clusters have no network at all: something "
                        "adjacent to a balancer is not being classified as an "
                        "edge" % (clusters - nets, clusters))
        if refused:
            fail.append("the final audit reports %d refused cluster(s): a rig "
                        "in this suite is asking for more than one belt on a "
                        "part" % refused)

    # --- nothing here may be REFUSED ------------------------------------------
    #
    # Every rig in this save is built to the one-belt-per-part rule, so a
    # refusal is a statement about the SAVE and not about the guest. It is worth
    # asserting separately from the audit's `refused=` column because a refusal
    # can be issued, delivered and then withdrawn between two audits -- and
    # because it names the cluster, which the column does not.
    refusals = [m for m in (SEDGE_REFUSED.search(l) for l in lines) if m]
    if refusals:
        fail.append("%d single-edge refusal(s) were issued in a save whose rigs "
                    "are all built to the rule; the first was cluster %s with "
                    "%s part(s) carrying more than one belt"
                    % (len(refusals), refusals[0].group(1), refusals[0].group(2)))

    # --- the curve setting, turned off and on again over a running save ------
    #
    # `bbb-curved-exits` is the runtime-global bool behind the curve rule
    # (guest/go/curve.go). What this band asserts is that flipping it
    # RE-CLASSIFIES A STANDING SAVE rather than only deciding what the next thing
    # somebody builds means -- and that the flip costs exactly the clusters whose
    # edges moved and no others.
    #
    # THE RIG IS ALREADY IN THE SAVE. `curve` is a 2->2 whose only two outputs
    # are corners, so with the rule off it is a cluster with inputs and nothing
    # else -- which is a legitimate half-built state, not a refusal: plan.Build
    # declines it and the audit does not count it `unbuilt`. Every other cluster
    # in the save is unaffected, which is what makes "one teardown, one spill,
    # one compile over the whole band" a statement rather than a coincidence.
    print()
    flips = {m.group(1): m.groups() for m in (CURVEFLIP.search(l) for l in lines) if m}
    for tag, want in (("off", "false"), ("on", "true")):
        if tag not in flips:
            fail.append("curveflip %s: the observer never wrote the setting, so "
                        "everything below it is untested" % tag)
            continue
        _, wanted, accepted, value = flips[tag]
        print("curve setting: flip %-3s wanted=%s accepted=%s, settings.global "
              "reads %s" % (tag, wanted, accepted, value))
        if accepted != "true":
            fail.append("curveflip %s: the mod refused the remote call. Only the "
                        "mod that DEFINED a runtime-global may write it, so "
                        "without `set-curved-exits` on the interface there is no "
                        "way to drive this at all" % tag)
        if value != want:
            fail.append("curveflip %s: settings.global['bbb-curved-exits'] reads "
                        "%s and should read %s -- the write did not land, and "
                        "every count below would then be measuring nothing"
                        % (tag, value, want))

    # The guest's own line, which is the only evidence that the flip reached the
    # handler rather than merely changing a value nobody read.
    rules = [m.groups() for m in (CURVERULE.search(l) for l in lines) if m]
    if len(rules) != 2:
        fail.append("the guest logged %d curved-exit flips and the observer made "
                    "2: a flip that changed the setting and did not re-queue is "
                    "a save that keeps its old classification until something "
                    "else touches it" % len(rules))
    for what, n in rules:
        print("curve setting: the guest re-queued %s clusters (%s)" % (n, what))
        if int(n) != WANT_CLUSTERS:
            fail.append("a curved-exit flip re-queued %s clusters and the save "
                        "holds %d: the flip has to offer every cluster the new "
                        "rule, because it cannot know which ones a belt lies "
                        "across" % (n, WANT_CLUSTERS))

    # WHAT THE WHOLE BAND COST THE WORLD, counted after the last of the ordinary
    # assertions has been made (tick 3560's audit) so that nothing above is
    # included. Three lines, and each of them is one line.
    start = 0
    for i, raw in enumerate(lines):
        if CURVEFLIP.search(raw) and "tag=off" in raw:
            start = i
            break
    tail = lines[start:] if start else []
    if not tail:
        fail.append("the curve-setting band never ran")
    else:
        downs = [m.groups() for m in (TORNDOWN.search(l) for l in tail) if m]
        spills = [m.groups() for m in (SPILLED.search(l) for l in tail) if m]
        comps = [m.groups() for m in (COMPILED.search(l) for l in tail) if m]
        print("curve setting: over both flips the guest tore down %d network(s), "
              "spilled %d time(s) and compiled %d cluster(s)"
              % (len(downs), len(spills), len(comps)))
        # EXACTLY ONE OF EACH, and the reason each is one is different.
        #
        # ONE TEARDOWN because `curve` is the only cluster in the save whose edge
        # list the rule moves; every other one skips on the fingerprint it never
        # lost, which is what makes a whole-save re-queue affordable at all.
        #
        # ONE SPILL because the cluster it belonged to has no successor: a
        # machine that no longer exists is a REMOVAL, and this mod's rule for a
        # removal's items is that they go back to the world rather than into a
        # network that is not there. A recompile reinserts; this is not one.
        #
        # ONE COMPILE, on the way back, and none on the way out.
        if len(downs) != 1:
            fail.append("the curve-setting band tore down %d networks and the "
                        "rule moves exactly one cluster's edges (`curve`): every "
                        "other cluster must skip on its fingerprint"
                        % len(downs))
        if len(spills) != 1:
            fail.append("the curve-setting band spilled %d times, expected 1. "
                        "The cluster that loses its only outputs has no successor "
                        "to reinsert into, and no other cluster loses anything"
                        % len(spills))
        if len(comps) != 1:
            fail.append("the curve-setting band compiled %d clusters and the "
                        "rule coming back rebuilds exactly one" % len(comps))
        if downs and spills and downs[0][1] != spills[0][0]:
            fail.append("the teardown drained %s items and %s were spilled: a "
                        "cluster with no successor spills what it drained, exactly"
                        % (downs[0][1], spills[0][0]))
        if downs and spills and downs[0][0] != spills[0][1]:
            fail.append("cluster %s was torn down and cluster %s spilled -- the "
                        "spill belongs to the teardown that produced it"
                        % (downs[0][0], spills[0][1]))
        if downs and int(downs[0][1]) == 0:
            fail.append("the teardown drained nothing, so the spill it produced "
                        "proves nothing about where a lost port's items go")

    # THE AUDIT EITHER SIDE, and `nets` is the whole assertion.
    #
    # `unbuilt` must NOT move: a cluster with inputs and no outputs is a
    # legitimate half-built state and is never counted, which is exactly why
    # `nets` had to be written down beside it. `refused` must not move either --
    # losing a port is not a refusal, and a refusal here would mean the rule had
    # taken a belt away from one part and given it to another.
    tagged = audits[-3:] if len(audits) >= 3 else []
    if len(tagged) < 3:
        fail.append("the curve-setting band needs the audit at tick 3560 and one "
                    "after each flip, and only %d audits were logged in total"
                    % len(audits))
    else:
        before, off, on = tagged
        print("curve setting: audits (clusters, parts, nets, drift, unbuilt, "
              "refused) %s -> %s -> %s" % (before, off, on))
        if off != (WANT_CLUSTERS, WANT_PARTS, WANT_CLUSTERS - 1, 0, 0, 0):
            fail.append("with the curve rule OFF the audit reads %s and should "
                        "read %s: `curve`'s only outputs were corners, so it is "
                        "one network short and nothing else moves -- and it is "
                        "not `unbuilt`, because a cluster with no outputs is a "
                        "half-built state rather than a decline"
                        % (off, (WANT_CLUSTERS, WANT_PARTS, WANT_CLUSTERS - 1, 0, 0, 0)))
        if on != (WANT_CLUSTERS, WANT_PARTS, WANT_CLUSTERS, 0, 0, 0):
            fail.append("with the curve rule back ON the audit reads %s and "
                        "should read %s: turning it on again has to rebuild the "
                        "network turning it off took away"
                        % (on, (WANT_CLUSTERS, WANT_PARTS, WANT_CLUSTERS, 0, 0, 0)))

    # AND WHAT THE CHESTS SAY, which is the half no audit can make: a cluster
    # can have a network and deliver nothing.
    def window(rig, t0, t1):
        if rig not in samples or t0 not in samples[rig] or t1 not in samples[rig]:
            return None
        a, b = samples[rig][t0], samples[rig][t1]
        return [b[i] - a[i] for i in range(len(b))]

    for tag, t0, t1 in (("off", OFF0, OFF1), ("on", ON0, ON1)):
        cbelt = window("ctrl", t0, t1)
        cur = window("curve", t0, t1)
        other = window("sat4", t0, t1)
        if cbelt is None or cur is None or other is None:
            fail.append("the curve-setting band's %s window never reported" % tag)
            continue
        b = float(cbelt[0])
        print("curve setting: over t=%d..%d with the rule %s, the corners "
              "delivered %s (%.3fx, %.3fx of one belt), the control belt %d and "
              "sat4 %.3fx"
              % (t0, t1, tag, cur, cur[0] / b, cur[1] / b, cbelt[0],
                 sum(other) / b))
        # THE ANTI-VACUITY, and it is the same one `sload` has: a rig that
        # stopped running would satisfy "the corners delivered nothing" for
        # every wrong reason.
        if not 3.92 <= sum(other) / b <= 4.08:
            fail.append("sat4 delivered %.3f belts over the %s window and it is "
                        "a 4->4: a save that is not running cannot say anything "
                        "about what the flip did to one rig in it"
                        % (sum(other) / b, tag))
        if tag == "off":
            # NOT ZERO, AND THE REASON IS NOT THE RULE. The interface is gone the
            # tick the flush lands, and what was already standing on the two
            # corner runs walks into the chests over the next few seconds.
            # Measured at 16 and 19 items against a live port's ~300, so a
            # sixth of a belt separates "draining out" from "still a port" by a
            # factor of six in both directions.
            for i, d in enumerate(cur):
                if d / b > 0.15:
                    fail.append("with the curve rule OFF, corner %d took %d "
                                "items (%.3f of a belt) over %d ticks. A belt "
                                "across a face is supposed to be nothing at all "
                                "again; this is a port that is still running"
                                % (i + 1, d, d / b, t1 - t0))
        else:
            total = sum(cur) / b
            mean = sum(cur) / 2.0
            spread = (max(cur) - min(cur)) / mean if mean else 1.0
            if not 1.96 <= total <= 2.04:
                fail.append("with the curve rule back ON, the two corners "
                            "delivered %.3f belts and a 2->2 delivers 2.0 -- the "
                            "network was rebuilt and is not carrying what it did "
                            "before the flip" % total)
            if spread > 0.01:
                fail.append("with the curve rule back ON, the two corners spread "
                            "%.2f%% (%s), over the 1%% bound every other rig here "
                            "is held to" % (spread * 100, cur))

    # --- the timing block, which is an ASSERTION and not only a report --------
    #
    # IT WAS ONLY A REPORT UNTIL 2026-08-25, AND THAT WAS A HOLE OF EXACTLY THE
    # SHAPE THIS ESTATE KEEPS RECORDING. `if times:` printed whatever it found
    # and asserted nothing, so a label that drifted printed a different word and
    # passed -- and a suite that stopped emitting the lines ALTOGETHER printed
    # nothing at all and passed, which is "a check that skips is a check that
    # passed" applied to a whole block. Found by the estate port's phase-4 red
    # proof: renaming one profiler label to `teardown+rebuild(complete)` was
    # meant to fail this script by name, and the run came back green.
    #
    # The labels are load-bearing rather than decorative. Each one names WHICH
    # window was measured, and the two `teardown+rebuild` pairs are only
    # interpretable against `idle tick pair, nothing pending` -- the control that
    # is SUBTRACTED from them. A run that lost the control, or that mislabelled
    # one of the four windows, would publish a number attributed to the wrong
    # measurement, and every recompile figure in CLAUDE.md was taken this way.
    #
    # The hit count in the `find_entities_filtered` label is normalised out: it
    # is what the sweep found, which is a measurement rather than a name.
    times = [(m.group(1), float(m.group(2)))
             for m in (TIMING.search(l) for l in lines) if m]
    if times:
        print("\ncompile cost, wall clock (helpers.create_profiler):")
        for what, ms in times:
            print("  %-52s %8.3f ms" % (what, ms))

    seen = {re.sub(r"\(\d+ hits\)", "(N hits)", what) for what, _ in times}
    missing = [w for w in WANT_TIMINGS if w not in seen]
    if missing:
        fail.append("the profiler published %d timing line(s) and these %d were "
                    "not among them: %s. A label is what says WHICH window was "
                    "measured, and a recompile figure is only meaningful against "
                    "the `idle tick pair` control it is subtracted from"
                    % (len(times), len(missing), ", ".join(repr(m) for m in missing)))

    if fail:
        print("\nM2 NETWORK ASSERTIONS FAILED:")
        for f in fail:
            print("  " + f)
        return 1
    print("\nM2 network assertions passed (%d uniform-output rigs, plus tslow, "
          "pass, lane, curve and sload)" % len(EXPECT))
    return 0


if __name__ == "__main__":
    sys.exit(main())
