# Semantic properties and model conformance

## Explicit All-environments logs (437)

`TestHegelAllEnvironments437Conservation` generates 150 resource banks, preserving
current-key presence over legacy fallback. All selection is the union of the
existing disjoint named/empty/unreported observations; neither a zero scope nor
an observed scope becomes All. Literal named `all` stays distinct. The property
checks bounded parameterized SQL and detached Tail/fixed/capture/record-step wires.
`TestAllEnvironments437GoJavaScriptParity` checks 600 actual Go/JS combinations,
including production observation and row-narrowing helpers without replacing the
original fixed bounds or predicates.

`TestQuintAllEnvironments437Observed` consumes `GOO_ALL_ENVIRONMENTS_437_REPORT`
from the [real OTLP journey](../journeys/all-environments.spec.js). It admits the
1005-row oracle, the actual bounded tail and its environment facts, fixed/narrowed
queries, immutable capture bank and source-free reopening, exact saved definition
and Recent recall plus actual source-inert UI YAML export, supported cardinality
refusal and unsupported-family refusal.
Per-step and global API/SQL authority are checked independently, including exact
request/response binding, ordered source plans, readonly budgets and the configured
isolated source database. The existing population-drilldown model then
replays source attempts/local transitions and rejects eight semantic/authority
mutants. It is not a model of browser focus, layout, or server rolling-clock time.

```sh
go test . -run '^(TestHegelAllEnvironments437Conservation|TestAllEnvironments437GoJavaScriptParity)$' -count=1 -v
GOO_ALL_ENVIRONMENTS_437_REPORT=/absolute/path/to/report.json \
  go test . -run '^TestQuintAllEnvironments437Observed$' -count=1 -v
```

The browser requires the native gate after a passed report and owned-runtime
cleanup; it rejects skips. Missing-report standalone skips do not constitute
acceptance. Final actual native acceptance passed in **18.25s**, zero skips,
with 31 observed steps, 32 owned SQL requests and all eight controls rejected.
The latest generated conservation/parity run passed in **0.159s**. Actual
browser/native results belong in [validation](../VALIDATION.md).

## Measured scope and preservation consolidation (429)

`TestQuintMeasuredPreservation429Observed` consumes the completed joined
before/after report from the [measured journey](../journeys/measured-preservation.spec.js)
via `GOO_MEASURED_PRESERVATION_429_REPORT`. It checks the same immutable questions,
raw membership, applied counts/bases/rows and five UI states at 320/390/1440.
Rolling Activity is exercised separately in each phase: its actual server-owned
bounds are not normalized away to manufacture a cross-phase comparison.

The gate checks actual API/SQL ownership, source-free local disclosure/return,
retained rows/opener focus, an exact positive decimal-counter rate and observed
layout/control counts. The existing population-drilldown model replays read/local
steps; eight negative controls cover scope, counts, held state and authority.
Geometry is measured in the browser and admitted independently; this is not a
runtime benchmark or a model of browser layout/focus.
The counter fixture retains exact `1/3600 s/s`; its real workbench change is
long positive scalar notation to compact positive notation, not a prior zero.

```sh
GOO_MEASURED_PRESERVATION_429_REPORT=/absolute/path/to/comparison.json \
  go test . -run '^TestQuintMeasuredPreservation429Observed$' -count=1 -v
```

The after journey requires this gate after cleanup and rejects skipped verdicts.
A standalone missing-report skip is not acceptance. Existing Hegel capture,
comparison and exact-journal swarms remain the semantic regressions; no new
capture engine, model or property framework is introduced. The final actual
gate passed in 20.19s with all eight controls rejected; reused Hegel checks passed
in 12.906s. Executed results and limits are recorded in [validation](../VALIDATION.md).

## Paired population capture (428)

`TestQuintPairedCapture428Observed` consumes `GOO_PAIRED_CAPTURE_428_REPORT`
from the [real browser journey](../journeys/paired-capture.spec.js). It independently
checks raw OTLP membership before/after late arrival, exact ordered fixed questions,
Go content IDs of both stored children and pair, source/receipt clocks, complete
child/cohort agreement, cold reopening and the general capture-card reference.
All actual proxy SQL is owned by an observed step or the bounded actor's one Run;
metadata-only disclosure/cancel/reopen cannot hide server-side reads. The existing
population-drilldown Quint model replays the observed source/local trace, with eight
negative controls. The journey requires this gate after a passed report and cleanup;
a missing-report standalone skip is not acceptance.

Reuse `TestHegelCaptureStateSwarm` (60 × 15 source/store operations) and
`TestHegelErrorComparisonStateSwarm` (100 × 25 comparison operations) for stable
stored banks, fresh successors, exact arithmetic and diagnostic withholding. Both
passed for 428; no duplicate capture engine or property framework is introduced.
Root-module `TestPairedCapture428*` adds actual source-fixture regressions for
second-side refusal/budget, retained first child, no-data/diagnostic sides and
non-rollback after a direct pair-publisher collision. The latter constructs a valid
pair from real captured children and blocks its content-address path; it is not
an injected filesystem fault inside `createComparison`.

```sh
GOO_PAIRED_CAPTURE_428_REPORT=/absolute/path/to/report.json \
  go test . -run '^TestQuintPairedCapture428Observed$' -count=1 -v
```

Executed results and limits are recorded in [validation](../VALIDATION.md).

## Exact saved-view recall (427)

`TestHegelExactViewRecall427JournalState` drives the production browser journal
through 40 generated sequences of 48 remember/pin/unpin/forget/clear/reload/expiry
operations and compares each state with an independent reference model. The latest
run passed all 1,920 transitions; this is journal coverage, not browser acceptance.

`TestQuintExactViewRecall427Observed` consumes the complete real journey report
via `GOO_EXACT_VIEW_RECALL_427_REPORT`. It admits the actual saved definitions,
UI exports, metadata/source request ledger and comparison responses, then checks
the trace with the existing population-drilldown Quint model and rejects eight
semantic/authority mutations. It requires both operands, CEL authoring, reference-only
persistence, local-only staging, completed fault/ABA/draft journeys and focus outcomes.

```sh
go test . -run '^TestHegelExactViewRecall427JournalState$' -count=1 -v
GOO_EXACT_VIEW_RECALL_427_REPORT=/absolute/path/to/report.json \
  go test . -run '^TestQuintExactViewRecall427Observed$' -count=1 -v
```

The [browser journey](../journeys/saved-view-recall.spec.js) runs the native gate
mandatorily after runtime cleanup. A missing report skips the standalone native
test and does not count as acceptance; the journey rejects skips. See the
[storyboard](../docs/journeys/saved-view-recall.md) and [validation](../VALIDATION.md)
for the executed browser/native results and limits.

## Instrument instance preflight (433a)

`TestHegelInstrumentInstancePreflight433` calls production `PlanInstrument` over
generated missing/empty/unknown identities, kinds and bindings. It checks full
observation admission, permutation invariance, bounded coverage and immutability.
The existing RPC362 Hegel/Quint and scope432 models remain regression checks:

```sh
go test -p 1 . -run '^Test(HegelInstrumentInstancePreflight433|HegelRPCCapability362|QuintCurrentRPCCapabilityProtocol362|HegelMetricScopeContinuation432|QuintMetricScopeContinuation432)$' -count=1 -v
```

The [real journey](../docs/journeys/instrument-preflight.md) supplies browser/
ClickHouse coverage and Bombadil completion. These native checks do not pretend
to replay that new browser run; see [validation](../VALIDATION.md) for exact limits.

## Metric identity continuation (432a)

The [metrics-only journey](../docs/journeys/metric-scopes.md) and
`bombadil/metric-scopes432.ts` exercise local scope selection, instrument discovery
and pure package preview. The native continuation checks separately cover scope,
namespace and fixed-window preservation through the actual source owners:

```sh
go test -p 1 . -run '^Test(HegelMetricScopeContinuation432|QuintMetricScopeContinuation432)$' -count=1 -v
```

These checks do not expand instrument eligibility or the evaluation kernel's
instance-identity contract. Consult [VALIDATION.md](../VALIDATION.md) for executed
results and limits, rather than treating this command as evidence that it passed.

## Source readiness and discovery (431)

The shared fixed-family inspector is checked by generated Hegel classifications
and native Quint traces over actual metadata/access/publication observations:

```sh
go test -p 1 . -run '^Test(HegelSourceCapabilities431|QuintObservedSourceCapabilities431)$' -count=1 -v
```

The [partial-installation journey](../docs/journeys/source-capabilities.md) and
`bombadil/source-capabilities431.ts` separately verify real source/browser
continuation. The model covers readiness authority, not UI focus, presence totals
or ingestion completeness.

## Unknown-data entry (430)

The [real generic OTLP journey](../docs/journeys/unknown-data-entry.md) exercises
observed environment discovery, local staging and keyboard-safe Activity. Its
Bombadil actor is `bombadil/unknown-data-entry430.ts`; completion requires observed
records and focus, not clicks. Existing typed environment properties and native
constructor-trace rejection checks remain applicable:

```sh
go test -p 1 . -run '^Test(HegelEnvironmentSelection|HegelRecordEnvironmentFlow250|QuintObservedRecordEnvironmentFlow250)$' -count=1 -v
```

These model checks cover environment identity and detachment, not source-family
availability or browser focus. Actual results are in [VALIDATION.md](../VALIDATION.md).

## Investigation preservation and return (426)

`reuse426` checks the continuous browser ledger, mandatory native Quint protocol
and Hegel transitions through the production counted-source controller. Run after
the investigation-reuse journey:

```sh
GOO_REUSE426_REPORT=/workspace/goo/artifacts/investigation-consolidation426/report.json \
  go test -p 1 ./reuse426 -count=1 -v
```

See [the binding and counter contract](reuse426/README.md). Configuration reads,
telemetry reads, previously issued writes and UI adoption have distinct budgets.

## Native outgoing HTTP duration (392)

The pinned v1.45.0 profile requires the exact `http.client.request.duration`
explicit histogram in seconds. Schema URLs and dimension presence stay literal
metadata; they do not establish conformance. Milliseconds remain a generic
binding. Native duration observations and current Client-span evidence retain
separate eligibility, populations and source clocks.

From this verification module:

```sh
XDG_CACHE_HOME=/workspace/.cache \
  go test . -run '^TestHegelHTTPClientNativeProfile392$' -count=1 -v
GOO_NATIVE_HTTP_CLIENT_392_REPORT=/workspace/goo/artifacts/native-http-client392/summary.json \
  go test . -run '^TestQuintHTTPClientNativeObserved392$' -count=1 -v
```

The generated check passed 128 shared Go/JavaScript profile/source vectors in
0.51s. Required observed admission and Quint replay passed in 4.00s (package
4.007s), with zero skips: 15 physical exports, six raw spans and 15 measured
facts. Independent finite raw-bucket/count/range admission covers delta,
cumulative, epoch change, excessive gap and flagged unknown intervals. Existing
kernel properties own the general evaluator; this cut adds no second evaluator.
All six semantic mutants and the local-source-read model control were rejected.
The independent actor issued one actual HTTP read and one physical SQL read.

Main counters are 34 source API reads, 11 store/catalog reads, one native display
publication and one explicit capture publication. The 11 reads include capture
catalog searches; they are not 11 artifact loads. Four direct native setup reads
and one inventory capture precede those counters. Exact SQL and typed parameters
are admitted separately. The service chart deliberately imports a passive
browser-held snapshot; ordinary Measurements retains source-read bin guarantees.
Both representations must preserve every selector, parent basis, read clock and
bucket value. Missing reports skip and are not runtime acceptance; observed
replay requires Quint.

## Reusable log-pattern count displays (391)

The finite `log-pattern-count-v1` declaration profile accepts only a sole
`column:body_pattern_v1` log grouping with captured-record counts. Shared Go and
JavaScript vectors cover profile refusal and ordinary optional-string defaults.
Generated source projections use an independent byte-scanning identity/label
oracle, including escaped literals and explicit unclassified groups. Find and
ordering preserve the full denominator; changed reads and stale owners cannot
stage a new question.

From this verification module:

```sh
XDG_CACHE_HOME=/workspace/.cache \
  go test . -run '^TestHegelLogPatternDisplay(Contract|Projection)391$' -count=1 -v
GOO_LOG_PATTERN_DISPLAY_391_REPORT=/workspace/goo/artifacts/log-pattern-display391/summary.json \
  go test . -run '^TestQuintLogPatternDisplayObserved391$' -count=1 -v
```

The final combined run passed in 4.631s with zero skips: 432 shared contract
vectors (0.14s), 32 generated complete/changed projection cases (0.24s), and
required observed Quint replay (4.24s). Actual admission covers 27 physical logs,
four main API reads and 12 measured facts. All six semantic mutants and the
local-source-read model control were rejected. The separate actor's nine
physical SQL requests and full retained snapshot were admitted.
After the held-pattern staging guard fix, the refreshed actual journey passed
required observed replay again in 5.24s (package 5.254s), with zero skips and the
same rejecting controls. The unchanged generated profile/projection passes
remain applicable.

Observed admission checks actual physical log membership, exact source and
destination questions, decoded full datasets, immutable capture bytes and
clocks, configuration content identities, local-read boundaries and positive
actor completion. The model uses measured request/publication counters and a
terminal completion step. Capture delivery uses the existing fixed page size;
destination reuse preserves its own requested limit. Actor resource timing was
unavailable; its source proof uses the complete physical SQL tail, checked
against saved questions and typed parameters, plus the full retained snapshot.
Setup capture/configuration publications are separate
from the page counters. Required observed replay fails if Quint is unavailable;
a missing report skips and is not runtime acceptance.

## Native entry consolidation (390)

The observed check compares the old 389 and current native entry matrices at
1280×1000 and 390×844. It independently admits raw native rows, exact questions,
source results, immutable capture bytes and custody clocks before checking
actual DOM clipping and marker time/value coordinates. Seven surfaces cover
counter, gauge, unknown-only, no-data, refusal, Saved and service entry. There
is no harness scrolling. Local controls must preserve supplied evidence and
perform no source or store reads.

From this verification module:

```sh
go test . -run '^(TestHegelNativeViewReuse389|TestHegelNativeObservationContext388|TestHegelSavedNativeContext364|TestHegelServiceNativeContext368)$' -count=1 -v
GOO_NATIVE_ENTRY_390_BASELINE=/workspace/goo/artifacts/native-entry390-baseline/summary.json \
GOO_NATIVE_ENTRY_390_REPORT=/workspace/goo/artifacts/native-entry390-final/summary.json \
  go test . -run '^(TestNativeEntryBaseline390|TestQuintNativeEntryObserved390)$' -count=1 -v
```

The baseline admission passed in 0.03s and final required observed replay in 5.31s
(package 5.355s), with zero skips. All 14 entry cases and 27 measured facts passed;
all six semantic mutants and the local-source-read model control were rejected.
The four existing generated native reuse/context suites also passed once.
The geometry checks caught a real service host button-margin leak before the
final pass; both time and numeric marker coordinates are now checked.

The actual reports are required for runtime acceptance; absent reports skip.
Quint is required when observed replay runs. The measured model covers explicit
reads, store opens, local controls and completion; independent admission checks
source/data/geometry rather than manufacturing model coherence flags. Two
fixture capture publications precede the UI counters. Zero UI writes does not
mean zero setup publications. The Bombadil actor contributes actual DOM/source
completion evidence; its repeated initial camera images are not fresh pixel
proof. The Playwright entry matrix supplies the fresh visual frames.

## Gauge observation record context (388)

Ordinary Measurements offers logs/spans around one retained per-stream service
gauge timestamp. The fixed radius is 60 seconds: `[max(lo, at−R), min(hi, at+R))`
inside the original exact native bounds. The upper endpoint is exclusive. Stale
and unknown samples retain their reported timestamps; neither supplies a
fabricated magnitude or continuous observation interval.

From this verification module:

```sh
go test . -run '^(TestHegelNativeObservationContext388|TestHegelNativeRecordContextExactMembership|TestNativeRecordContextRefusalsAndPoints|TestHegelServiceNativeContext368|TestHegelSavedNativeContext364)$' -count=1 -v
GOO_GAUGE_OBSERVATION_388_REPORT=/workspace/goo/artifacts/gauge-observation388/summary.json \
  go test . -run '^TestQuintNativeObservationObserved388$' -count=1 -v
```

The new property passed in 0.93s: 32 generated draws produce 96 evaluated gauge
selections and 192 Go/JavaScript plans. Integer oracles check clipping, exact
half-open membership, enclosing millisecond bounds, missing/empty/named
namespace, environment policy, foreign service/instance rejection and exclusion
of metric-only filters. Common selection failures are checked in both runtimes;
Go additionally checks full stored-result replay/integrity. JavaScript performs
bounded selection over the ordinary owner's checked result, not a second metric
evaluator. Existing exact-point, interval, saved and service context regressions
remain separate and passed.

Required observed replay passed in 3.11s with zero skips. Sixteen actual facts
cover one native read, three successful nearby reads, a real source refusal and
retry, no-read staging and unchanged held returns. Independent physical banks
contain 97 spans, 97 logs and 16 gauge rows, with 12 admitted native samples.
Nearby populations are 9/9/13 records, versus 1/1/2 at the one-nanosecond points
and 25/26/25 across the whole native window. Native zero/unknown state, namespace
presence, exact selected stream, citation and fixed clocks are checked before
measured-counter Quint replay. All ten semantic mutants and the stage-read model
control are rejected. Store reads and writes remain zero.

The actual report is required for runtime acceptance; an absent report skips.
Quint is required when replay runs. Compact artifacts use the
`gauge-observation388-` prefix under `artifacts/verification/`. Saved/service gauge
adoption remains outside this cut; shared time establishes association, not cause
or complete trace coverage.


## Coherent capture admission (387)

Full evidence has six exclusive families: explore, inventory, comparison,
measurement, explanation and trace search. Presence matters: a foreign arm is
invalid even when null, and the selected question/result must be non-null.
Receipt-only investigation references have a separate capability and cannot
supply evidence or page authority.

From this verification module:

```sh
GOO_CAPTURE_387_SEEDS=/tmp/goo-387-family-seeds.json \
  go test . -run '^TestHegelCaptureEnvelope387$' -count=1 -v
go test . -run '^(TestHegelCapturedTraceSearch383|TestHegelCapturedRecord365|TestHegelCaptureReview365|TestHegelNativeViewReuse386)$' -count=1 -v
GOO_CAPTURE_ENVELOPE_387_REPORT=/workspace/goo/artifacts/capture-envelope387/summary.json \
  go test . -run '^TestQuintCaptureEnvelopeObserved387$' -count=1 -v
```

The property runs ten generated draws across all six families: 60 vectors and
1,960 JavaScript full-page/reference cases, alongside Go store/page checks.
Mutants have canonical typed
hashes; foreign-null insertion deliberately retains the digest an old pointer
reader would accept. Independent cases cover missing/mixed arms, scope and
comparison-intent drift, custody clocks, requested trace limits, page delivery
and metadata authority. Positive controls retain nullable witnesses, literal
zero, empty rows, exact raw numeric tokens, pagination and historical source
plans. The optional seed file exports six admitted Go-created pages and their
internal stored captures for API-schema checks; it is a test artifact.

Final generated envelope replay passed in 2.27s. The required observed replay
passed in 7.91s, with zero skips: 39 measured read/history steps, one explicit
fresh trace read and no captures during those steps. Before model replay it
checks six immutable physical captures, 30 integrity-valid malformed files,
18 malformed transport responses, a valid page returned for the wrong requested
cursor, retained location/pin evidence, six metadata-only references and raw
telemetry membership. All 13 semantic mutants and the reference-read model
control are rejected. The wrong-page control keeps both DTOs individually valid; request-context
binding rejects returned page zero for requested page 100.

The observed check requires the actual journey report and installed Quint;
without the report it skips, which is not runtime acceptance. It reuses the
measured-counter model from 383 without fabricated coherence flags. Compact
steps/model summaries are written under `artifacts/verification/`.


## Native gauge display reuse (386)

The shared `NativeView` configuration supports histogram export intervals and
gauge retained observations as closed separate arms. Both use the existing
immutable store and checked reuse; neither transfers donor observations or
question authority.

From this verification module:

```sh
go test . -run '^(TestHegelNativeViewReuse386|TestHegelNativeHistogramReuse371|TestHegelNativeHistogramCatalog373|TestNativeHistogramWireCases373)$' -count=1 -v
GOO_NATIVE_GAUGE_VIEW_386_REPORT=/workspace/goo/artifacts/native-gauge-view386/summary.json \
  go test . -run '^TestQuintNativeGaugeViewObserved386$' -count=1 -v
```

The generated checks preserve full
destination questions and require matching family/unit while refusing malformed
closed declarations, missing false completeness and incompatible arms. Observed
replay consumes the actual 386 browser report; raw gauge points, fixed-window
freshness, real zero versus missing, configuration bytes and measured read budgets
are checked independently before the existing read/history model is used.

Contract: [gauge display reuse](../docs/NATIVE_GAUGE_VIEW_REUSE.md).

## Outgoing HTTP observations (385)

From this verification module:

```sh
go test . -run '^(TestHegelHTTPClientProfile385|TestHTTPClientNativeProfileRemainsGeneric385)$' -count=1 -v
GOO_HTTP_CLIENT_385_CHURL=http://127.0.0.1:8123 \
  go test . -run '^TestHTTPClientCompiledSQL385$' -count=1 -v
GOO_HTTP_CLIENT_385_REPORT=/workspace/goo/artifacts/http-client385/summary.json \
  go test . -run '^TestQuintHTTPClientObserved385$' -count=1 -v
```

The generated check compares Go planning/population admission with the JavaScript
widget witness over literal values, exact resource scopes and repeated records.
The SQL check uses read-only virtual rows through real ClickHouse, independently
checking full membership, null/empty groups, duration and recorded status. Bounded
parameter chunks avoid transport limits without changing the fixture population
or production settings. Optional endpoint/report checks skip when their explicit
input is absent; those skips are not runtime acceptance. The observed replay
requires an actual successful browser report and Quint, with independently
admitted request/custody/read counters and negative controls. See the
[executable storyboard](../docs/journeys/385-outgoing-http.md).

## Native measurement recovery (378)

The actual `journeys/378-native-recovery.spec.js` plants only failed source reads;
recovery and late-success bodies come from real Go/ClickHouse responses over
retained OTLP data. `GOO_NATIVE_RECOVERY_BOMBADIL=1` adds the positive actor.

From this verification module, with Quint available:

```sh
GOO_NATIVE_RECOVERY_378_REPORT=/workspace/goo/artifacts/native-recovery378/summary.json \
go test . -run '^TestQuintNativeRecoveryObserved378$' -count=1 -v
```

The existing widget-recovery model judges the two observed failure/retry/success
cases. Exact scopes, source row/counts, safe envelopes and passive/cancel/late
budgets are independently admitted; changed-window and extra-read controls must
fail. No synthetic widget plan or unrecorded retirement steps are projected.
Actor DOM completion and actual Playwright PNG evidence remain distinct: this
campaign's Bombadil JPEG stream froze after refusal, so those JPEGs are not
recovered-paint evidence. See [validation](../VALIDATION.md).

## Reported histogram exemplar references (377)

The source probe is offline by default. Explicit `--run` posts uniquely scoped
ordinary OTLP to the existing collector and retains original input, schema,
image and raw histogram/trace rows without modifying configuration or resetting data.

```sh
python3 scripts/probe_histogram_exemplars_377.py
node verification/check_histogram_exemplar_probe_377.mjs artifacts/histogram-exemplars377/report.json
```

The public Go planner is `exploration.PlanHistogramExemplarContext(result,
stream, exportEndNS, ordinal)`; it replays the result, checks every raw row for
association and returns a detached scoped query. Browser projection has matching
generated parity cases. The actual journey reuses the existing navigation model:

```sh
GOO_HISTOGRAM_EXEMPLAR_377_REPORT=/workspace/goo/artifacts/histogram-exemplar-journey377/summary.json \
go test . -run '^TestQuintHistogramExemplarObserved377$' -count=1 -v
```

Run that command from this verification module with Quint available. It requires
a successful actual report; model read-budget mutants and independent trace/
namespace/export association mutants are judged separately. From the repository
root, the API checker also accepts `--histogram-exemplar-observations
artifacts/histogram-exemplar-journey377/summary.json` for actual wire validation.

The independent checker never invokes Goo's adapter or planner. It checks source
ID/time/order/stream association, stored Float64 bits and scope decoys, and rejects
three mutated reports. Exact reported references survive; original scalar type,
large-integer precision and filtered-attribute types do not. Product and runtime
checks are recorded separately in [validation](../VALIDATION.md) and the
[contract](../docs/HISTOGRAM_EXEMPLAR_REFERENCES.md).

## Unsupported exponential discovery (376)

`TestHegelUnsupportedMetricDiscovery376` drives the actual `Source.Discover`
transport with independently keyed metadata, varied typed environments/namespaces,
duplicated points and ordinary supported siblings. It checks exact identity,
point counts, dimension unions and the absence of exponential execution authority.
`TestUnsupportedMetricDiscoveryAvailabilityAndCap376` rejects ambiguous probes,
source failures/cancellation and an over-limit global population.

```sh
go test -run '^(TestHegelUnsupportedMetricDiscovery376|TestUnsupportedMetricDiscoveryAvailabilityAndCap376)$' -count=1 -v
```

The API checker accepts `--unsupported-metric-discovery-observations
artifacts/unsupported-instruments376/summary.json` from the repository root to
validate actual wire results and six rejecting controls.

The real `journeys/376-unsupported-instruments.spec.js` reuses retained 374/373
fixtures without ingestion. `GOO_UNSUPPORTED_INSTRUMENTS_BOMBADIL=1` also exercises
positive visible unsupported-metadata completion. This metadata-only path does
not fabricate an evaluation trace or imply exponential-kernel support. See the
[contract](../docs/UNSUPPORTED_METRIC_DISCOVERY.md).

## Grouped-row presentation (375)

The real browser journey `journeys/375-grouped-records.spec.js` records matched
baseline/final fixtures, native table geometry, Chrome AX diagnostics and actual
navigation. The Bombadil actor requires positive completion. Run the recorded
ledger check from this module with Quint available:

```sh
GOO_GROUPED_RECORDS_375_REPORT=../artifacts/grouped-records375/summary.json \
GOO_GROUPED_RECORDS_375_BASELINE_REPORT=../artifacts/grouped-records375-baseline/summary.json \
go test -run TestQuintGroupedRecordsObserved375 -count=1 -v
```

Independent admission checks geometry and exact scopes; the existing population
model checks recorded navigation and read budgets. Mutants prove moved/clipped
actions, changed child queries and extra stage reads are rejected. See the
[storyboard](../journeys/375-grouped-records-storyboard.md) and
[validation](../VALIDATION.md).

## Exponential source readiness (374)

`python3 scripts/probe_exponential_histogram_374.py` validates the 13-point fixture
offline using independent Fraction arithmetic. Explicit `--run` inspects the
existing collector/table, posts uniquely scoped real OTLP data, and retains raw
input/schema/rows without assigning an execution-support verdict.

`node verification/check_exponential_histogram_probe_374.mjs
artifacts/exponential-histogram374/report.json` independently verifies exact source
retention and seven corrupted-report controls. The original observation report
and OTLP bytes remain unchanged; write the printed verdict separately if retaining
it. General execution is deferred for documented source loss and native geometry
limitations. No synthetic browser/model trace is evidence of support; see the
[readiness decision](../docs/EXPONENTIAL_HISTOGRAM_READINESS.md).

## Native-view discovery (373)

`TestHegelNativeHistogramCatalog373` checks actual Go catalog pages against
independently sorted candidate IDs, then JavaScript page/reuse admission and
unchanged destination questions. `TestNativeHistogramWireCases373` and the Node
wire test consume `testdata/protocol/native-histogram-view-questions-373.json`.
Its 59 cases record runtime and schema expectations separately; millisecond/NS
enclosure remains runtime semantics. The API checker consumes the same bank.

The discovery/page tests exercise actual mounted metadata owners, stale row and
request leases, concurrent Inspect, partial/cursor constraints and compatibility.
`GOO_NATIVE_VIEW_LIBRARY_373_REPORT=/absolute/path/summary.json go test
-run TestQuintNativeViewLibraryObserved373 -count=1 -v .` validates actual recorded
facts. Independent metadata/provenance/scope/bin admission precedes the existing
model's acquisition-budget check; no synthetic navigation/completion is inferred.

## Typed distribution continuation (372)

`TestHegelTypedDistributionContinuation372` runs actual Go numeric selection
plans through JavaScript reply admission and question-link roundtrips, then Go
compile/membership checks against an independent exact int64 boundary corpus.
Forty cases include eleven synchronized response mutants, including changed
scope, numeric thresholds and duplicated remainder support arms. UI admission
checks the requested wire intent; Go remains the evaluator.

The three `tests/typed-distribution*-372.test.mjs` files exercise actual numeric
owners and trail behavior, plus extracted production producer/owner closures.
They check hidden/inert/disabled actions, same-result ABA, synchronous visible
pause, late replies, whole typed staging and source-free held return.

`GOO_TYPED_DISTRIBUTION_372_REPORT=/absolute/path/summary.json go test
-run TestQuintTypedDistributionObserved372 -count=1 -v .` consumes the genuine
journey report. Independent scope/coefficient/membership and held-state admission
precedes actual history/stage/read/back projection into the existing model.
Metadata planning is counted separately from source acquisitions. Required replay
rejects read-on-stage, reordered return and lost-predicate controls; it does not
fabricate a successful interaction script.

## Native histogram configuration reuse (371)

`TestHegelNativeHistogramReuse371` compares actual Go immutable-store/reuse and
JavaScript declaration behavior across whole destination scopes. Display changes
must leave SQL, parameters and measurement revision unchanged. Strict native
compatibility and complete-bin uncertainty are checked separately from source
authority. The focused browser-owner tests live in
`tests/native-histogram-reuse*-371.test.mjs`.

`GOO_NATIVE_HISTOGRAM_REUSE_371_REPORT=/absolute/path/summary.json go test
-run TestQuintNativeHistogramReuseObserved371 -count=1 -v .` consumes the actual
371 journey report. Independent admission checks immutable bytes, destination
question/bin provenance and observed action order. The existing drilldown model
checks acquisition budgets only; this projection invents no navigation or
completion. Read-on-Apply, reordered actions and donor-question mutants must fail.
Quint is required when this report-driven check is selected.

## Typed error-triage continuation (370)

`TestHegelTypedErrorTriage370` admits actual JavaScript plans through Go and
checks full typed scope plus independent raw service/type/namespace membership.
Mounted UI tests separately exercise current group anchors, creation-time leases,
suspend/resume and hidden or reattached callbacks.

`TestQuintTypedErrorTriageObserved370` consumes the genuine report through
`GOO_TYPED_ERROR_TRIAGE_370_REPORT`. Independent raw IDs/times, nullable groups,
complete child predicates, held parent and cancellation admission precede a
projection of actual fact names/read counters into the existing drilldown model.
Source-read and ordering mutants must fail; an absent report is not acceptance.

Use the existing `QuestionSession.identity` contract for record-question wire
equality, with ordinary validation at admission. Go can omit an empty predicate
value or inert scalar environment: that is distinct from changing the operator,
field, typed policy or scope. Keep membership oracles independent; canonical
transport equality does not prove the selected population. See
[validation](../VALIDATION.md) for actual execution and scope.

## Service native interval context (368)

`TestHegelServiceNativeContext368` compares Go plans and JavaScript held-export
admission for both record signals, exact integer boundaries and reported resource
identity. Generated mounted-owner schedules exercise retired callbacks, hidden
controls, renewed leases and replacement without inventing a capture receipt.

`TestQuintServiceNativeContextObserved368` requires the genuine browser report
through `GOO_SERVICE_NATIVE_CONTEXT_368_REPORT`. It admits actual held intervals,
raw record IDs, source counters and child cancellation before projecting recorded
facts into the existing population-drilldown model. Source-read and ordering
mutants must fail. The optional test is not acceptance without that report;
execution status belongs in [validation](../VALIDATION.md).

## Current RPC observations (357)

Forty generated cases compare actual bounded JavaScript witnesses and Go plans
against independent scoped raw-map membership, including optional method groups,
dual emission, precedence and native name/unit/type/engine-temporality constraints.
Twenty read-only fixture CTEs check both current and older SQL populations with
count, record-ID multiset and missing/empty/literal method-group parity.

```sh
GOO_RPC_357_CHURL=http://127.0.0.1:8123 go -C verification test -run '^Test(HegelCurrentRPC357|CurrentRPCCompiledSQL357|QuintCurrentRPCProtocol357)$' -count=1 .
```

The native observed checker is `TestQuintCurrentRPCObserved357`, using
`GOO_CURRENT_RPC_357_REPORT`. It reuses the selected-widget recovery model; the
independent adapter checks whole RPC scope/membership, fixed retry, supporting
record staging/Run and retained return. Native-only profile cases and manual
All spans remain direct native assertions. The early generated-wrapper smoke
accepts genuine recovery order and rejects duplicate retry while busy. See
[contract](../docs/CURRENT_RPC_PROFILE_357.md) and [validation](../VALIDATION.md)
for the current execution status and bounded model claims.

## Service-context authored templates (356)

Forty generated cases pass actual widget-question admission through JavaScript,
strict Go template expansion and JavaScript response admission. Independent
expectations preserve the destination's full typed scope, grouping and measures;
specimen scope, missing bindings and changed presentation cannot supply authority.

```sh
go -C verification test -run '^Test(HegelServiceTemplates356|QuintServiceTemplateProtocol356)$' -count=1 .
```

The protocol smoke invokes the real generated Quint wrapper before the native
campaign. It accepts completion and rejects implicit or unstaged reads. The
observed checker `TestQuintServiceTemplatesObserved356` uses
`GOO_SERVICE_TEMPLATES_356_REPORT` for actual inspect/apply/run/return facts,
separate whole-query/source membership admission and corruption controls. Native
execution status is recorded in [validation](../VALIDATION.md); the
[contract](../docs/SERVICE_TEMPLATES.md) distinguishes configuration reuse from reads.

## Independent widget recovery (354)

Forty Hegel state/swarm schedules drive the actual mounted dashboard owner with
an independent attempt/slot oracle. They check frozen questions, the shared
two-request budget, healthy DOM/result/clock preservation, failed-slot replacement,
unsupported capabilities and retired callbacks/late responses.

```sh
go -C verification test -run '^TestHegelWidgetRecovery354$' -count=1 .
GOO_WIDGET_RECOVERY_BOMBADIL=1 GOO_VERIFY_WIDGET_RECOVERY=1 bash scripts/run_journeys.sh journeys/354-widget-recovery.spec.js
```

The native journey requires `GOO_GENERIC_BINARY` pointing to the reviewed Go
binary. Its observed report is supplied through `GOO_WIDGET_RECOVERY_354_REPORT`
to `TestQuintWidgetRecoveryObserved354`. The small Quint model covers the selected
failed slot's retry/retirement lifecycle; it does not model the entire scheduler.
Six admission poisons and two protocol negatives complement actual source,
response, sibling-receipt and replacement-service assertions in the journey.
See [contract](../docs/WIDGET_RECOVERY.md) and
[storyboard](../docs/journeys/354-widget-recovery.md) for current acceptance status.

## Typed trace-wide search (340)

Existing 90 intersection and 70 contextual cases now include explicit resource
scope evidence. Forty generated five-policy cases check the actual JavaScript
request builder, Go compilation and reference results against an independent
presence/precedence oracle; missing and present-empty remain distinct. The
existing trace-search model gains a retained-Back branch for six-event typed
journeys, with strict completion, semantic mutations and source-budget negatives.

```sh
go -C verification test -run '^(TestHegelTypedTraceSearchEnvironment340|TestTypedTraceSearchPolicyContrasts340|TestQuintTypedTraceSearchModel340)$' -count=1 .
GOO_TYPED_TRACE_SEARCH_BOMBADIL=1 bash scripts/run_journeys.sh 340-typed-trace-search.spec.js
```

The observed checker uses `GOO_TYPED_TRACE_SEARCH_LEDGER` and
`TestQuintTypedTraceSearchObserved340`; the native harness supplies full actual
requests, witnesses, parent questions and both exact-trace signal queries.
See [contract](../docs/TRACE_SEARCH.md) and
[journey](../docs/journeys/340-typed-trace-search.md) for the entry paths and read
budgets. Models check effects, not source honesty or complete telemetry coverage.

## Two-window category populations (338)

Generated properties exercise the actual pure JavaScript projection across
independent ready, loading, failed and empty states, exact uint64 counts, literal
missing/empty identities and disjoint 2,000-value unions. The 21-step Quint model
checks baseline-only staging, explicit reads, return and save/export/reopen, with
mutated effects and unfinished prefixes as negative controls. The live journey
supplies its observed ledger to the same checker and separately exercises
failed-side retry and retirement of an actual held counted-values response.

```sh
go -C verification test -run '^Test(HegelCategoryPairProjection338|CategoryPairFullUnion338|QuintCategoryPairModelSmoke338)$' -count=1 .
GOO_CATEGORY_PAIR_BOMBADIL=1 bash scripts/run_journeys.sh 338-category-pair.spec.js
```

Use the configured writable `XDG_CACHE_HOME` for Hegel's native library. Model
conformance checks effects, while semantic properties and the native request/row
checks own count and scope claims. See the [contract](../docs/CATEGORY_PAIRS.md)
and [storyboard](../docs/journeys/338-category-pair.md).

## Paired categorical facets (337)

Forty generated cases exercise the actual JavaScript common-filter planner and
Go validation, predicate evaluation, SQL compilation and YAML round trips. The
17-step Quint effect model checks staging, independent operand reads, return,
save/export/reopen and completion, with eight mutated ledgers and an unfinished
prefix as negative controls. The native journey supplies an observed ledger to
the same checker; its Bombadil campaign independently exercises pending choices
and retained Run-handler refusal. Browser frames, rather than actor captures,
provide the current visual record.

```sh
go -C verification test -run '^Test(HegelPairedFacetAtomicScope337|QuintPairedFacetModelSmoke337)$' -count=1 .
GOO_PAIRED_FACET_BOMBADIL=1 bash scripts/run_journeys.sh 337-paired-facet.spec.js
```

See the [contract](../docs/PAIRED_FACETS.md) and
[journey](../docs/journeys/337-paired-facet.md) for scope, request accounting and
capture limitations. The model checks effects; predicate authority is checked
separately by the generated semantic cases.

## Saved-view restoration (335)

Generated history schedules exercise the actual population owner with deferred,
abort-insensitive definition reads. The observer fixture checks acquisition and
caller admission; the [native journey](../docs/journeys/335-saved-view-restore.md)
separately checks the real parent synchronization, rendering, controls and focus.

```sh
go -C verification test -run '^TestHegelSavedViewRestore335$' -count=1 .
node --experimental-test-module-mocks tests/saved-view-route-owner.test.mjs
GOO_SAVED_RESTORE_BOMBADIL=1 bash scripts/run_journeys.sh journeys/335-saved-view-restore.spec.js
```

## Comparison supporting records (334)

Thirty generated Go/JavaScript planner cases check both operand windows, typed
policy, missing/empty groups, full predicates and retired same-count source identity.
The [native journey](../docs/journeys/334-comparison-record-drill.md) separately
checks real records, role headings, retained return and late-response rejection.

```sh
go -C verification test -run '^TestHegelComparisonRecordDrill334$' -count=1 .
GOO_COMPARISON_RECORD_BOMBADIL=1 bash scripts/run_journeys.sh journeys/334-comparison-record-drill.spec.js
```

## Incident-flow correctness checkpoint (312)

The [real incident storyboard](../docs/journeys/312-incident-checkpoint.md) covers
Activity, discovered HTTP scope, POST selection, correlated trace and exact
Save/reopen. It rejects ABA/reattached old tray controls inside the current container,
blocks commands under a real filter draft, retires pending facet lookups and
explicitly removes only a control when promoting an eligible remainder question.
Fifty generated cases run actual JavaScript partition/lease/promotion through Go
view admission and YAML; the source adapter separately checks 972 bounded count/
offset/limit/lookahead states through its real transport interface.

```sh
go -C verification test -run '^TestHegelIncident' -count=1 .
./node_modules/.bin/playwright test journeys/312-incident-checkpoint.spec.js
go test ./exploration -run '312$' -count=1
```

These are targeted correctness checks and one controlled task, not a production
benchmark or a new proof of source completeness. The [active roadmap](../docs/ROADMAP_2026_11_02.md)
separates UI consolidation from measured HTTP/SQL acquisition work.

## HTTP method facets and category templates (311)

The [native storyboard](../docs/journeys/311-http-method-facet.md) follows actual
OTel discovery/customization, preserves exact questions and tests typed destination
reuse with a different category. Fifty Go↔JS/YAML cases check literal field binding,
profile/refusal boundaries and numeric query preservation. The eighteen-step
observed Quint replay rejects seven mutants and an unfinished prefix. It checks
workflow effects, not private source authority. A separate bounded Bombadil lane
preserves the HTTP marker, literal method field and duration measure through local
choices and explicit child reads.

```sh
go -C verification test -run '^(TestHegelHTTPMethodFacetTemplateScopeAndLiteralBinding|TestQuintHTTPMethodFacetModelSmoke)$' -count=1 .
./node_modules/.bin/playwright test journeys/311-http-method-facet.spec.js
```


## Declarative categorical facets (310)

The [native storyboard](../docs/journeys/310-declarative-facet.md) checks full-scope
counts beyond bounded rows, origin-safe pending Clear, portable import, child
continuity and checked presentation reuse. Fifty Go↔JS/YAML cases exercise the
actual declaration/projection/reuse owners. The twenty-step observed Quint replay
rejects seven mutants and an unfinished prefix; it checks workflow effects rather
than private source authority. A bounded optional Bombadil driver exercises scoped
value reads, local staging/Clear and explicit child Run/value acquisition.

```sh
go -C verification test -run '^(TestHegelDeclarativeFacet|TestQuintDeclarativeFacetModelSmoke)' -count=1 .
./node_modules/.bin/playwright test journeys/310-declarative-facet.spec.js
./node_modules/.bin/playwright test journeys/categorical-facet-components.spec.js
```


## Paired fixed-query windows (309)

The [native storyboard](../docs/journeys/309-paired-window.md) moves both fixed
questions while retaining independent selectors and presentation. Fifty actual
JavaScript transitions pass through Go validation/YAML and back to strict browser
admission. The fourteen-step observed model checks staging/read/write conservation,
rejects seven mutants and an unfinished prefix, and does not prove private source
authority. The optional bounded Bombadil driver covers local edit/discard/stage,
fresh-window staging and explicit Run through the same controls.

```sh
go -C verification test -run '^(TestHegelPairedWindowJSOutputAdmittedByGo|TestQuintPairedWindowModelSmoke)$' -count=1 .
GOO_PAIRED_WINDOW_BOMBADIL=1 ./node_modules/.bin/playwright test journeys/309-paired-window.spec.js
```


## Saved fixed-query cohorts (308)

The [journey and storyboard](../docs/journeys/308-saved-fixed-cohorts.md) check
source-free promotion, explicit fresh reads, Save, YAML and real CLI import into
an empty store. Fifty generated Go-to-JavaScript cases cover artifact round trips
and operand isolation. The observed twelve-step Quint trace rejects seven mutants
and an unfinished prefix; the model checks workflow effects rather than private
source authority.

```sh
go -C verification test -run '^(TestHegelFixedQueryViewArtifactRoundTripAndIsolation|TestQuintSavedFixedCohortModelSmoke)$' -count=1 .
./node_modules/.bin/playwright test journeys/308-saved-fixed-cohorts.spec.js
```

## Shared raw-span duration histograms (271)

The [real journey and storyboard](../journeys/271-duration-histogram-storyboard.md) cover exact eight-bin duration geometry, one-record inspection pages versus full group totals, source-bound gestures, manual bounds, explicit selected/rest reads, retired callbacks and Saved display. The 100 generated actual Go DTO → JavaScript cases include duration boundaries/zeroes/extreme counts, malformed tagged families and numeric histogram nonregression. Four producer controls reject unknown/null/duplicate/overflow groups.

```sh
go -C verification test -run '^(TestHegel(CanonicalDurationHistogram|TaggedNumericHistogram)|TestCanonicalDurationHistogramRefuses)' -count=1 -v .
./node_modules/.bin/playwright test journeys/271-duration-histogram.spec.js
GOO_DURATION_HISTOGRAM_LEDGER="$PWD/artifacts/scoped-271/model-trace.json" go -C verification test -run '^TestQuintDurationHistogramObservedBrowserLedger$' -count=1 -v .
```

Optional `GOO_DURATION_HISTOGRAM_BOMBADIL=1` runs the maintained 35-second external-driver campaign. The final run passed with 491 snapshots across eight phases, three explicit Explore reads and one comparison. The eight-step observed model checks read conservation and explicit selected/rest effects with seven negative controls and a prefix rejection. It does not prove private source or action authority. Keep compact ledgers and maintained frames; remove successful raw campaign directories.

## Independent histogram comparisons (270)

The [real journey and storyboard](../journeys/270-histogram-comparison-storyboard.md) compare independent captured and valid-value denominators, exact signed endpoints, local scale changes, explicit side-range planning/execution and immutable Saved views. The Hegel lane runs 100 actual Go canonical comparison DTOs through the real JavaScript constructor, validator and model, including empty/no-valid/diagnostic operands and malformed bindings, geometry and accounting.

```sh
go -C verification test -run '^TestHegelCanonicalHistogramComparison' -count=1 -v .
./node_modules/.bin/playwright test journeys/270-histogram-comparison.spec.js
GOO_HISTOGRAM_COMPARISON_LEDGER="$PWD/artifacts/scoped-270/model-trace.json" go -C verification test -run '^TestQuintHistogramComparisonObservedBrowserLedger$' -count=1 -v .
```

The six-step observed Quint model checks independent exact percentages and read/planner conservation, rejects seven altered traces and an unfinished prefix, and does not claim private action-authority verification. Optional `GOO_HISTOGRAM_COMPARISON_BOMBADIL=1` runs the maintained external-driver campaign. The final 35-second run passed with 492 snapshots across 11 phases, three explicit Explore reads and one side planner call. Keep its compact summary/ledger/model trace; remove successful raw campaign artifacts after review.

## Reproducible entry point

From the repository root, use `python3 scripts/verify_optional.py`. This is a
bounded required suite, not every historical browser ledger test. It checks the
exact Go version in `.go-version`, Node in `verification/toolchain.json`, Quint
in `package.json`/`package-lock.json`, and the clean sibling `quintgo` source at
the commit recorded in `verification/toolchain.json`. Hegel and Orchestrion stay
pinned by their separate modules' `go.mod`/`go.sum`; `-mod=readonly` refuses drift.

A clean workspace needs sibling directories `goo/` and `observability/`, because
both nested modules use relative replacements. Use your normal Git credentials:

```sh
# From the directory containing goo; only when this sibling does not exist:
git clone https://github.com/casselc/observability.git observability
git -C observability checkout --detach ca7ae8a6250f2af3623d0c0cad26c9710a6bbc4d
cd goo
# Install the Go version in .go-version and Node 24.19.0, then:
npm ci
python3 scripts/verify_optional.py --check
python3 scripts/verify_optional.py
python3 scripts/verify_optional.py --suite woven
```

For an existing sibling with other work, preserve it and create an isolated
parent directory with checkouts/worktrees of both repositories in that layout.
The runner never installs tools, switches commits, downloads a Go toolchain or
modifies sibling files. Initial Go dependency downloads use normal module/checksum
settings and credentials; subsequent cached runs work without downloads. Pin
updates are explicit reviewed changes, not an automatic pull of the sibling.

The offline suite requires four instrumentation initialization/concurrency/default
binding tests and five SDK isolation/Hegel accounting/deadline/Quint replay tests.
The woven suite uses the module-pinned Orchestrion CLI to compile and execute both
real HTTP preparation and goo annotation/OTel scenarios. A plain Go build does not
establish that weaving occurred. The runner selects the TypeScript Quint backend,
uses the same local Quint for direct tests and quintgo, disables workspace overrides
and toolchain auto-download, and refuses skipped tests (including subtests), empty
matches and missing named passes. It keeps no extra evidence bundle. Hegel's
writable native-library cache and existing failure database remain in use.

The full `go test ./...` inside this module still includes optional ledger tests
that skip without actual journey input. Those skips are appropriate there; they
are not a substitute for a passing required suite. Root Go/display/API gates stay
independent. XTDB and browser campaigns are separate opt-ins.

### Canonical fixed histograms — 269

```sh
go -C verification test -run '^TestHegelCanonicalHistogram' -count=1 -v .
./node_modules/.bin/playwright test journeys/269-scoped-histogram.spec.js
GOO_SCOPED_HISTOGRAM_LEDGER="$PWD/artifacts/scoped-269/model-trace.json" go -C verification test -run '^TestQuintScopedHistogramObservedBrowserLedger$' -count=1 -v .
```

The 100 generated cases pass actual Go source DTOs through actual JS contracts.
Independent integer/decimal oracles predict fixed bins, exact human-unit bounds,
exclusive max+1 sentinels and support partitions for int64/uint64/decimal64.
Malformed geometry/counts/support fails; imports preserve all bins without proof;
row subsets refuse rather than retaining a misleading full-population denominator.
Empty captures and nonempty populations with no valid values remain distinct.

The real journey selects a maximum signed bin without converting its sentinel
into a predicate value. Keyboard selection and exact-table inspection read
nothing; retired same-revision callbacks cannot plan; the current explicit Run
invokes the source-free Go planner and one child read. Saved bins remain read-only.
The observed seven-step model checks exact support/bin facts and request effects,
rejecting seven faults and an unfinished prefix, without claiming private proof.
Set `GOO_SCOPED_HISTOGRAM_BOMBADIL=1` for the optional 35-second UI campaign; it
passed with 241 snapshots across all eight phases, three Explore requests and one
source-free planner request. See the
[storyboard](../journeys/269-scoped-histogram-storyboard.md). Keep compact summaries,
model traces and current frames, not raw successful campaigns or capture stores.

### Exact status fractions — 268

```sh
go -C verification test -run '^TestHegelStatusFraction' -count=1 -v .
./node_modules/.bin/playwright test journeys/268-status-fractions.spec.js
GOO_STATUS_FRACTION_LEDGER="$PWD/artifacts/scoped-268/model-trace.json" go -C verification test -run '^TestQuintStatusFractionsObservedBrowserLedger$' -count=1 -v .
```

The 100 generated cases use actual Go source DTOs for grouped/time/summary status
counts and exact fractions, including uint64 extremes, all four classes, empty
denominators, generic ratio fields and held/projection operands. A held Go DTO
derivative tests unknown intervals without claiming an observed source state.
Malformed class partitions, fraction references, unsafe numeric literals and
incompatible cells must fail. Unit `1` alone does not make a value a percentage.

The real 103-span journey checks independent 1/100 frontend operands and fixed 1%
geometry after Find and after an explicit frontend-only Run; the query total
changes while this row's denominator does not. It verifies exporter Unset behavior,
known-empty timeline fractions, mixed numeric/duration support, retained baseline
percentage-point comparison, status-only Saved summary and read-only staging.
The small observed model rejects seven faulty traces and an unfinished prefix;
it is a projected UI/data-effect check, not private authority or source proof.
Use `GOO_STATUS_FRACTION_BOMBADIL=1` for the optional 35-second real UI campaign;
it passed with 206 snapshots across all 11 phases and three explicit Explore
requests, ending at the unchanged 1/100 row fraction.
See the [storyboard](../journeys/268-status-fractions-storyboard.md); keep compact
summaries/model traces and actual documentation frames, not raw successful runs.

### Ordinary Distribution shares — 267

```sh
go -C verification test -run '^(TestHegelDistributionPartitionShares|TestHegelDistributionMeasureConservation)$' -count=1 -v .
./node_modules/.bin/playwright test journeys/267-distribution-shares.spec.js
GOO_DISTRIBUTION_SHARE_LEDGER="$PWD/artifacts/scoped-267/model-trace.json" go -C verification test -run '^TestQuintDistributionSharesObservedBrowserLedger$' -count=1 -v .
```

The 100 generated cases use actual Go-produced dataset DTOs and the actual JS
share/Find/order helpers. They preserve null vs empty categories, exact uint64
counts and support; test zero populations, separate-read disagreement and partial
coverage; and refuse full-population shares for advisory imports or row subsets.
Find and ordering return original frozen row references, preserve denominators,
and do not change the measured scope. Numeric measures keep exact values/support.

The real browser journey uses four OTLP spans split 3/1 across two services. Find
must leave the worker at 25% including bar width; local view/measure/order changes
read nothing. It also checks signed-measure table fallback, baseline scope,
same-revision retired callbacks, explicit Stage → Run, and read-only Saved shares.
The observed eight-step Quint model checks display/effect conservation, not
private proof or ownership state; seven fault controls and a prefix must fail.
Set `GOO_DISTRIBUTION_SHARE_BOMBADIL=1` for the optional 35-second campaign, which
passed with 537 snapshots across all 12 phases and three explicit Explore requests.
See the
[storyboard](../journeys/267-distribution-shares-storyboard.md). Keep compact
summaries/model traces and current frames; raw successful campaigns are disposable.

### Execution-owned scoped actions — 266

Run from the repository root:

```sh
go -C verification test -run '^TestHegelScopeAction' -count=1 -v .
./node_modules/.bin/playwright test journeys/266-scope-actions.spec.js
GOO_SCOPE_ACTION_LEDGER="$PWD/artifacts/scoped-266/model-trace.json" go -C verification test -run '^TestQuintScopeActionsObservedBrowserLedger$' -count=1 -v .
```

Two Hegel suites run 100 generated cases against the actual JavaScript action
context and Go-produced snapshot DTOs: epoch changes, identical-handle rebinding,
revocation, inactive/draft owners, named baseline roles, cross-owner or cloned
bindings, exact member claims, and direct projection lineage. Root replacement
invalidates children while sibling projections coexist. Resolver calls perform
no source IO. A cloned valid data intent is deliberately allowed under its
current host binding; data events are not authentication nonces.

The real browser journey proves an unchanged query/population can return the
same content revision at a different read clock while old facet/group/window
callbacks remain retired. It forces event dispatch on retained disabled buttons
to exercise the host action pipeline beyond disabled-DOM behavior; Hegel calls
the resolver directly to isolate its fencing. Leaving
and returning keeps charts inspectable but requires Run before staging again.
Draft edits and cancellation also refuse old callbacks. The small observed Quint
trace uses `fence` only as a projected lifecycle counter, never as the internal
Session generation. Seven fault controls and an unfinished prefix must fail.

Set `GOO_SCOPE_ACTION_BOMBADIL=1` on the browser command for the optional campaign.
The 35-second campaign passed with 457 snapshots across all nine phases and three
explicit Explore requests; the real journey additionally checks edit/cancel.
Retain its compact summary, model trace and current documentation frames; raw
successful campaign screenshots/logs are disposable. See the
[storyboard](../journeys/266-scope-actions-storyboard.md) for limits and frames.

### Immutable snapshot admission and projections — 265

Run these additional view-contract checks from the repository root:

```sh
go -C verification test -run '^(TestHegelSnapshotConstructionProjection|TestHegelSnapshotDefensiveBoundary|TestQuintSnapshotConstructionLedger)$' -count=1 -v .
./node_modules/.bin/playwright test journeys/265-snapshot-boundary.spec.js
GOO_SNAPSHOT_AUTHORITY_LEDGER="$PWD/artifacts/scoped-265/model-trace.json" go -C verification test -run '^TestQuintSnapshotAuthorityObservedBrowserLedger$' -count=1 -v .
```

The two Hegel suites run80 generated cases against the actual JavaScript
constructors, using the Go `Source.Fetch` DTO producer with a bounded fake physical
source. Exact large counts, numeric support and rational values survive admission,
import and local projection. Checks cover all-keys identity, fresh imported
identities, private source instances, deep freezing, zero local source IO,
accessor/cycle/prototype refusal and byte/node/depth budgets. Complete-only display
requires the admitted source witness; copying public flags cannot retain it.
In a cloud workspace with a read-only default cache, select a writable native
cache with `XDG_CACHE_HOME=/workspace/.cache` when running Hegel.

The browser journey uses real OTLP ingestion and independently checked ClickHouse
records. It records one exploration request across source → copied row → projected
row → restored original; its model trace has four completed steps. The same Go
Quint checker validates both constructor and observed browser traces and rejects
seven proof/read/row/origin faults plus an unfinished prefix. The model projects
local ownership and issued exploration requests; it proves neither source
truth/authentication nor upstream telemetry completeness. SQL reads within one
exploration request remain separate source observations.

`GOO_SNAPSHOT_BOMBADIL=1` enables the35-second source-backed campaign. The accepted
run reached all eight phases in706 snapshots, including invalid-replacement
withdrawal. Keep the compact campaign summary, ownership trace and storyboard
frames; successful raw campaign output can be removed. See the
[executable storyboard](../journeys/265-snapshot-boundary-storyboard.md).

### Thin lab check

Against an already running lab, with `requirements-api.txt` installed in the
selected Python environment:

```sh
python3 scripts/verify_optional.py --suite lab --check
python3 scripts/verify_optional.py --suite lab
```

This calls the existing read-only deployed API checker: the served spec must match
the checkout, and real catalog, discovery, records and trace-search/refusal
responses must satisfy it. It performs bounded source queries; it starts no Docker
services, publishes no records and resets no volumes. It is usable on a freshly
started lab but does not claim collector-ingestion or sample-workload readiness.
Use the existing Compose smoke/journey commands for that separate scope. Lab mode
requires API Python dependencies and the running server, not the sibling toolchain.


Journey 105 adds observed source-free parent returns and cancellation of a delayed real fixed response to the entry Quint protocol. Its ledger counts both tail and fixed requests; `fixedRead` permits an explicit child read while the parent remains paused, and local returns must keep that total unchanged. The shared Bombadil filter actor also opens a fixed child and returns to the same paused selection.

Journey 104 and `verification/bombadil/live-filters.ts` cover live filter staging and explicit fixed-query continuation. `TestHegelLiveFilterStateSwarm` checks applied-selector isolation, exact namespace/value identity, deduplication and immutable snapshots against the actual JavaScript filter model.

Live entry uses `TestHegelEntryIntentStateSwarm` against the actual JavaScript intent gate. Journeys 102/103 feed observed request counts and lifecycle transitions into `stream_entry.qnt` through quint-go (`GOO_STREAM_ENTRY_LEDGER`); five rejecting controls catch hidden reads, duplicate startup, missing resume gaps and overflow. `GOO_ENTRY_BOMBADIL=1` enables the bounded stream-entry browser actor. See [Live Activity](../docs/LIVE_ACTIVITY.md).

The optional [Bombadil coordinator](../docs/BOMBADIL_TESTING.md) complements these
semantic checks. `GOO_CROSS_APP_QUINT=1 npm run test:cross-app` from the repository
root validates a real report → source readiness → goo display → exploration ledger
through qobs/quint-go. `go test -run TestQuintCrossAppProtocolRejectsMutations`
checks a labelled protocol fixture and twelve rejecting controls without a running
lab. The live-ledger test explicitly skips unless `GOO_CROSS_APP_LEDGER` is supplied.
`npm run test:generated-campaign` now uses `connect.Generate` to produce a seeded
nine-step schedule and `connect.Driver` to check the actual browser handler effects
against its ITF poststates. It requires the running lab and is opt-in; model/projection
fixtures run with `go test -run TestQuintGenerateBrowserCampaign` without browsers.
The live observation test skips unless `GOO_CAMPAIGN_OBSERVATIONS` is supplied.

`npm run test:fault-campaign` exercises ordinary Python OTel retry, rejection and
stalled-work paths. Every inspection is checked against `model/fault_observation.qnt`.
`go test -run 'Test(QuintFaultEvidenceContract|HegelFaultEvidenceProjectionStateSwarm)'`
runs the protocol/negative fixtures and 50 Hegel state/swarm sequences (20 steps)
without a live lab. The Hegel test uses one persistent Node process to execute the
actual test-oracle JavaScript projection. It checks ordering/duplicate invariance,
withdrawal of certainty on conflicts and absence semantics, not production durability.
The live fault-ledger test skips unless `GOO_FAULT_LEDGER` is supplied.

This separate Go module keeps Hegel's native loader/development dependencies out
of the runtime module. It uses hegel-go **0.9.8** (embedded libhegel 0.43.4), Quint
**0.33.1**, and the checked-out sibling `observability/quintgo` tools. No sibling
source is modified. All Goo modules and the sibling tool module require Go 1.27+;
[`.go-version`](../.go-version) pins the validated compiler. The root CI job
checks root, instrumentation and both examples. These two verification modules
still need the sibling checkout and native/model tooling described here; a green
root CI job does not establish that they passed.

From the root, install JavaScript tools with `npm ci`, then:

```sh
go test ./...
python scripts/check_portable.py
python scripts/check_lifecycle.py
npm run model:check
npm run model:test
cd verification
go test -v ./...
```

In the cloud workspace, initialize the Go PATH/GOPATH/GOCACHE as documented in
`docs/PORTABLE_COMPILER.md`. Also set `XDG_CACHE_HOME=/workspace/.cache` so Hegel
can materialize its checksum-verified embedded library in a writable directory.
Keep TLS and Go module checksum verification enabled. A browser binary is not
needed for these checks.

## Owned instrumentation runtime

`TestHegelOperationAccountingStateSwarm` constructs fresh providers and a direct
`instrumentation.Runtime` per generated case. It checks active invocations,
completed-call and histogram counts, and explicit outcome baselines through start,
success/error/panic and repeated-finalization schedules. `TestOwnedRuntimeSDKIsolation`
checks parallel identical-name runtimes with separate real SDK providers, spans,
events and metrics. These checks never reset the process default binding.

The woven scenario suite binds one explicitly constructed runtime before invoking
annotated functions. Run it through Orchestrion, once per test process; plain Go
compilation does not weave annotations. Instrumentation module tests separately
cover constructor failures, bounded initialization, concurrent finalizers and
one-time default binding (in a subprocess). See [startup semantics](../docs/GOO_ANNOTATIONS.md#runtime-ownership-and-startup).

## Hegel

- Exact deadline inclusion and duplicate delivery invariance: 300 requested cases.
- Invisible later input cannot change historical visible evidence/facts: 200
  requested cases, including a delivery exactly at the exclusive cutoff.
- The real preparer under state/swarm sequences of accept, terminal, duplicate,
  basis advance and snapshot: 150 requested cases, up to 30 steps each, with
  projection and archived-receipt invariants checked after every enabled step.

Hegel automatically chooses per-case rule subsets for swarm testing. This is a
sequential lifecycle state machine; no unsupported concurrency claim is made.
`PBT_SCALE=10` increases case counts. Shrunk examples persist outside the checkout
under the OS temporary directory's `goo-hegel` path.

## Quint and quint-go

The small [model](model/lifecycle.qnt) covers one logical subject, an on-time
terminal delivered at custody time 95, strict basis bounds 80/95/96/100,
idempotent duplicate deliveries, and up to three retained evaluation snapshots.
It intentionally does not model arbitrary schemas, clock skew, distributed
publication, conflicting payloads or the complete preparation implementation.

`connect.Generate` produces eight seeded MBT traces of twenty steps. A
`connect.Driver` dispatches every action to the real `lifecycle.Prepare` harness
and compares model state, observations and archived snapshot counts after each
step. This is implementation replay, not merely running the model alone.

Separately, `qobs` records a real Go lifecycle sequence. `validate.NewChecker`
checks that observed trace against the model using [binding.yaml](model/binding.yaml).
A deliberately impossible observed good count must fail conformance; it is an
expected rejection and a test of the checker, not a known application defect.

The tests retain generated ITF traces, native observed steps and a validation
summary in `artifacts/verification/` (ignored generated output). Override the
location with `GOO_VERIFICATION_OUT`, or the Quint binary with `QUINT_BIN`.

`npm run model:test` additionally explores 100 simulated model traces at 30 steps
against the `safety` invariant. This is bounded simulation, not exhaustive model
checking. Expand the model and test boundaries alongside implementation changes;
do not interpret conformance to this small abstraction as proof of all behavior.

## Semantic package properties

`go test -run TestHegelPrebuilt -v .` generates missing/incorrect inventory
contracts across the ten profiles. It checks scope isolation, conservative
compatibility, ordering and duplicate invariance. This is contract-shape
verification, not proof of source completeness or a package-expansion model.

## Optional compiler-assisted model observations

`weaving/` is a separate module for Orchestrion/quintgo aspects at the actual
HTTP preparation seam. It has its own tool dependency graph and does not alter
the root runtime module. See ../docs/INSTRUMENTATION.md for commands, model
scope and toolchain compatibility notes.

The native suite also includes `TestHegelOperationAccountingStateSwarm`: 100
requested sequences of up to 30 steps exercise the actual OTel active-operation
accounting across start, error/panic completion and repeated finalization.
The optional woven SDK conformance scenario is documented in GOO_ANNOTATIONS.md.

Operation selection checks now execute the actual Node/browser kernel:
`go test -run TestHegelOperationHeatmapSelection -v .` generates 100 cases with
exact-ns boundaries and UInt64 duration edges.
`go test -run TestQuintObservedOperationNavigation -v .` validates a four-action
fixture trace with quintgo and rejects incorrect cell membership. See
[the scope and live browser journey](../docs/OPERATION_DRILLDOWN.md).

[Subject navigation](../docs/SUBJECT_NAVIGATION.md) adds an actual SDK scope check,
`TestHegelSubjectScopeIsolation` (100 generated cases), and a fifth subject action
in the observed Quint navigation fixture with cross-tenant rejection.

`TestHegelOperationPackagePlanning` adds 150 generated cases for deterministic
nonmutating YAML-derived plans, typed resource bindings and view-sensitive
revisions. See [operation packages](../docs/OPERATION_PACKAGES.md).

Native counters add `TestHegelCounterStateSwarm` (100 sequences, up to 30 actions)
and `TestQuintObservedCounterEpochs` (five actual evaluator observations plus
restart-rate rejection). [Semantics and live journey](../docs/NATIVE_COUNTERS.md).

Native histograms: `go test -run 'TestHegelHistogram|TestQuintObservedHistogram' -v .`
runs 100 state/swarm sequences, 150 generated merge cases and observed-trace
validation with reset/incompatible-merge negative controls. Model and bindings
are `model/histogram.qnt` and `model/histogram.yaml`; generated evidence is under
`../artifacts/`. See [native histogram limits](../docs/NATIVE_HISTOGRAMS.md).

Error ratios: `go test -run 'TestHegelErrorRatio|TestQuintObservedErrorRatio|TestHegelOperationAccounting' -v .` validates 100 ratio state/swarm sequences, explicit runtime outcome baselines, six observed Quint steps and four negative controls. Bindings/model are `model/ratio.yaml` and `model/ratio.qnt`; see [semantics](../docs/OPERATION_ERROR_RATIOS.md).

Fleet coverage: `go test -run 'TestHegelFleet|TestQuintObservedFleet' -v .` runs 100 state/swarm sequences and six observed Quint steps, with four negative controls. See `model/fleet.qnt`, `model/fleet.yaml` and [fleet limits](../docs/FLEET_COVERAGE.md).

Bounded comparisons: `go test -run 'TestHegelComparison|TestQuintObservedBounded' -v .` runs 100 state/swarm sequences and six observed Quint steps with three negative controls. See `model/comparison.qnt`, `model/comparison.yaml` and [comparison semantics](../docs/FLEET_COMPARISONS.md).

Saved investigations: `go test -v -run "Test(HegelInvestigation|QuintObservedInvestigation)" ./...` exercises immutable store state/swarm sequences and observed Quint transitions with rejected mutated-history/question controls. Model: `model/investigations.qnt`.

Exploration: `go test -v -run "Test(HegelExploration|QuintObservedExploration)" ./...` explores AST/filter/presence/page state and validates observed search→page→trace→logs against `model/exploration.qnt`, with negative population/scope/identity controls.

Cohort comparison adds a Hegel state/swarm machine for changing populations,
source disagreement and scope drift, plus Quint observed pin/selection/empty/changed/
scope-change validation with three negative controls. `cohorts_test.go` exercises
the actual Go comparison kernel; it does not claim verification of the browser or
source authenticity.

Telemetry-package verification adds Hegel state/swarm edits, save/reopen and window
changes over real pure/compiler/store functions, including adversarial string
round trips and immutable prior revisions. Quint observes draft/save/edit/reopen/
apply and rejects both a mutated stored definition and time/page leakage into
reusable semantics. Generated Go templates also pass the real annotation scanner
in root HTTP tests. These checks do not certify source coverage or source equivalence.

Discovery verification: `go test -run 'TestHegel(DiscoveryContextStateSwarm|DurationBucketPartition)$' -count=1 .`
checks clipped same-service context, page-independent counts and a complete disjoint
span-duration partition. With the real lab, run `GOO_DISCOVERY_QUINT=1 npx playwright test journeys/discovery.spec.js`
from the repository root. The browser ledger feeds `TestQuintDiscoveryLiveLedger`
through `model/discovery.yaml`; Go references validate the actual captured questions,
and negative controls alter context bounds, trace environment and saved grouping.
The model validates this bounded protocol, not ingestion completeness or causality.

`npm run test:discovery-campaign` from the root additionally runs the dedicated
Bombadil discovery actor for 60 seconds over the same isolated fixture. A required
prefix reaches trace/context paging, quick search, duration groups and package
preview/reuse before random actions. The driver requires full duration counts
beyond the record-page limit and passes the actor's own captured questions through
the discovery model, with negative controls and artifacts beside the browser trace.

Observed inventory: `go test -run TestHegelInventoryStateSwarm -v .` exercises
observe/reset accounting. Journey 31 always invokes `TestQuintInventoryLiveLedger`
with actual browser questions and three rejecting controls. See
[service inventory](../docs/SERVICE_INVENTORY.md); the optional Bombadil campaign
checks read-only UI actions and source-derived invariants over the same fixture.

General capture continuity: `go test -run TestHegelCaptureStateSwarm -v .` explores
60 sequences of up to 15 capture/refresh/source-change steps and verifies old
receipts and all retained pages. Journey 32 always invokes
`TestQuintCaptureLiveLedger` with actual receipt/page/successor/reopen data and four
negative controls. `npm run test:captures-campaign` adds read-only Bombadil paging
and inspection with data-aware invariants. See [the contract](../docs/GENERAL_CAPTURES.md).

Core workbench checks: `go test . -run TestHegelDurationSummaryStateSwarm` runs
100 state/swarm sequences up to 30 steps (append/reset/reverse, uint64 extremes,
exact sums, permutation and record-page independence). Journey 33 invokes
`TestQuintCoreBasicsLiveLedger` over actual measure/save/reuse/discover/cancel
observations. Five rejecting controls corrupt p95, archived sum, ambiguous parent
classification, cancellation observation and reused environment. This is observed-trace conformance;
it does not establish source completeness or all browser/database scheduling.

Grouped durations: `TestHegelGroupedDurationConservation` checks 100 generated
populations including uint64 extremes; sums/counts conserve across disjoint groups.
`TestQuintGroupedMeasuresLiveLedger` checks real measure/save/page observations,
with rejecting controls for wrong total p95, omitted saved group and altered page
group. Typed comparisons ignore JSON indentation while preserving exact integers
and missing/empty values. This is observed conformance, not proof of completeness.

`error_comparison_test.go` adds 100 Hegel state/swarm sequences of 25 steps for changing counts, source disagreement, environment and fixed windows. Journey 35 writes the real `GOO_ERROR_COMPARISON_LEDGER`; its Quint adapter validates measure/compare/save/reopen and rejects four corrupted ledgers. The saved-only Bombadil actor exercises all comparison measures. See [contract](../docs/ERROR_COMPARISONS.md).

`context_notes_test.go` adds 60 Hegel sequences of 15 state/swarm steps over actual local notes/marker storage, including preserved branches/history and half-open environment/window context. Journey 36 writes `GOO_CONTEXT_LEDGER`; Quint checks observed draft/revision/branch/reopen operations and six rejecting controls. See [contract](../docs/WORKBENCH_CONTEXT.md).

Scoped recipes: `go test -run TestHegelRecipeStateSwarm -count=1 -v .` checks
100 sequences of 25 recipe/signal/scope/predicate steps. The live journey writes a
ledger consumed by `TestQuintRecipesLiveLedger` (set `GOO_RECIPES_LEDGER`); its
preview/run/capture/narrative/reuse conformance checks have six rejecting controls.
`GOO_RECIPES_BOMBADIL=1 bash scripts/run_journeys.sh journeys/recipes.spec.js`
from the repository root includes the preview-only browser guard campaign.

## Shared measurements

`TestHegelMeasurementStateSwarm` runs 120 requested sequences of up to 35 steps
against the actual package adapter and gauge kernel: independent streams, random
observations, permutation invariance, immutable result replay and rejecting scope
tampering. Root tests additionally check freshness/conflicts, bounded input,
Float64 counter precision, lifecycle first-observation custody/corrections and
source-free general capture reopening after a source outage.

`journeys/measurements.spec.js` writes a real four-family ledger. The
`TestQuintMeasurementsLiveLedger` qobs/quint-go checker validates preview → execute
→ capture → reopen → refresh → document → reuse and rejects seven mutations. It
skips without `GOO_MEASUREMENTS_LEDGER`; browser execution supplies the ledger.
This protocol model checks the declared observations, not arbitrary distributed
scheduling. Existing lifecycle MBT covers the preparer separately. Optional
`GOO_MEASUREMENTS_BOMBADIL=1 bash scripts/run_journeys.sh journeys/measurements.spec.js`
checks source-free package preview/edit guards through a real browser.


Metric discovery: `metric_discovery_test.go` uses Hegel to preserve empty optional
version/schema metadata and distinguish versioned streams.
`metric_discovery_live_test.go` validates the real SDK → discovery → definition →
evaluation ledger against `model/metric_discovery.{qnt,yaml}` and rejects mutated
service, definition and evidence-basis ledgers. Storyboard 39 supplies the ledger;
`GOO_METRIC_DISCOVERY_BOMBADIL=1` also exercises discovery/scope-invalidation UI
invariants without evaluating or capturing measurements.

Investigation workspace: storyboard 41 supplies `GOO_INVESTIGATION_LEDGER` for
`TestQuintInvestigationWorkspaceLedger`. The quint-go model validates question-first
creation, exact span/log/metric citations, preserved parent/root lineage, fresh
reuse of the same definition and source-free reopening. Six mutated ledgers must
be rejected. Hegel's existing context state/swarm now mutates and forks the complete
question/finding/open-question brief and checks stored history. The new Bombadil
specification edits/reverts the brief while checking exact evidence references.

Contextual follow-ups: `TestHegelFollowupStateSwarm` selects observations, checks
same-population/identity/time guarantees and mutates returned plans while asserting
that stored evidence stays immutable. The state test exposed shared predicate
objects between returned actions; each plan now owns an independent copy.
Storyboard 42 supplies `GOO_FOLLOWUPS_LEDGER` for `TestQuintFollowupsLiveLedger`:
preview → duration/status → trace → logs → resources → gap → reopen. Seven mutated
ledgers must be rejected. `verification/bombadil/followups.ts` explores source-free
question previews while retaining exact references and explicit scope explanations.


Scope consolidation: the existing recipe/follow-up Hegel state/swarm checks now
validate shared descriptors, composed transforms and independent metadata, using
OTel/custom attribute names. The live follow-up ledger rederives the complete plan
and rejects nine mutations, including false population grain and relationship
metadata. Recipe replay compares the full shared plan. Bombadil follow-up invariants
require a checked same-population preview with explicit unbound convention metadata.
The existing model protocol is retained; these are stronger observed-value checks,
not a new proof of all telemetry semantics. See docs/QUESTION_SCOPE.md and VALIDATION.md.


Grouped time series: `TestHegelGroupedSeriesStateSwarm` exercises late input,
interval and inspection-page changes while preserving complete count/duration-sum
accounting and explicit no-data cells. Storyboard 43 produces a real collector/
ClickHouse ledger for `TestQuintGroupedSeriesLiveLedger`, with seven rejecting
controls for unit, boundary, local-read, capture-group, reuse-scope and reopen drift.
Its Bombadil actor explores local mean/p95/filter controls while stored evidence
and the captured scale remain fixed. The model observes a bounded plan → execute →
inspect → capture → reuse → reopen protocol; it does not prove all schedules or
telemetry completeness. See RECORD_MEASURES.md and VALIDATION.md for actual results.

## Numeric attribute measures

`go test -run TestHegelNumericBinding -count=1 -v .` checks valid-only arithmetic,
partition conservation and state/swarm appends, declared-type edits, paging and
frozen summaries (100 requested sequences, 25 steps for the state suite).
`GOO_NUMERIC_BOMBADIL=1 bash scripts/run_journeys.sh journeys/numeric-measures.spec.js`
from the repository root executes storyboard 44 with ordinary OTLP spans/logs and
writes a live ledger under `artifacts/numeric-measures/`. It checks signed,
unsigned and resource totals, groups and every time cell against reference values,
then runs the existing six-stage custody Quint model through quint-go. Eleven
mutations must be rejected: units/parsing policy, coverage, exact sum, cell bounds,
local source reads, reuse and reopen custody. The Bombadil actions switch local
numeric measures and search; invariants retain coverage and frozen evidence.
This is bounded controlled integration telemetry, not a completeness certificate.

## Question execution lifecycle

`TestHegelQuestionSessionStateSwarm` generates edits, fresh/fixed scope, starts,
cancels and out-of-order publish/fail completions. It executes the real JavaScript
session and compares every snapshot to an independent Go oracle (100 requested
sequences, 25 steps). `model/question_session.qnt` models generation/phase/publication
ownership; the live `TestQuintQuestionWorkbenchLive` checks observed transitions,
typed questions and service-discovery/capture custody with nine rejecting controls, including a duplicate publication on retry.
Run storyboard 45 with `GOO_QUESTION_BOMBADIL=1` through the standard journey wrapper.
The new Bombadil actor is source-free and bounded; existing discovery campaigns
now target the single Run action and preserve authored OR with AND shortcuts.

### Service browsing

`TestHegelServiceSuggestionScope` invokes the actual JavaScript suggestion planner
with generated fixed bounds and preferred/legacy/absent database attribute keys.
`TestQuintServiceBrowserLive` consumes `GOO_SERVICE_BROWSER_LEDGER`, checks the
three independent read scopes, narrowed HTTP question, local return and native
preview scope, and rejects six scope/selector/read mutations. Storyboard 46 writes
that ledger; `GOO_SERVICE_BROWSER_BOMBADIL=1` adds the 30-second service actor.

### Metric-only service discovery

`TestHegelMetricServiceBounds` generates native signal counts and fixed windows,
checks exact returned scope and rejects the exclusive upper timestamp bound.
`TestQuintMetricServicesLive` consumes `GOO_METRIC_SERVICES_LEDGER` from storyboard
47 and rejects seven count, scope, identity, dependency and local-read mutations.
`GOO_METRIC_SERVICES_BOMBADIL=1` enables the matching discovery/service/native
preview actor. Unit tests also cover malformed rows, duplicates, bounds, parameter
isolation and the global cardinality budget.

### Unified service catalog

`TestHegelServiceCatalogGrain` executes the actual JavaScript planner across 100
requested generated service/signal sets, including UInt64 counts beyond JS numeric
precision. Storyboard 46/48's observed ledger now includes actual catalog rows and
source scope. `TestQuintServiceBrowserLive` checks four independent service reads
and rejects eight scope, identity, custody, implicit-read and mixed-grain mutations.
Updated Bombadil actors use the single catalog entry.

Record-question links: `TestHegelQuestionLinkRoundtrip` generates 100 requested
scope/literal/view cases through the actual JavaScript URL codec and session
staging, including stale-response rejection. `TestQuintQuestionLinksLive` consumes
`GOO_QUESTION_LINKS_LEDGER`, produced by storyboard 49, with three rejecting
mutations for restore/history reads and changed source scope. The model is
`model/question_links.{qnt,yaml}`; the navigation actor is
`bombadil/question-links.ts`. Enable it with `GOO_QUESTION_LINKS_BOMBADIL=1` when
running `journeys/question-links.spec.js` through the normal wrapper.

Mixed investigation steps: `TestHegelInvestigationSteps` runs 100 requested cases
through the actual JavaScript envelope codec and verifies typed Go validation,
window relationships and detached native identity. `TestQuintInvestigationStepsLive`
reads `GOO_STEPS_LEDGER` from storyboard 50 and checks observed save/reopen/run
read counts with seven rejecting controls. Its model is
`model/investigation_steps.{qnt,yaml}`. Enable the saved-card exploration actor
with `GOO_STEPS_BOMBADIL=1`; the actor reopens records/native steps via ordinary
investigation controls and never runs a source query.

The existing `TestHegelContextNotesStateSwarm` also includes typed record/native
card creation and detached question-scope revisions after forks. Its 60 requested
15-step scenarios retain the history/context invariant across saves, ordering and
scope changes.

Linked evidence: `TestHegelLinkedEvidenceDifference` runs 100 requested cases
through actual JS capture projection/difference functions.
`TestHegelLinkedEvidenceStateSwarm` exercises 60 requested 15-step link/save/fork
scenarios against the Go store. `TestQuintLinkedEvidenceLive` consumes
`GOO_LINKED_LEDGER`; its model checks capture reads, failed publication, recovery
and read-free reopening with seven negative controls. Enable the stored-history
Bombadil actor with `GOO_LINKED_BOMBADIL=1` for storyboard 51.

Stored capture comparison: `go test -run TestHegelStoredComparison -v .` checks
100 requested precision/immutability/compatibility cases. Storyboard 52 writes
`GOO_EVIDENCE_PAIR_LEDGER` for `TestQuintStoredComparisonLive` (four rejecting
controls). `GOO_EVIDENCE_PAIR_BOMBADIL=1 bash scripts/run_journeys.sh
journeys/evidence-comparison.spec.js` also explores stored selections for 30 seconds.

Saved comparisons: `go test -run TestHegelSavedComparisonStateSwarm -v .` requests
60 scenarios of 15 save/fork/finding/order steps. Storyboard 53 writes
`GOO_SAVED_PAIR_LEDGER` for `TestQuintSavedComparisonLive`, with six rejecting
controls. Run `GOO_SAVED_PAIR_BOMBADIL=1 bash scripts/run_journeys.sh
journeys/saved-comparison.spec.js` for the real shared-browser/recovery journeys
and 30 seconds of frozen-card exploration.

Native window comparisons: `go test -run TestHegelNativeWindowComparison -v .`
requests 100 exact-rate, histogram share-conservation/layout-refusal, reversal, immutability
and reset-refusal cases. The source
is `native_window_comparison_test.go` (avoid the OS-specific `_windows_test.go`
suffix). Storyboard 54 writes `GOO_NATIVE_WINDOWS_LEDGER` for
`TestQuintNativeWindowsLive`, with six rejecting controls. Run
`GOO_NATIVE_WINDOWS_BOMBADIL=1 bash scripts/run_journeys.sh
journeys/native-windows.spec.js` for the live OTLP and frozen-reopen workflow.

## Observed window discovery

`TestHegelWindowDiscoverySupport` generates modern nanosecond offsets, gaps/flags
and multiple exact streams, checks every offered scope against the original
kernel points, preserves input immutability and withholds support when one member
has no valid intervals. `TestHegelSavedComparisonStateSwarm` continues to cover
publication and context recovery.

`model/window_discovery.qnt` and its adapter validate observed source-free discovery
and explicit selection, followed by two new captures and source-free frozen
reopening. `TestQuintWindowDiscoveryLive` consumes the journey ledger via
`GOO_WINDOW_DISCOVERY_LEDGER` and rejects six mutations.

```sh
GOO_WINDOW_DISCOVERY_BOMBADIL=1 bash scripts/run_journeys.sh journeys/window-discovery.spec.js
cd verification
go test -run 'TestHegelWindowDiscoverySupport|TestHegelSavedComparisonStateSwarm' -v .
```

The Bombadil actor explores compare/discover/select/clear without source capture and checks that each supplied preview has observed coverage and two UTC bounds. Journey 55 checks exact nanoseconds in timestamp tooltips and unchanged read counts during selection/identity inspection. `TestHegelNativePresentationProperties` additionally varies supported-window rational values and verifies unavailable coverage never presents an observed value.
Its invariants require the original incomplete decision to remain withheld and
the capture control to remain disabled until both scopes are selected.

## Reusable comparison questions

`TestHegelReusableQuestionRevisions` checks exact nanosecond scope and evidence
retention across immutable revisions for 100 requested cases. Existing saved
comparison state/swarm tests continue to cover revision and receipt recovery.
`model/reusable_questions.qnt` models source-free staging, failed publication,
save/reopen/fresh preview and explicit fixed capture/fresh execution. The live
checker consumes `GOO_REUSABLE_QUESTIONS_LEDGER` and rejects six mutations.

```sh
GOO_REUSABLE_QUESTIONS_BOMBADIL=1 bash scripts/run_journeys.sh journeys/reusable-questions.spec.js
cd verification
go test -run 'TestHegelReusableQuestionRevisions|TestHegelSavedComparisonStateSwarm' -v .
```

The Bombadil actor stages baseline questions and reverts unsaved drafts; it never
executes telemetry reads or publishes revisions. It checks the card bound and
that every added question has exactly one linked evidence entry.

## Fresh follow-up comparisons

`TestHegelFreshScopeContract` invokes the browser's pure scope projection from Go
for 100 requested generated nanosecond scopes, then validates the result with the
Go typed-step contract. It checks exact duration, unchanged definition and input
immutability. Existing revision/state/swarm and observed-support properties remain
applicable. `model/fresh_comparison.qnt` replays preview/selection, one capture,
source-free retry, save and reopening. `TestQuintFreshComparisonLive` consumes
`GOO_FRESH_COMPARISON_LEDGER` with six rejecting mutations.

```sh
GOO_FRESH_COMPARISON_BOMBADIL=1 bash scripts/run_journeys.sh journeys/fresh-comparison.spec.js
cd verification
go test -run 'TestHegelFreshScopeContract|TestHegelSavedComparisonStateSwarm' -v .
```

The Bombadil actor previews, selects compatible prior evidence and closes the
preview; it does not capture. Invariants require explicit prior selection and no
implicitly retained fresh evidence.

Captured breakdowns: `TestHegelBreakdownPartitions` checks partition accounting,
order independence and immutable missing/empty identities. Live journey 58 writes
`GOO_BREAKDOWN_LEDGER` for `TestQuintBreakdownLive`, replaying source-read boundaries
and rejecting six corrupted observations. Bombadil spec `comparison-breakdown.ts`
checks frozen group rows, focused question links and receipt disclosure actions.

Service dashboards: `TestHegelDashboardPlanning` checks pure deterministic planning,
capability gating, scope/selector preservation and input detachment. Journey 59
writes `GOO_DASHBOARD_LEDGER` for `TestQuintServiceDashboardLive`, using observed
query contracts, relationship identities and read-intent boundaries with eight
rejecting mutations. `service-dashboard.ts` explores list/distributed switching, service loading,
widget question inspection and native disclosures with scope, no invented-edge,
no fabricated failed-widget totals and containment invariants. Existing service
browser journeys retain stale-scope cancellation and log/metric-only coverage.

Namespace identity: `TestHegelNamespacePredicateIsolation` checks the logical
resource predicate against missing/empty/literal selectors with parameterized
SQL. Journey 60 writes `GOO_NAMESPACE_LEDGER` for `TestQuintNamespaceLive`: reported
cross-namespace edges, staged questions and actual declared-binding results are
replayed with four rejecting mutations. Optional `GOO_NAMESPACE_BOMBADIL=1` uses
`service-namespace.ts` to explore transitions and check namespace-preserving
record/native questions. Root tests reject foreign-namespace native/operation rows.

Declared services: `TestHegelDeclaredCatalogIsolation` generates counts and OTel
namespace presence/value cases while checking independent declaration order,
unchanged evidence and retained multiple bindings. Journey 61 writes
`GOO_DECLARED_LEDGER` for `TestQuintDeclaredServicesLive`, replaying actual absence,
fixed-question exploration and empty capture with six rejecting mutations,
including a changed namespace in the stored question.
`declared-services.ts` explores declaration disclosures and catalog/service
transitions while checking no invented telemetry, graph edges or observed widgets.

Reported edges: `TestHegelReportedEdgePlanning` generates parameterized service
identities and missing/empty/literal namespaces, checking ownership SQL and detached
question custody. Journey 62 writes `GOO_EDGE_LEDGER` for
`TestQuintReportedEdgeLive`: actual duplicate/ambiguous/out-of-window parent data,
full totals beyond the record page, namespace-scoped ownership, narrowed errors
and stored investigation selectors are replayed with six rejecting mutations.
`GOO_EDGE_BOMBADIL=1` explores the staged edge, reruns and error filters while
checking exact parent/child namespace preservation and page containment. The
journey separately checks a 390-pixel mobile viewport.
Comparison actors additionally check bounded visual bar geometry; journeys 35,
stored evidence, native windows and breakdowns exercise the common-scale visuals.

Display components: journey 63 is a standalone conformance fixture with no app
runtime or API reads. It checks server attributes, property assignment before
custom-element definition, detached/reactive updates, invalid JSON, exact large
values, zero/absence, keyboard disclosure and mobile geometry. Application
journeys 35/45/52/54/58/59/62 retain their observed Quint traces and rejecting
mutations. `service-dashboard.ts` now checks rendered quantile values/positions
against the supplied summary and explores native widget/latency disclosures.
These passive-display checks do not establish streaming delivery, gap recovery or
scroll-follow. The separate tail journey and rolling record comparison below
cover their own application adapters. Native live measure comparisons remain planned.

Live baseline comparison: `go test -run TestHegelRecordComparisonWindowCompatibility`
generates equal-duration shifted windows and incompatible environment cases.
Journey 69 writes an actual OTel-backed ledger; set `GOO_LIVE_COMPARISON_LEDGER`
and run `go test -run TestQuintLiveComparisonLedger` to replay it with six
rejecting controls. Run the actual preview/selection/start/freeze/link actor with:

```sh
GOO_LIVE_COMPARISON_BOMBADIL=1 bash scripts/run_journeys.sh journeys/live-comparison.spec.js
```

Live span summaries extend the same observed state model: journey71 records
count, latency, recorded status, shared domains and source basis. Set
`GOO_LIVE_SPAN_MEASURES_LEDGER` and run `go test -run TestQuintLiveSpanMeasuresLedger`
to replay with ten rejecting mutations. `TestHegelLiveSpanMeasurePopulationAndReversal`
generates populations larger than the inspection bank, preserves Unknown status,
and checks immutability and reversal of descriptive changes. The source Go test
proves the three measures share one aggregate statement and survive a source-free
freeze. Run the actor with `GOO_LIVE_COMPARISON_BOMBADIL=1` and journey71.

Journey 72 writes `artifacts/live-counter/<run>/ledger.json`. Set
`GOO_LIVE_COUNTER_LEDGER` and run `TestQuintLiveCounterLedger` for observed replay
and seven rejecting mutations. `TestHegelCounterWindowRateAndCoverageState`
generates exact widths, increments and boundary crossings. Run the native UI actor:

```sh
GOO_LIVE_COUNTER_BOMBADIL=1 bash scripts/run_journeys.sh journeys/live-counter.spec.js
```

`verification/bombadil/live-counter.ts` adds rational common-axis geometry and
exact-window ordering to the live preview/start/freeze/link state invariants.

Journey73 writes `artifacts/exact-stream/<run>/ledger.json`. Set
`GOO_EXACT_STREAM_LEDGER` and run `TestQuintExactStreamLedger` to validate the
observed inventory/focus/run/save/live/freeze/clear projection and nine rejecting
mutations using `model/exact_stream.qnt`. `TestHegelExactStreamFocusClearState`
generates 100 twelve-action focus/clear sequences over 2–8 independent streams,
checking immutable inventory and refusal of off-stream or extra-empty dimensions.
Run the UI actor with `GOO_EXACT_STREAM_BOMBADIL=1` and journey73.

Journey74 writes `artifacts/native-navigation/<run>/ledger.json`. Set
`GOO_NATIVE_NAVIGATION_LEDGER` and run `TestQuintNativeNavigationLedger` for the
observed eight-phase navigation/focus projection and nine rejecting mutations.
The adapter compares actual DOM membership, open state, question, basis and read
count to retained evidence. `model/native_navigation.qnt` is deliberately a UI
custody projection, not a replacement metric evaluator. Run the actor with
`GOO_NATIVE_NAVIGATION_BOMBADIL=1` and journey74. Frontend generated sequences
check local paging/search immutability; existing Hegel exact-stream state tests
continue to cover the underlying Go semantic contract.

Journey75 writes `artifacts/service-native/<run>/ledger.json`. Set
`GOO_SERVICE_NATIVE_LEDGER` and run `TestQuintServiceNativeLedger` to replay its
actual automatic/value/browse/preview/evaluate/capture/reopen/gauge projection,
including nine rejecting mutations. It verifies latest-value versus window state,
namespace scope, no-read browsing and immutable exact-stream capture custody.
`model/service_native.qnt` describes UI/evidence coherence, not a new metric
kernel. Existing Hegel dashboard-planning properties cover unchanged scope/order
semantics. Run the native actor with `GOO_SERVICE_NATIVE_BOMBADIL=1`.

Native service selection: `TestHegelDashboardSelectionSequences` generates 100
twelve-step selection sequences across reordered inventories, explicit empty
choices and over-budget attempts, checking scope, determinism and detached
metadata. `TestQuintNativeSelectionLedger` consumes journey76's observed real
ledger (`GOO_NATIVE_SELECTION_LEDGER`) and replays defaults/edit/apply/capture/
reopen/clear/restore/supersede against `model/native_selection.{qnt,yaml}`. Nine
negative controls corrupt scope, membership, edit read counts, exact values,
selected/captured definitions, immutable receipt, clear and superseded output.
The companion Bombadil actor requires discovery/open/draft/apply/clear actions.

Native timelines: `TestQuintNativeTimelineLedger` consumes journey77's actual OTLP
gauge/counter/histogram observations (`GOO_NATIVE_TIMELINE_LEDGER`). Replay phases
cover typed visual inputs, local read-free inspection and ordinary capture/reopen.
Nine controls corrupt signed/unknown values, interval rates/states, uncovered time,
histogram P95 bounds, read counts, captured unit and immutable receipt identity.
Existing counter/histogram/measurement Hegel state/swarm properties complement
exact visual-geometry unit tests. Journey78 checks passive server/SPA lifecycle
and controlled keyboard selection independently of source semantics.

Native histogram heatmap display checks reuse the real retained-evidence paths in
journeys 77 and 54. Their existing observed Quint ledgers continue to check exact
stream identity, unknown/zero handling, compatible-window semantics and source-read
boundaries; the display adapter itself does not introduce a new evaluator or
custody transition. Journey 77 additionally runs `goo.timelineHeatmap` in its
saved-capture Bombadil actor, switching layouts and selecting zero/unknown cells.
Pure grid/adapter cases live in `tests/bucket-heatmap.test.js`; journeys 79/80 cover
SSR, detached/pre-definition properties, controlled selection, invalid data and
mobile layout. See [native heatmap contract](../docs/NATIVE_HEATMAPS.md).

## Explicit native histogram time buckets

`TestHegelHistogramTimeAlignedPopulation` and `TestHegelHistogramTimeStateSwarm` use an independent whole-export oracle, including local gaps, repairs, zeros, layout/epoch diagnostics and crossing widths. `TestQuintHistogramTimeLive` consumes `GOO_HISTOGRAM_TIME_LEDGER` from journey81 and rejects nine corruptions spanning derived counts, unavailable values, width, display values, read counts and capture/reopen identity. Model: `model/histogram_time.qnt/.yaml`; optional browser actor: `verification/bombadil/histogram-time.ts`.

## Evidence-summary observed trace

`TestQuintEvidenceSummaryLive` consumes `GOO_EVIDENCE_SUMMARY_LEDGER` from journey82, validating capture state/counts, separately labelled source/storage clocks, local read counts, linked metadata and immutable reopening. Eight corruptions must fail. Model: `model/evidence_summary.qnt/.yaml`; browser actor: `verification/bombadil/evidence-summary.ts`. No new measurement evaluator or semantic property was introduced by this display extraction.

Service-summary adoption extends journey59’s observed ledger with per-widget display snapshots and source result metadata. `TestQuintServiceDashboardLive` checks fixed mode, result state, source-read/basis/count correspondence and absence of invented custody; eleven rejecting mutations include frozen-mode, read-clock and custody corruption. Journeys59/75 Bombadil actors exercise summary disclosures and assert fixed mode/read-clock contracts. Pure display tests cover exact UTC formatting, negative/zero epochs and invalid bounds; the standalone browser journey checks keyboard focus and exact tooltips.

Comparison presentation checks now assert horizontal track alignment/equal widths
and separately labelled frozen-side source/storage clocks in journey52. The
existing stored, fresh, saved and complete-native-window observed Quint ledgers
remain authoritative for compatibility, immutable receipts and read budgets.
The stored-comparison Bombadil actor opens both scope summaries and checks frozen
mode, clock labels and identical bar domains. No evaluator/model transition was
added for this passive presentation change.

The selected-item shell uses application-owned keys and DOM content. Journey84
checks retained nodes, disclosure/body scroll, no autofocus, close-to-opener and
clear/mobile behavior in a synthetic standalone fixture. Journey35 checks real
record/trace inspection and distinguishes source-free record inspection/close
from the trace adapter's existing linked-log read on selection. Journeys77/29
exercise the native and typed-inspection Bombadil actors, now checking close/
reopen focus and retained selection. Their existing Go observed Quint ledgers and
rejecting controls remain the semantic oracle; no new metric evaluator or Go
planner state was introduced.

## Core experience refinements

See [the implemented workflow](../docs/CORE_EXPERIENCE_REFINEMENTS.md) for retained
application visits, typed population selection, compact diagnosis, trace
breakdowns and independently loaded context. These compose passive display
elements; application adapters own navigation, read lifecycle and scope. Journey
85 exercises real OTLP data and refreshed screenshots; the core-refinements
Bombadil actor covers selection and returning to retained evidence. Hegel
selection properties and the question-session state swarm complement observed
quint-go validation against the existing question-links model.

Trace findings reuse `model/linked_evidence.qnt` rather than introducing a second
custody state machine. `TestHegelTracePageExamples` checks exact page membership,
permutation invariance, deduplication and incoherent-read withholding over 100
cases. `TestHegelLinkedEvidenceStateSwarm` exercises immutable revision history.
Run the live workflow and composer actor with
`GOO_TRACE_FINDING_BOMBADIL=1 bash scripts/run_journeys.sh journeys/trace-finding.spec.js`.
Its ledger drives `TestQuintTraceFindingLedger`; five rejecting controls alter
scope, trace identity, linked evidence and reads during stored reopening.

`TestHegelLinkedTimelineScope` generates 100 bounded service-window transforms
against the actual JavaScript adapter, preserving namespace and native identity.
`GOO_LINKED_TIMELINE_BOMBADIL=1 bash scripts/run_journeys.sh journeys/linked-timeline.spec.js`
emits real OTLP spans, logs and metrics, verifies preview/Apply/reset and partial
log failure, and replays the observed ledger through `question_links.qnt` with
quint-go. Rejecting controls cover foreign environment, altered bounds, preview
reads, reset-read drift and lost predicates. The passive component conformance
journey needs no source and verifies keyboard and detached-property behavior.

Population workspace checks: `TestHegelPopulationPortableSelectors` generates
100 missing/empty portable-selector plans; `TestHegelPopulationViewStateSwarm`
checks 60 × 15 immutable view edit/save sequences. Journey 90 emits real OTel
spans/logs and saves only configuration. Its `TestQuintPopulationWorkspaceLedger`
replays source reads versus source-free preview/save/reopen with quint-go and
rejects scope, selector, presentation-validation and hidden-read mutations. Run
`GOO_POPULATION_BOMBADIL=1 bash scripts/run_journeys.sh journeys/population-workspace.spec.js`
for the saved-view run/layout actor as well as partial-failure/cancellation checks.

Population journey 91 emits `GOO_BREAKDOWN_LEDGER` for
`TestQuintPopulationBreakdownLedger`: observed reads versus source-free save/open
transitions are checked through quint-go/question_links. Five controls reject
hidden save/open reads, a foreign baseline, a missing baseline replay read and an
invalid ranking. The population Hegel state/swarm rules now include breakdown and
baseline edits, with immutable published histories checked after each step.
`verification/bombadil/population-breakdown.ts` exercises explicit Run, local
ranking and previous-window comparisons, retaining overflow and runtime-error
invariants.

Population live journey 92 emits `GOO_POPULATION_LIVE_LEDGER` for
`TestQuintPopulationLiveLedger`. It observes explicit read/subscription initiations
and source-free saved-view reopening, then checks tail reference identity,
100-row retention and visible reconnect gaps. Five negative controls reject hidden
opening reads, unsupported signals, unbounded retention, erased gaps and changed
baseline references. The existing tail model and generated properties remain
shared with the standalone log tail. Hegel saved-view state/swarm rules now toggle
live settings too. `bombadil/population-live.ts` starts/pauses the selected tail
with bounded-row, overflow and runtime-error invariants.

Recent-entry journey 93 records `GOO_RECENT_LEDGER` for
`TestQuintRecentEntryLedger`, replaying the existing question-links model through
quint-go. Five mutations reject hidden preview/reopen reads, a foreign companion
environment, erased selection filters and an implicit tail. Run with
`GOO_RECENT_BOMBADIL=1` to execute `bombadil/recent-entry.ts`: explicit recent run
and local log-page switching, with containment/runtime/no-tail invariants.
Existing Hegel population-selector and immutable saved-view state/swarm checks
exercise the unchanged Go planner/storage used by this composition.

Range-drilldown journey 94 writes `GOO_RANGE_LEDGER` for
`TestQuintRangeDrilldownLedger`, using `model/population_drilldown.{qnt,yaml}` through
quint-go. It records bounded child depth and source-read initiations; seven
mutations reject hidden reads, widened bounds, altered baselines, lost retained
rows, extra subscriptions and an invalid return depth. `TestHegelBrushPopulationScope`
generates 80 real JavaScript brush-to-query projections and checks the resulting
queries through Go compilation, including missing/empty predicates and parent
nonmutation. The existing 60 × 15 saved-view state/swarm campaign checks reused
immutable configuration behavior. `GOO_RANGE_BOMBADIL=1` executes explicit
recent-run, stage and return actions with depth/containment/no-live invariants.

Categorical population intent is checked by `TestHegelFacetSelection` (60 cases
against Go compilation/reference matching). `TestQuintFacetLedger` consumes
`GOO_FACET_LEDGER` from journey 96 and reuses `population_drilldown.yaml`, rejecting
hidden preview/return reads, changed companion environment, lost predicate and
incorrect return depth. Optional `GOO_FACET_BOMBADIL=1` runs
`verification/bombadil/facet-selection.ts` over real ingested telemetry.

Record-to-population verification: `TestHegelSharedRecordFields` checks 60
generated shared/mismatched/missing/non-string cases against Go query compilation
and reference matching. `TestQuintRecordPopulationLedger` consumes
`GOO_RECORD_LEDGER` from journey 97, reusing the retained-population model and
rejecting eight controls involving hidden reads, source/predicate/depth changes,
provenance source changes, duplicate observations and out-of-window event time.
Optional `GOO_RECORD_BOMBADIL=1` checks the per-page selection bound, viewport,
no-live-tail and completion/exception properties.

### Cross-product annotations and optional XTDB retention

`TestHegelMeaningStateSwarm` interleaves roots, corrections of old/new revisions
and withdrawals against an independent parent-edge/head oracle. Root Go tests
also exercise actual concurrent file publication. `TestHegelRetainedSelectionIdentity`
generates equal payload occurrences, selection permutations, large numeric/time
tokens and integrity failures without collapsing occurrence identity.

`model/annotations.qnt` and the quint-go `TestQuintAnnotationLedger` replay observed
metadata-only browser actions from journeys 98–99. Negative controls inject a
source read, an implicit publication and incoherent provenance and must fail.
`verification/bombadil/annotations.ts` explores draft/cancel/history on both exact
file annotations and native retained-evidence pages. Set `GOO_ANNOTATION_BOMBADIL=1`
for the corresponding Playwright journeys.

Real native tests are opt-in, separate from the pure default Go suite:

```sh
GOO_XTDB_TEST_URL='postgres://xtdb@127.0.0.1:15432/xtdb?sslmode=disable' \
  go test ./retention -count=1 -v # from repository root, not verification/
```

They cover native system-time cutoff queries, exact record payloads, independent
review branches, a staged transaction interrupted before commit, idempotent retry
and concurrent request recovery. The optional Compose overlay and prototype limits
are in [the annotation contract](../docs/WORKBENCH_ANNOTATIONS.md).

## Exact live-page retention

`TestHegelResultSnapshotStateSwarm` generates read/select-old/reject-foreign
sequences and checks immutable page bytes, exact numeric tokens, original offsets
and equal-payload occurrences. Root Go tests use a controlled clock for TTL,
capacity and byte bounds, plus concurrent cache readers. Native opt-in tests cover
correction rollback, concurrent identical retries, changed-intent rejection,
expired-page committed-receipt recovery and await-token reads on new connections.
Journey 100 records the actual original result and canonical retained manifest;
`TestQuintAnnotationLedger` validates token/question/basis/member continuity and
retry transitions, with nine rejecting controls, including a duplicate publication on retry. This small model does not prove
multi-node replica behavior or production isolation. The live-retention Bombadil
campaign observes native POST count while selecting, drafting and clearing.

## Retained evidence catalog, citations and pending recovery

`TestHegelPendingSaveStateSwarm` executes the real JavaScript journal in a persistent
Node worker, generating stage/reload/retry/ack/changed-intent sequences and checking
immutable request bodies and unrelated pending entries. Root tests cover catalog
branch/withdrawal tags, exact service/environment filters, half-open capture time,
cursor invalidation and native pinned-review resolution. Journey 101 writes a real
browser ledger after successful responses are lost and recovered across reloads.
`TestQuintEvidenceLibraryLedger` checks canonical manifest/review/document hashes,
pinned old review versus later correction, current catalog tags, pending counts
and publication/read transitions. Eight negative controls must fail. Its Bombadil
campaign explores readonly citation/catalog/pending surfaces; it does not claim
production multi-tab synchronization or multi-node replica conformance.

Journey 106 compares real log/span presentation between Live and fixed results,
asserts source-free detail/context expansion and exercises SSR, detached property
updates, reconnect, text safety and mobile display in the standalone reference.
`TestHegelRecordPresentationProperties` generates supplied parent graphs for order/
cross-trace invariance, explicit-edge validity, bounded unique paths, non-mutation
and exact time/individual-duration display. [Contract](../docs/RECORD_PRESENTATION.md).

Journey 46 additionally validates the existing supporting service span page as a
source-free local inspection surface: shared table cells/detail/UTC/context, exact
question-link staging, retained selection on return, keyboard close focus and
readable mobile row/time geometry. Its Bombadil actor inspects that page before
following a convention suggestion and checks the shared inspector body. Dashboard
planning and entry/filter/parent properties retain their existing Hegel campaigns;
service/dashboard/entry ledgers retain their existing Quint rejection controls.

Saved record receipt presentation is shared between capture pages and document
references. Journey 32 checks exact count/source/custody facts, page offset, local
disclosure and fixed-question staging without source reads; Run explicitly rereads.
Its Bombadil actor opens scope and checks summary identity/count/custody/page
against the immutable receipt while traversing saved pages. Journeys 41/45/50
cover document and fixed-draft compatibility; existing capture Hegel state/swarm
and Quint capture/investigation protocols remain the validation basis.

Journey 107 exercises the extracted saved owner with real generic OTel records:
no query builder/control nodes, local inspection, explicit all-service trace/log
reads, keyboard close return, surrounding logs, capture switching and rejection of
a held real context completion. `TestQuintSavedOwnerLedger` replays every observed
source read/local transition through the existing read/history model and requires
four counter/read/coherence mutations to fail. It does not model trace completeness.
The capture Bombadil invariant now requires absent editor nodes, rather than hidden
controls. Captured paging/retention/package and numeric/grouped compatibility keep
their existing Hegel/Quint campaigns.

`TestHegelNativePresentationProperties` runs 200 generated supplied-series cases
against the pure native presenter: exact nanosecond latest selection, permutation
invariance for distinct timestamps, no fallback to an older valid interval, zero
versus unavailable, coverage counts and non-mutation. Native comparison properties
and counter/histogram state campaigns protect evaluation separately. Existing browser
Quint ledgers retain their observed protocol limits; no exhaustive native UI model
is implied. See [presentation contract](../docs/NATIVE_PRESENTATION.md).

## Lazy fixed-authoring boundary

Journey 109 checks absent editor DOM on fresh Activity, source-free explicit mounting,
same draft/DOM identity after paused return and inert deep-link staging. Journeys
102/105 assert the lazy mount boundary during real tail/fixed-read transitions and
reuse the existing observed Quint ledger with rejecting controls. The entry Bombadil
campaign now asserts zero eager fixed editors during its pause-only exploration;
the live-filter campaign checks zero before/after fixed authoring and exactly one
while its fixed child is open.
Existing entry-intent and live-filter Hegel state/swarm campaigns protect the
unchanged selector/source protocol; they do not model every DOM lifecycle detail.

## Compact definition libraries

`TestHegelDefinitionLibraryProperties` generates 200 supplied catalogs and page
configurations, checking typed exact identities, no title-based collapse, complete
filtered paging, missing matches and non-mutation. Journey 110 checks selected
editor/annotation drafts, exact revision actions, delayed real list response
rejection and failed-refresh retention; existing annotation journey 98 replays
its real Quint ledger and rejecting controls. The definition-library Bombadil
actor inspects, filters and pages without invoking source or publication actions.

Journey 111 holds real reusable-plan responses across selection/close/workspace and
fixed suspension into Activity, then proves that only the subsequent explicit Run
queries a source. The existing core workflow actor now selects the shared revision
row before Run and checks bounded rows/exact selected keys. Journey 33 retains its
real full-population reuse Quint ledger and rejecting controls; these do not claim
an exhaustive model of every inspector state.

Journey 112 exercises real document roots/branches through server cursor pages,
metadata inspection with a pending note, guarded explicit Open, page-scoped search,
failed catalog refresh retention and mobile layout without telemetry reads. The
Hegel catalog generator now includes document as well as record/measurement typed
identities. The context-notes Bombadil actor includes browse/inspect/close actions,
checks at most 25 local rows and exact typed document selection, while retaining its
immutable base/reference/draft invariants. Journey 36 still validates real observed
app/evidence/narrative transitions with Quint/quint-go and rejecting controls; the
catalog DOM is not claimed as a new exhaustive formal model.


## Retained catalog owner consolidation

Journey 101 also checks metadata-only compact row inspection, a real catalog reply
held across a filter change, failed-refresh preservation and exact old review
citations after correction/reload. Its actor deterministically browses, selects and
closes a catalog snapshot before inspecting recovery; invariants bound server-page
rows to 20 and snapshot keys to a load generation plus exact manifest ID. It retains
zero publication, unchanged document revision and exact citation invariants.
`TestQuintEvidenceLibraryLedger` checks the actual observed recovery/citation ledger
and eight rejecting controls; it does not model the full catalog DOM. Existing
Hegel pending-save state/swarm, retained selection identity and library properties
continue to cover unchanged protocols. Direct retention-client tests additionally
check exact body/key replay after lost acknowledgments, optional-store failures and
citation read-bound precedence across the extracted transport boundary.


## Record field presentation — first B2 slice

`testdata/protocol/record-fields.json` is consumed by root Go query/matcher/canonical
wire tests and JS display/identity tests. Ten cases cover missing versus empty,
omitted string defaults, resource/attribute separation, literal sentinel/Unicode
text and exact uint64 bounds. The live-filter Hegel state/swarm campaign now invokes
both display paths while asserting unchanged draft/applied intent and equivalent
empty-default identities. Journey 113 checks source-free fixed/package authoring
and mobile chips. Journey 104 retains its real OTel source, paused return and
observed Quint trace with rejecting controls; its actor checks the qualified live
selector text across staging and return. No request-owner protocol changed.


The B2 namespace continuation adds `service-namespaces.json` Go/JS fixtures for
eight selector representations and six observed resource maps. Go membership and
record predicates agree; JS selection keys/canonical aliases remain stable and
shared labels distinguish literal sentinel names from missing/empty modes.
Journey 60 adds ordinary OTel span/gauge populations for literal `missing` and
`present empty`, retaining the real Quint namespace trace with four rejecting
controls; its actor checks distinct labels when the service-list table is present.
Existing Hegel namespace isolation and entry/live-filter state/swarm campaigns
protect unchanged logical selector and ownership semantics.


## Native/shared-question wire fixtures — B2 continuation

`question-steps.json` freezes 16 accepted/refused wire cases. Root Go checks typed
validation/canonical output, invokes actual JS link round trips and pins native
measurement digests. JS checks comparison equivalence against Go canonical forms,
changed selectors, family separation and exact bounds. The expanded investigation
Hegel property adds exact native strings above 2^53 and default-alias checks.
Journey 114 uses real OTel gauge data and Go-canonical capture metadata; its actor
checks source-free preview/close and permits no POSTs. Existing mixed-step and
fresh/linked journeys validate actual observed ledgers with rejecting controls;
no universal browser validator or complete UI state model is claimed.

## Immutable publication mechanics (C1 first adoption)

`TestHegelImmutablePublicationSequence` generates 100 first-winner/duplicate-write
sequences on real temporary files, including exclusive collision refusal, both
initial sync policies and file-only duplicates. Run with `go test -run
'^TestHegelImmutablePublicationSequence$' -count=1` in this module. Root race tests
and store golden fixtures accompany it; see the [publication contract and remaining
store inventory](../docs/IMMUTABLE_PUBLICATION.md). No browser/Quint transition
protocol changed in this filesystem extraction.

## Bounded planning JSON (C2)

`TestHegelPlanningJSONBoundaries` generates 100 Unicode/escaping, exact typed integer,
whitespace and byte-budget cases against the shared decoder/writer. Run
`go test -run '^TestHegelPlanningJSONBoundaries$' -count=1` in this module. Root HTTP
tests also run 32 before/after wire fixtures from `testdata/http/planning.json`;
see [route policy and adoption boundaries](../docs/HTTP_BOUNDARIES.md#pure-planning-json-adoption).
No new browser execution-state or Quint protocol is introduced by this extraction.

## Bounded source HTTP (C2 native and record adoption)

`TestHegelSourceHTTPByteBounds` generates 100 binary payload/byte-budget/partial-read
failure cases against the bounded-body primitive. Run
`go test -run '^TestHegelSourceHTTPByteBounds$' -count=1` here. Native request/error/
row/scanner contracts and the gated readonly real ClickHouse test live in the root
measurements package; see [ownership and live-test variables](../docs/HTTP_BOUNDARIES.md#native-source-http-mechanics--first-transport-adoption).
No browser execution-state or Quint protocol changed in this transport extraction.

Record transport contracts in `exploration/source_transport_contract_test.go` also
pass before/after shared-mechanics adoption. They preserve record-specific
status-before-read, object validation and 1,001-row behavior. The readonly gated
record integration test roundtrips every ASCII control plus DEL against ClickHouse;
see [record transport ownership](../docs/HTTP_BOUNDARIES.md#record-source-transport-adoption).

Prebuilt transport now also adopts the bounded-read helper behind pre-extraction
contracts in `prebuilt/source_transport_contract_test.go`, preserving raw parameter
values, status-before-body and family evaluation. Its gated readonly ClickHouse
check exercises a deliberately empty real-table scope, not positive live data.
See [prebuilt transport adoption](../docs/HTTP_BOUNDARIES.md#prebuilt-http-transport-adoption).

Operation spans also use the bounded-read primitive behind before/after contracts
in `annotations/source_transport_contract_test.go`. Raw parameters, typed rows,
status-before-body, exact duration strings and conformance stay adapter-owned.
The gated readonly real-table check uses an absent service and fixed window;
see [operation-span adoption](../docs/HTTP_BOUNDARIES.md#operation-span-transport-adoption).

Counter transport adopts the same primitive behind independent before/after tests
in `annotations/counter_transport_contract_test.go`: body reads and immediate close
precede status, and later-contract failures return no partial rates. Existing
counter/fleet semantic tests remain separate. The gated readonly sum-table test
uses an absent service; see [counter adoption](../docs/HTTP_BOUNDARIES.md#counter-transport-adoption).

Histogram transport completes the audited ClickHouse helper adoption behind
`annotations/histogram_transport_contract_test.go`. Independent contracts preserve
read/status/overflow precedence, immediate closure, exact bucket counts above 2^53
and no partial later-contract success. The gated readonly histogram-table test
uses an absent service; see [histogram adoption](../docs/HTTP_BOUNDARIES.md#histogram-transport-adoption).

Telemetry package JSON uses the shared decoder/responder behind 68 exact before/
after wire cases in `testdata/http/telemetry.json`. Hegel planning-JSON properties
apply unchanged; route tests separately prove no files from planning/rejection
and preserve explicit publication. See [telemetry JSON adoption](../docs/HTTP_BOUNDARIES.md#telemetry-package-json-adoption).

Native measurement/registry JSON adopts the same helpers behind 68 frozen cases
in `testdata/http/native-json.json`, retaining its distinct trailing-input message.
Tests count source reads and file effects; existing positive execution/custody and
publication fixtures remain separate. See [native JSON adoption](../docs/HTTP_BOUNDARIES.md#native-measurement-and-registry-json-adoption).

Fixed exploration JSON uses shared mechanics behind 68 frozen cases in
`testdata/http/exploration-json.json`. Tests retain comparison's 1 MiB budget,
source routes' 16 KiB budgets, exact large counts, source-free rejection/comparison
and 15/30/55-second source deadlines. Positive source/snapshot behavior stays in
existing tests; see [fixed exploration adoption](../docs/HTTP_BOUNDARIES.md#fixed-exploration-json-adoption).

## OpenAPI HTTP contract

[API.md](../docs/API.md) documents generation and checks for OpenAPI 3.1, all Go
routes and Python-only API operations. CI validates the 236 frozen HTTP cases,
56 admitted requests and rejecting unknown-field/error/SSE controls; it executes
actual Go wire fixtures and the reset/gap SSE fixture. Go remains authoritative
for semantic validity, source/custody effects and capability lifetimes. The
standalone API docs journey checks the real Python handler without lab traffic.
Existing Hegel/Quint/Bombadil workbench models are unchanged by this docs surface.

Observed API continuation: `TestAPISavedEvidenceObservedContracts` exports 12 actual
base responses or 19 with a real XTDB URL, while refusing source reads after the
live draft is held. Proxy loopback tests export 20 responses and check idle SSE
abort cleanup. `scripts/check_openapi.py --observations ... --proxy-observations ...`
validates both. CI runs base observations; local native-store/deployed coverage is
recorded separately in [API acceptance](../docs/API_ACCEPTANCE.md). Existing deployed
core/capture/retention journeys retain their Quint ledger checks and rejecting
controls. No new workbench protocol/model transition was introduced.

`TestQuintComparisonInspectionLedger` replays journey 127 via
`GOO_COMPARISON_INSPECTION_LEDGER`. The existing drilldown model checks source-free
staging/return and exact read counts; coherence additionally pins each selected
side’s complete question, original UTC window, parent predicate and qualified
missing/empty group. Six rejecting controls cover hidden reads and changed scope.


Retained comparison series: `TestHegelComparisonSeriesGeometry` checks the actual JS BigInt domain and bounded brush properties. Journey 128 supplies `GOO_COMPARISON_SERIES_LEDGER` to `TestQuintComparisonSeriesLedger`, replaying `population_drilldown.qnt` with five rejecting controls. `GOO_COMPARISON_SERIES_BOMBADIL=1` enables the 25-second alignment/selection/stage/Back actor.

Rolling record series extend `TestQuintLiveComparisonLedger` to twelve rejecting controls, checking exact baseline/frozen arrays, pinned selection, source-free staging/return and fixed interval domain. Journey 69 and the existing live Bombadil actor execute the refresh/select/stage/Back/Freeze path; Hegel geometry covers supplied fixed domains and overflow.

`TestHegelInstrumentCapabilityHints` exercises the real Go capability planner
across native kinds, units and exact-stream permutations, requiring immutable
metadata, honest presence totals and no verified-state invention. Journey 130 reuses `TestQuintMetricDiscoveryLedger` with
actual Go discovery/result bindings and three rejecting mutations. Its configured
Bombadil campaign retains scope in `campaign.ts` beside the compact ledger.

Instrument capability Hegel checks now exercise the actual Go planner, not a
parallel JavaScript classifier. `TestQuintInstrumentPresenceLedger` replays real
discovery/disclosure effects against independent identity rows and rejects seven
forgeries, including extra source reads and false key/instance coverage.


E1 acceptance: `TestHegelInstrumentCandidateDoesNotPromoteEvidence` varies actual
histogram observations under the same metadata candidate; missing time/values
stay unknown and invalid identities/counts are refused. Existing counter/histogram
state/swarm and observed Quint checks remain the kernel authorities. Journey 133
reuses `TestQuintMetricDiscoveryLedger` separately for observed and unknown real
results (three rejecting controls each) and configures the existing Bombadil
inspection actor for a consumer with missing instance identity. No new model or
browser-side convention classifier is introduced. See [the audit](../docs/E1_ACCEPTANCE.md).

Time/duration partitions: `TestHegelTimeDurationPartition` executes the actual JS
transform, compiles both sides with Go and checks disjointness/coverage using Go's
reference interpreter at exact timestamp/duration edges and UInt64 extremes.
`TestQuintRegionPartitionLedger` replays journey 134 through the existing
population-drilldown model and rejects changed read counts, bounds, scope and
non-disjoint rest predicates. `verification/bombadil/region-partition.ts` explicitly
loads the parent, then requires source-free staging and return. See
[the contract](../docs/REGION_PARTITIONS.md).


The [bounded D2 audit](../docs/D2_ACCEPTANCE.md) reuses the population properties,
immutable view state/swarm and observed drilldown traces for columns, expansion,
broadening and partition operations. Journey 134 now additionally checks exact UTC
selector display and question-trail opener focus. Its Bombadil actor requires focus
return after source-free region staging; no new execution model is introduced.


Tail membership prerequisite: `TestHegelTailMembershipStateSwarm` executes the real
unwired Go bank across issuance, time advancement and resolution, with TTL checks
after every action. `TestQuintObservedTailMembership` replays real issue/resolve/
expire/refuse observations through `model/tail_membership.qnt`; four forged traces
must fail. This model does not claim durable publication. Existing XTDB interruption,
concurrent-request and expired fixed-page recovery tests separately establish
reusable retry mechanics. See [the contract/status](../docs/TAIL_SELECTION_CUSTODY.md).

Tail custody follow-up: `TestTailManifestProperties` checks immutable serialization
and rehashed invalid provenance using Hegel. With `GOO_XTDB_TEST_URL`,
`TestQuintObservedTailPublication` replays actual publish/recover/conflict/absent
outcomes against `model/tail_publication.yaml`, including four rejecting controls.
This does not cover the still-unwired SSE, HTTP or shared catalog readers.

`TestQuintObservedTailReviews` uses real optional XTDB reads after publication,
correction, withdrawal and original-request retry. `model/tail_reviews.yaml` checks
head/active counts, current catalog visibility and immutable original manifest/
pinned review, with four rejecting controls. `TestTailManifestProperties` also
checks the typed origin view cannot masquerade as a captured result page.

`TestQuintTailContentLedger` consumes journey 138's real browser ledger through
`GOO_TAIL_CONTENT_LEDGER`. It reuses the annotation lifecycle model with five
rejecting controls for source reads, publication counts, pinned revision, recorded
custody time and exact manifest. `verification/bombadil/tail-evidence.ts` exercises
local provenance/attribute disclosures and search without source reads or writes.
The existing evidence-library actor also exercises the new origin selector.

`TestHegelLatencyHistogramPartitions` checks generated contiguous bucket ranges, including reverse intent, missing/empty parents and exact upper boundaries through the Go compiler/matcher. `TestQuintLatencyHistogramLedger` reads `GOO_LATENCY_HISTOGRAM_LEDGER` from journey 153 and uses the existing drilldown model with five rejecting controls; duration-only scope differs from the earlier time/latency rectangle.

`TestHegelActivityLatencyOwnership` generates 60 ownership sequences of 60 operations and checks immutable query plans through Go. `TestQuintActivityLatencyLedger` reads `GOO_ACTIVITY_LATENCY_LEDGER` from journey 155, checks rolling read/staging scope, and adapts actual fixed selected/rest navigation into the existing drilldown model with five rejecting controls.

`TestHegelActivityBaselineAccounting` generates 40 exact large-count comparisons through Go and the JS result guard, with wrong-basis/incomplete-group controls. `TestQuintActivityBaselineLedger` consumes `GOO_ACTIVITY_BASELINE_LEDGER` from journey 156, checks immutable receipt/full-population counts and replays source-read versus choose/clear actions through `model/activity_baseline.yaml`; five mutations reject hidden reads and baseline drift.

`TestHegelSavedActivityBaselineIdentity` generates 50 pin/replace/clear round trips and checks old identities. `TestQuintSavedActivityBaselineLedger` consumes `GOO_SAVED_ACTIVITY_BASELINE_LEDGER` from 158 and checks configuration identity plus source/receipt/comparison-free reopen and source-free retry; six controls reject reads, reference drift, lost clear and implicit start.

`TestHegelNumericHistogramExactPartition` and
`TestHegelNumericHistogramRangePartition` generate canonical signed/unsigned
values, nonvalid parse states, grouping dimensions and selected/rest ranges.
Independent standard-library parsing and arbitrary-precision boundaries check
coverage, exact bin counts, full partition, immutable scope and safe sentinels.
`TestNumericHistogramDomainEdgesAndRefusal` adds every derived boundary ±1 and
invalid geometry/index controls. Run these in the verification module:

```sh
go test -run 'Test(HegelNumericHistogram|NumericHistogramDomain)' -count=1
```

`TestQuintNumericHistogramLiveLedger` reads an actual journey 174 ledger through
`GOO_NUMERIC_HISTOGRAM_LEDGER`, checks source fixture membership, complete bins,
exact selected/rest and comparison query ranges, capture/YAML reuse, retained
reopen and no-read gestures, then replays observed phases with quint-go. Eighteen
mutations must be rejected. The Bombadil `numeric-histograms.ts` actor explicitly
runs the real fixture once and then explores keyboard bins, exact details,
configuration edits/repair and departure without additional source reads.

`TestHegelNumericComparisonExactRationalsAndCoverage` uses an independent
standard-library canonical integer parser and big.Int/big.Rat summary oracle for
100 generated signed/unsigned cohort comparisons. Deterministic companion tests
cover integer extrema, non-dyadic means/coverage deltas, absent groups, unavailable
and changed-read states, binding mismatches, detachment and legacy count requests.

`TestQuintNumericComparisonLiveLedger` consumes journey 175's actual OTel/source
ledger through `GOO_NUMERIC_COMPARISON_LEDGER`. Its independent oracle checks
record identity, exact totals/groups, rational arithmetic and coverage, previous
windows, selected/rest partitions, logs/uint64, saved/reusable evidence and
source-free staging/reopen. Twenty-two corruption controls must change the input
and be rejected through qobs/Quint replay. The `numeric-comparisons.ts` Bombadil
actor explores supplied ranking and coverage, stages a fixed question, explicitly
reads once, pins numeric evidence and edits/repairs an invalid binding; its terminal
coverage record proves those actions occurred without additional source reads.

`TestHegelDistributionComparisonExactSharesAndSidePlans` and companion distribution tests
use independently parsed integers, derived exact bin bounds and big.Int/Rat
arithmetic to check all-record denominators, zero/unknown distinctions, matched
side scopes, aggregate-only versus categorical modes and legacy hashes.

`TestQuintDistributionComparisonLiveLedger` consumes journey 176 through
`GOO_DISTRIBUTION_COMPARISON_LEDGER`; it independently checks the actual OTel
records, full histograms, exact shares/coverage, union-cropped display, chosen-side
plans/reads and immutable general/v5/v4 receipts. Twenty-five changed corruption
controls must reject. `TestQuintDistributionComparisonLateLedger` reads
`GOO_DISTRIBUTION_COMPARISON_LATE_LEDGER` and replays the actual ownership sequence
through `model/distribution_lifecycle.yaml`; eleven controls reject hidden reads,
scope substitution, stale plans and lost return behavior. Open stages a population
child; its Run performs the source read. The finite Bombadil actor records all ten
phases and a terminal coverage receipt proving two initial side reads, one explicit
child read, one pure planner and a retained second selection.

`TestQuintPopulationExplanationLiveLedger` consumes journey 177's actual ordinary
OTel fixtures through `GOO_POPULATION_EXPLANATION_LEDGER`. An independent stdlib
and big.Int/big.Rat oracle computes full population/group counts, missing versus
present-empty values, exact share changes and deterministic ranked references.
It checks original scopes, count-only planning, partial high-cardinality fields,
source/read versus custody clocks, representation/capture hashes, pure nullable
side filters, and promotion of the exact held observation. The live fixture makes
eight delayed selected records visible before Save: the saved observation retains
160 selected records while explicit reuse sees 168. A lost acknowledgment and
retry must return the same capture, with no source read. Twenty-one changed
corruptions must reject; mathematical/ranking corruptions are rehashed so the
independent oracle, rather than only checksum detection, must reject them.

`TestQuintPopulationExplanationOwnershipLedger` uses
`GOO_POPULATION_EXPLANATION_OWNERSHIP_LEDGER` to check real completed responses
held across cancellation/navigation, retained return, a fresh explanation and
explicit staged-side execution. Eleven changed controls reject stale ownership,
extra reads/plans, shifted scope, wrong nullable membership and reused tokens.

Run these from `verification` after journey 177 produces the compact files under
`artifacts/population-explanations/<environment>/`:

```sh
GOO_POPULATION_EXPLANATION_LEDGER=/absolute/path/to/ledger.json \
  go test -run '^TestQuintPopulationExplanationLiveLedger$' -count=1 -v .
GOO_POPULATION_EXPLANATION_OWNERSHIP_LEDGER=/absolute/path/to/ownership.json \
  go test -run '^TestQuintPopulationExplanationOwnershipLedger$' -count=1 -v .
```

The `population_explanation` and `population_explanation_ownership` Quint models
replay the finite observed action order and logical API effects: source operations,
pure planning and observed-result promotions. The main trace has eight source
operations, two promotions and five plans; ownership has four source operations
and four plans. These are browser API effects, not counts of internal SQL reads.
Arithmetic and fixture membership are checked by the independent Go oracle before
qobs/quintgo replay. The models do not prove the full evaluator, all concurrent
interleavings, collector completeness or production storage durability. Native
Hegel/backend tests separately exercise generated arithmetic, field failure,
changed reads, byte bounds and snapshot expiry/retry behavior.

Recorded local validation on 2026-10-24:

| Actual journey ledger | Native result | Retained log |
| --- | --- | --- |
| `population-explanation-3107cb81d7/ledger.json` (final compact presentation) | Baseline accepted; all 21 controls rejected, 104.93s | [Main validation](../artifacts/population-explanations/population-explanation-3107cb81d7/native-validation.txt) |
| `population-explanation-da32ba5df3/ownership.json` | Baseline accepted; all 11 controls rejected, 41.46s | [Ownership validation](../artifacts/population-explanations/population-explanation-da32ba5df3/native-validation.txt) |

These environment-specific ledgers/logs are generated local artifacts. Re-run
journey 177 to create new files when reproducing outside this workspace. The
main verifier also passed the prior `population-explanation-bb8dfc9ade` ledger
(87.55s); the final compact presentation retained the same arithmetic and API
effect contract. An initial native assumption that unknown observation tokens
returned HTTP 410 was corrected to the established HTTP 409 promotion contract;
the initial diagnostic log remains beside that earlier ledger.

Activity explanations (journey 178) use the existing explanation engine over
fixed Activity scopes. `TestHegelActivityExplanationScopeRoundTrip` generates
nested nullable string and typed integer predicates for logs/spans, including
integers above binary64 precision. It checks Go JSON round trips, preservation
of original saved scopes, adjacent equal-width previous windows and bounded brush
windows through the existing count planner and parameterized SQL boundary. This
does not duplicate the JavaScript scope helper; its unit tests live with that
helper.

`TestQuintActivityExplanationLiveLedger` is opt-in with
`GOO_ACTIVITY_EXPLANATION_LEDGER`. The independent source-fact oracle checks the
actual held-row chart as a sample, fixed complete-window and brushed queries,
original saved capture scopes, exact counts/shares/rank, immutable capture hashes,
late-arrival versus observed-result promotion, fresh reuse and side-filter
membership. A finite Quint replay checks the observed action order and browser
API effect counts. These are browser request counts, not internal SQL reads,
and neither replay nor complete aggregate results prove transactional snapshots
or complete telemetry. Actual source-ledger validation is required; absent an
environment variable the test skips.

`TestQuintActivityExplanationOwnershipLedger` is opt-in with
`GOO_ACTIVITY_EXPLANATION_OWNERSHIP_LEDGER`. Its observed held-response journey
covers resume, navigation and dirty-scope cancellation, saved-scope GET ownership,
fresh Run and a late side-filter plan. The independent oracle checks four actual
explanation results and the typed filter. The finite model checks the seventeen
actions and API effects; captured DOM snapshots must show no stale field rows or
staged link, and an interrupted saved-scope loader must become usable again. It
is a replay of these observed schedules, not an exhaustive concurrency proof.

These Activity tests require the read-only copied full stored original capture
as `scope-capture.json` beside the ledger. A public capture page contains only
100 retained records and cannot reconstruct the original hash. The oracle hashes
the full stored representation, verifies every retained row against emitted
facts and compares the public prefix structurally. Raw JSON record formatting may
change across browser transport; structural comparison uses `json.Number`, while
custody hashing retains the actual complete stored representation.

`TestActivityExplanationSavedBaselineLedger`, enabled by
`GOO_ACTIVITY_EXPLANATION_SAVED_BASELINE_LEDGER`, checks the supplemental actual
API observation after one late record arrives in the saved baseline's original
window. It verifies the exact original baseline query, the fresh explanation's
new baseline count, unchanged selection count, independent exact field/rank
results, and byte-identical original capture files before/after. This API-only
record has no invented browser lifecycle replay.

From `verification/`, run the relevant entrypoint against its retained artifact
(use the configured Go toolchain and writable Go/Hegel caches):

```sh
GOO_ACTIVITY_EXPLANATION_LEDGER=../artifacts/activity-explanations/activity-explanation-a79a034c19/ledger.json \
  go test -run '^TestQuintActivityExplanationLiveLedger$' -v .
GOO_ACTIVITY_EXPLANATION_LEDGER=../artifacts/activity-explanations/activity-explanation-8bbd9d4587/ledger.json \
  go test -run '^TestQuintActivityExplanationLiveLedger$' -v .
GOO_ACTIVITY_EXPLANATION_OWNERSHIP_LEDGER=../artifacts/activity-explanations/activity-explanation-4b586590f2/ownership.json \
  go test -run '^TestQuintActivityExplanationOwnershipLedger$' -v .
GOO_ACTIVITY_EXPLANATION_SAVED_BASELINE_LEDGER=../artifacts/activity-explanations/activity-explanation-a79a034c19/saved-baseline-late-arrival.json \
  go test -run '^TestActivityExplanationSavedBaselineLedger$' -v .
```

Actual journey 178 acceptance:

| Evidence | Native result | Retained stdout |
| --- | --- | --- |
| [Spans main ledger](../artifacts/activity-explanations/activity-explanation-a79a034c19/ledger.json) | Baseline accepted; all 25 changed controls rejected; 200.18s | [Main log](../artifacts/activity-explanations/activity-explanation-a79a034c19/native-validation.txt) |
| [Logs main ledger](../artifacts/activity-explanations/activity-explanation-8bbd9d4587/ledger.json) | Baseline accepted; all 25 changed controls rejected; 189.83s | [Main log](../artifacts/activity-explanations/activity-explanation-8bbd9d4587/native-validation.txt) |
| [Held ownership ledger](../artifacts/activity-explanations/activity-explanation-4b586590f2/ownership.json) | Baseline accepted; all 16 changed controls rejected; 79.54s | [Ownership log](../artifacts/activity-explanations/activity-explanation-4b586590f2/native-validation.txt) |
| [Saved baseline late arrival](../artifacts/activity-explanations/activity-explanation-a79a034c19/saved-baseline-late-arrival.json) | Baseline accepted; all 8 changed controls rejected; 4.61s | [Supplemental log](../artifacts/activity-explanations/activity-explanation-a79a034c19/native-saved-baseline-validation.txt) |

The generated ledgers and copied original source captures are local artifacts.
Both Quint models typecheck; the generated scope property passes 70 examples.
Main ledgers contain nineteen actions, five explicit source operations, two
promotions, one pure side plan and one stream. Ownership contains seventeen
actions, four explicit source operations, one pure plan and three explicit stream
starts. The supplemental baseline changes from 240 to 241 after an actual late
arrival; the selection remains 248 and the original stored capture bytes stay
identical. No capture page or held sample supplies the fresh explanation totals.

Initial native diagnostics exposed test representation assumptions: a public page
cannot rehash a full retained capture, raw JSON row formatting can change through
browser/held-response transport, and an omitted tail signal means logs. The
completed checks require full stored original captures and exact hashes, compare
public record values structurally with exact numeric decoding, and normalize the
existing logs default. Initial diagnostics are retained beside the ledgers,
including the spans `native-initial-rejection-transcript.txt` and ownership
`native-rawmessage-diagnostic.txt`. Successful stdout retains some raw-format
comparison debug labels; these are not the structural comparison invariants.
Current test diagnostics report only the actual structural/hash guards.

Error triage (journey 179) adds
`TestHegelErrorTriageProjectionAndRules`. Seventy generated examples each cover
twelve ordinary span-event shapes, independent nullable type projection,
repetition/reversal invariance and mismatched-array refusal by the combined
type/state projection. Names-only exception presence remains independently
knowable when attribute alignment is unavailable. All seven supported
span/log rule modes cross the JavaScript template → Go typed query boundary and
are checked against an independent raw-fact oracle, including parent-scope
exclusion, case-sensitive names/text and exact uint64 severity boundaries. A
handled exception event is evidence; the property does not label the span failed
unless a selected rule actually says so. The source adapter's real ClickHouse
parity checks remain separate. Live journey/model acceptance is not claimed by
this generated test.

`TestQuintErrorTriageLiveLedger` is opt-in with `GOO_ERROR_TRIAGE_LEDGER` and
requires an actual `scope-capture.json` copied read-only beside that ledger.
Its independent ordinary-OTLP oracle checks error-rule membership, record-based
counts, nullable service/type groups, every time bucket, event names/attributes/
nanosecond times, trace IDs and the supplied exception inspector details. It
checks exact parent/inspection/within-service/previous scopes, count-comparison
shares and ordering, comparison basis, full stored capture SHA256 and retained
memberships, the public capture prefix, reusable YAML intent and evidence-note
references. Main observed lifecycle replay has an explicit three-read trace
branch for spans; logs do not invent a corresponding trace action.

`TestQuintErrorTriageOwnershipLedger` is opt-in with
`GOO_ERROR_TRIAGE_OWNERSHIP_LEDGER`. It checks stale open attempts after a dirty
scope, applying a new scope, hiding the owner and resuming Activity: before/after
URLs, hidden panels, source-free counters and explicit stream starts. No actual
fixture acceptance is implied when these opt-in tests skip.

For these checks the independent semantic oracle rejects corrupted arithmetic,
source scopes and capture contents before running Quint. Quint replays the valid
source ledger and lifecycle mutations that preserve those source facts. This
avoids repeatedly invoking the model checker on already-invalid arithmetic and
keeps the two forms of evidence distinct. The models cover observed finite action
orders and logical browser API effects, not all schedules, internal SQL read
counts, telemetry completeness or failure/incident causation. Supplemental state
and alternate-rule API reads are recorded separately from browser action counters.

Actual journey 179 acceptance:

| Evidence | Native result | Retained stdout |
| --- | --- | --- |
| [Spans main ledger](../artifacts/error-triage/error-triage-d2ace37ca6/ledger.json) | Baseline accepted; all 33 changed controls rejected; 23.51s | [Spans log](../artifacts/error-triage/error-triage-d2ace37ca6/native-validation.txt) |
| [Logs main ledger](../artifacts/error-triage/error-triage-c0de66f5dc/ledger.json) | Baseline accepted; all 33 changed controls rejected; 20.09s | [Logs log](../artifacts/error-triage/error-triage-c0de66f5dc/native-validation.txt) |
| [Stale owner ledger](../artifacts/error-triage/error-triage-5c76f5e2eb/ownership.json) | Baseline accepted; all 14 changed controls rejected; 10.85s | [Ownership log](../artifacts/error-triage/error-triage-5c76f5e2eb/native-validation.txt) |

Both Quint models typecheck. The final generated projection/rule property passes
70 examples in 4.95s; opt-in entrypoints skip honestly without their artifact
environment variables. Main spans replay contains twenty-two actions and ten
source operations, including three explicit trace reads. Logs contains twenty-one
actions and seven source operations. Both contain one stream and two explicit
publications (reusable question and evidence notes). Ownership replays eight
actions with zero telemetry reads/publications and three explicit stream starts.
The main full-population counts are 180 spans and 260 logs, versus a 100-record
page. Duplicate exception events count as one captured span. The fresh expanded
trace has one captured span and no captured linked logs in this fixture; this is
bounded evidence, not a complete-trace or telemetry-completeness guarantee.

The independent native oracle initially rejected the logs ledger's supplemental
rule reads. The harness indexed a normalized, flattened OR expression: the read
labeled `status` actually selected only severity numbers 17–24 (160), while the
read labeled `type` selected the literal severity `ERROR` (20). The main UI
observation, source capture and comparison already passed. The harness reran only
those supplemental actual API requests using the public rule helpers; the
independent oracle remained unchanged. Correct full-rule counts are 200 for
status evidence and 80 for structured type/message/stack evidence. They overlap,
so the default combined population is 260, not their sum.

The [rejected original ledger](../artifacts/error-triage/error-triage-c0de66f5dc/ledger-rejected-rule-indexing.json),
[initial rejection](../artifacts/error-triage/error-triage-c0de66f5dc/native-validation-rejected-rule-indexing.txt)
and [actual API correction metadata](../artifacts/error-triage/error-triage-c0de66f5dc/rule-read-correction.json)
are retained. Correction metadata records the original/new ledger hashes and
actual query requests; all other main/lifecycle fields remained identical. No
application semantics or native rule/source/hash guard changed to accept it.

From `verification/`, with the configured Go toolchain and writable Go/Hegel
caches:

```sh
GOO_ERROR_TRIAGE_LEDGER=../artifacts/error-triage/error-triage-d2ace37ca6/ledger.json \
  go test -run '^TestQuintErrorTriageLiveLedger$' -v .
GOO_ERROR_TRIAGE_LEDGER=../artifacts/error-triage/error-triage-c0de66f5dc/ledger.json \
  go test -run '^TestQuintErrorTriageLiveLedger$' -v .
GOO_ERROR_TRIAGE_OWNERSHIP_LEDGER=../artifacts/error-triage/error-triage-5c76f5e2eb/ownership.json \
  go test -run '^TestQuintErrorTriageOwnershipLedger$' -v .
```

Decimal numeric verification uses an independent ASCII grammar and `math/big`
coefficient oracle in `decimal_numeric_test.go`. `decimal64` declares scale 1–9
and a signed int64 coefficient. Exporter values and typed thresholds must contain
exactly that many fractional digits with a mandatory dot; plus signs, leading
integer zeros, negative zero, exponents, whitespace and extra precision (including
trailing zeros) are invalid. Summaries, histogram geometry and numeric deltas stay
coefficient integers/rationals on the wire. Human display values divide by the
binding's power of ten without floating conversion. Integer bindings omit scale.

The generated checks cover 90 coverage/partition examples, 70 histogram and
human-threshold range-partition examples, 70 comparison/distribution and strict
scale/legacy-wire examples, and 70 stateful examples with 30 scheduled actions
(2,100 total). The state swarm edits scale and source values and freezes prior
observations; frozen raw facts retain their original binding/scale. Thirty fixed
literal cases cover all nine scales, coefficient extrema/overflow, values above
binary64 precision, signed fractions, negative zero and malformed precision.
Expected parsing/formatting does not call production helpers. Differently scaled
comparison cohorts are each individually valid before compatibility is refused.

`TestQuintDecimalNumericLiveLedger` is opt-in with
`GOO_DECIMAL_NUMERIC_LEDGER`; it requires the actual ledger, full read-only copied
`scope-capture.json` and `capture-custody.json` beside it. The oracle checks unique
raw page identities, exact attributes/resources/time/trace IDs, complete counts,
coverage, grouped/time summaries and all 128 coefficient bins against emitted
OTLP facts. It checks human typed thresholds, selected/rest membership including
excluded parse states, exact comparison means/coverage, human rational DOM titles,
scale 1/9 and integer/resource regressions, saved YAML and fresh reuse. The full
400-record source capture is hashed separately from its 100-record public page;
raw-file SHA256/byte count/receipt/copy clocks are checked alongside the typed
capture identity and immutable reopened evidence.

The generic `numeric_authoring` model replays this observed twenty-three-action
workflow: source-free authoring and invalid-input repair, four coverage filters,
parent/range reads, pure brush/Back/planner actions, explicit parent reactivation
and comparison reads,
capture/reopen and package reuse. Capture's action contains the separately named
parent reread and capture reread. Independent source/arithmetic corruption is
rejected before Quint; lifecycle mutations preserving source facts are replayed.
These checks do not prove all interaction schedules, evaluator correctness for
all data, internal SQL read counts, original OTLP scalar types or telemetry
completeness. Separate source reads do not establish an atomic snapshot.

Actual journey 180 acceptance:

| Evidence | Native result | Retained stdout |
| --- | --- | --- |
| [Final spans ledger](../artifacts/decimal-numerics/decimal-numerics-6cf7ac4c11/ledger.json) | Baseline accepted; all 38 changed controls rejected; 36.68s | [Spans log](../artifacts/decimal-numerics/decimal-numerics-6cf7ac4c11/native-validation.txt) |
| [Final logs ledger](../artifacts/decimal-numerics/decimal-numerics-630ae6e1cc/ledger.json) | Baseline accepted; all 38 changed controls rejected; 33.20s | [Logs log](../artifacts/decimal-numerics/decimal-numerics-630ae6e1cc/native-validation.txt) |
| [Generated properties and fixed boundaries](../artifacts/decimal-native-properties.txt) | 300 generated examples, including 2,100 scheduled swarm steps; 30 fixed rows; 3.733s | Same linked log |

The generic authoring model typechecks. Both actual traces contain twenty-one
actions, fourteen explicit source operations, two pure selection plans, one
comparison protocol call and one package publication. Each source population has
400 records: 160 valid, 10 missing, 10 present-empty and 220 invalid at scale 2.
The coefficient interval `[128,512)` is authored as human predicates `[1.28,5.12)`
and selects 30 records. Its mean is the exact coefficient rational `983/3`; its
human mean is `983/300 USD`. The UI's unreduced human fraction is accepted only
when it is rationally identical, with an exact matching title. Domain sentinel
geometry remains a coefficient bound and is never emitted as an invalid human
predicate. Scale 1/9, resource-field and legacy integer source observations are
also checked against their original raw values.

Each final ledger has its real full stored source capture and raw custody sidecar:
[spans custody](../artifacts/decimal-numerics/decimal-numerics-6cf7ac4c11/capture-custody.json)
and [logs custody](../artifacts/decimal-numerics/decimal-numerics-630ae6e1cc/capture-custody.json).
The independent guard verifies all 400 retained records and their hashes, not
merely the public 100-record page. Rejection controls target duplicate IDs, raw
attribute/resource mutation, scale metadata, coefficients, bins, human thresholds,
selected/rest membership, rational displays, capture identity/custody, package
reuse, source-free staging/repair/brush/reopen and protocol/publication effects.

An [initial diagnostic](../artifacts/decimal-numerics/decimal-numerics-93cf173cf5/native-validation-rejected-request-effect.txt)
on the earlier accepted logs source fixture passed every source/scope, capture,
comparison and package guard but rejected the request ledger's explicit
`comparison` effect. The verifier had not yet recognized that observer category.
It now requires that entry to be exactly `/api/compare`, match the typed observed
partition request and occur exactly once. Source/read assertions were retained;
no application or arithmetic semantics changed. Final acceptance uses the two
final artifacts above.

From `verification/`, with the configured toolchain and writable Go/Hegel caches:

```sh
go test -run '^(TestHegelDecimal64|TestDecimal64FixedScaleBoundaryContract)' -v .
GOO_DECIMAL_NUMERIC_LEDGER=../artifacts/decimal-numerics/decimal-numerics-6cf7ac4c11/ledger.json \
  go test -run '^TestQuintDecimalNumericLiveLedger$' -v .
GOO_DECIMAL_NUMERIC_LEDGER=../artifacts/decimal-numerics/decimal-numerics-630ae6e1cc/ledger.json \
  go test -run '^TestQuintDecimalNumericLiveLedger$' -v .
```

### Contextual numeric plot scope (181)

`TestHegelContextualNumericPlotScope` invokes the actual client-side
`numeric-plot.plotQuestion` helper through Node for 70 generated cases, then
checks the resulting query through the Go wire/compiler boundary. The independent
checks preserve fixed windows, environment/signal, nested nullable predicates,
exact integer thresholds above 2^53, qualified attribute/resource namespaces and
reported-edge identities with explicit namespace presence. They require the
numeric declaration and powers-of-two histogram while clearing previous grouping,
time buckets, duration/status summaries and pagination offsets. Mutating the
returned predicate and numeric field must leave both original parent and supplied
binding unchanged. This checks authoring and custody, rather than rerunning the
decimal arithmetic campaigns above.

The generated campaign passed in 4.74s; stdout is retained in
[contextual-numeric-plot-properties.txt](../artifacts/contextual-numeric-plot-properties.txt).
Generated requests are not production source-read or browser-lifecycle evidence;
the separate actual journey acceptance is recorded below.

```sh
cd verification
PATH=/workspace/.toolchains/go/bin:$PATH GOPATH=/workspace/.go \
GOCACHE=/workspace/.cache/go XDG_CACHE_HOME=/workspace/.cache GOTOOLCHAIN=local \
go test -run '^TestHegelContextualNumericPlotScope$' -v .
```

`TestQuintContextualNumericPlotLiveLedger` consumes the actual journey ledger,
ordinary raw OTel fixture facts, full stored capture bytes and custody sidecar.
It independently applies the originating SSE batch's fixed half-open window and
original predicate to the fixture, then checks every completed plot's count,
coverage/coefficient summary, all 128 histogram bins, unique inspection-page IDs,
raw strings/timestamps/resources, qualified namespaces and selected/rest partition.
Spans expose both `Attributes` and `SpanAttributes`; both must exactly match the
fixture. Logs expose `Attributes` in their public source DTO. Neither sample
rows nor the fixture corpus size define the all-record measurement population.
The actual original windows contained **387 spans and 382 logs**, from 400 emitted
records per signal, with 27 records in each selected coefficient range.

Final native acceptance passed against those exact ledgers: spans baseline plus
34 guaranteed-changed negative controls in **37.494s**, logs plus 34 in
**43.569s**, ownership plus 14 in **8.277s**, and the two-signal population
supplement plus 14 in **21.532s**. All **96** controls changed the serialized
ledger and were rejected. Controls cover scope/window and namespace drift,
stale presentation measures, duplicate/raw-corrupted inspection rows,
summary/scale/bin corruption, missing excluded rest, altered comparison means,
full stored-capture identity/raw/hash/custody corruption, wrong source endpoints,
and hidden source reads during source-free interactions. Ownership and population
controls also reject stale dialog evidence, changed companion queries and extra
reads when staging or returning.

Each Activity/fixed/discovery/saved origin must preserve its exact parent membership
and fixed window while removing prior presentation measures. The saved origin
remains linked to the original frozen capture question; the newly declared
resource plot runs separately. Full stored capture payloads retain every matching
record, independently validate their typed receipt SHA256, and match the public
inspection-page prefix. Raw file SHA256, byte count, receipt identity and copy/read
clocks are checked against read-only custody sidecars.

The main finite Quint model replays 18 actual actions: opening, declaring,
cancelling, brushing, staging and reopening remain source-free; explicit executions
account for nine source requests, two pure planners, one comparison and one stream
subscription. The capture action contains the separately observed parent rerun and
capture reread. The ownership model replays four actual actions with no fixed
source reads, including navigation, dirty scope and resume invalidating retained
confirmation buttons. `TestQuintContextualNumericPlotPopulationLedger` separately
checks the two-signal population owner: its eight actions preserve both original
queries and companion UI identity while staging a single-signal child from a span
record or observed log resource field. Its four reads are two parent queries and
one per explicitly run child.

These are finite observed action/effect replays, not proofs of all browser schedules,
telemetry completeness, original OTLP scalar types or the evaluator implementation.
Raw-fact arithmetic, membership and hashes are checked independently before replay;
no production evaluator predicts an expected result. The existing decimal parser
property campaigns remain the arithmetic campaign rather than being repeated for
this authoring feature.

Initial control diagnostics are retained. A physical span-attribute mutation first
exposed a verifier blind spot: its generic attribute map was checked while the
redundant physical map was ignored. The oracle was strengthened to check both.
The subsequent logs baseline correctly revealed that the logs public DTO has no
`LogAttributes` field; the guard and mutations now target the actual exposed maps.
Neither correction changed application code, source semantics or fixture results.

- [Spans ledger](../artifacts/contextual-plots/contextual-plot-073c7ceb02/ledger.json),
  [native validation](../artifacts/contextual-plots/contextual-plot-073c7ceb02/native-validation.txt),
  [full capture custody](../artifacts/contextual-plots/contextual-plot-073c7ceb02/capture-custody.json).
- [Logs ledger](../artifacts/contextual-plots/contextual-plot-f339d8d5ac/ledger.json),
  [native validation](../artifacts/contextual-plots/contextual-plot-f339d8d5ac/native-validation.txt),
  [full capture custody](../artifacts/contextual-plots/contextual-plot-f339d8d5ac/capture-custody.json).
- [Ownership ledger](../artifacts/contextual-plots/contextual-plot-334d9637c4/ownership.json)
  and [native validation](../artifacts/contextual-plots/contextual-plot-334d9637c4/native-validation.txt).
- [Two-signal population ledger](../artifacts/contextual-plots/contextual-plot-06a76e3f3d/population.json)
  and [native validation](../artifacts/contextual-plots/contextual-plot-06a76e3f3d/native-validation.txt).
- [Initial span control rejection](../artifacts/contextual-plots/contextual-plot-073c7ceb02/native-validation-rejected-physical-map-control.txt)
  and [logs DTO guard rejection](../artifacts/contextual-plots/contextual-plot-f339d8d5ac/native-validation-rejected-nonexistent-log-physical-map.txt).

Reproduce the opt-in live checks individually by setting
`GOO_CONTEXTUAL_NUMERIC_PLOT_LEDGER`,
`GOO_CONTEXTUAL_NUMERIC_PLOT_OWNERSHIP_LEDGER` or
`GOO_CONTEXTUAL_NUMERIC_PLOT_POPULATION_LEDGER` to the respective actual ledger
above, with the same Go/cache environment as the generated command. Run only the
matching `TestQuintContextualNumericPlotLiveLedger`,
`TestQuintContextualNumericPlotOwnershipLedger` or
`TestQuintContextualNumericPlotPopulationLedger` entrypoint. Without a ledger these
tests explicitly skip rather than claiming live acceptance.

### Versioned log body patterns (182)

`TestHegelLogPatternIndependentProjection` uses a manual UTF-8 byte scanner,
independent of the production regexp/encoder. It checks maximal ASCII digit-run
boundaries, lossless lowercase-hex literal segments, literal-marker collisions,
non-ASCII digits, signed/decimal/UUID punctuation, control characters and Unicode,
256-byte limits and explicit empty/oversize/invalid-UTF8 sentinels. Oversize takes
precedence over invalid UTF-8. Sentinel groups remain explicitly unclassified;
sharing `lp1:o` does not imply that long bodies share a text pattern.

`TestHegelLogPatternCanonicalPredicateBoundary` independently validates whole IDs:
lowercase even-length hex chunks without digit bytes, no empty interior chunks,
and a nonempty UTF-8 representative of at most 256 bytes. It covers malformed,
uppercase, digit-literal, invalid-UTF8, overlong and adjacent-marker forms, logs-only
field validation, exact eq/ne complements and rejection of encoded-substring
filters. The default query retains overall bucketed record counts without the
optional grouped-time-series cap. `TestHegelLogPatternRecordStateSwarm` schedules
append/replace/freeze operations and independently checks all-record grouping and
frozen source-body custody after each step.

The generated campaigns passed in **0.270s**: 80 projection examples, 70 canonical
predicate examples and 70 stateful examples with 20 scheduled steps each,
**220 examples and 1,400 state steps** total. Stdout is retained in
[log-pattern-properties.txt](../artifacts/log-pattern-properties.txt).
The [initial label-contract diagnostic](../artifacts/log-pattern-properties-rejected-label-contract.txt)
records a concurrent display-contract update: raw control/Cf/line-separator
characters now render escaped, while identities and source bodies are unchanged.
The independent label expectation follows that explicit display contract.

Malformed physical UTF-8 is a native/source-adapter concern: OTLP JSON cannot
represent it as an ordinary source string. Generated malformed byte cases do not
claim live UI evidence for `lp1:u`. The separate actual journey, immutable full capture and finite observed-lifecycle
acceptance are recorded below.

```sh
cd verification
PATH=/workspace/.toolchains/go/bin:$PATH GOPATH=/workspace/.go \
GOCACHE=/workspace/.cache/go XDG_CACHE_HOME=/workspace/.cache GOTOOLCHAIN=local \
go test -run '^TestHegelLogPattern' -v .
```

`TestQuintLogPatternLiveLedger` independently filters raw fixture records by the
actual originating fixed Activity window and full namespace/team/service predicate.
It verifies complete pattern-group totals, each padded overall time bucket, unique
raw page identities, unchanged body/attribute/resource/timestamp/trace fields,
optional derived pattern projections, decoded labels and exact all-record share
fractions. The actual original window contained **382 logs across 27 groups**;
the selected text shape contained **128**, and its whole-parent rest contained
**254**, including empty and oversize bodies. Their service distributions differ.
Neither the 100-row inspection page nor source examples define those totals.
Fresh three-minute grammar reuse contained 400 matching logs; the original fixed
capture retained its original scope and counts.

Full stored capture bytes are independently hashed both as the typed receipt
representation and as the copied raw file, with receipt ID, byte count and custody
clocks checked. The 222,507-byte source capture holds every one of its 382 matching
records; its public page is checked as the exact retained prefix. The main finite
model replays 16 actual actions and seven logical source requests, one comparison,
one publication and one stream subscription. Sorting, raw inspection, drill
staging, back navigation, reopening and reuse authoring remain source-free.
Those logical HTTP requests are not a count of internal ClickHouse SQL statements.

`TestQuintLogPatternOwnershipLedger` replays three actions against the real hidden
or dirty fixed-question owner: retained links stay inert after invalidation, with
unchanged URL/stage counts and no additional source reads. The hidden owner remains
connected in the recorded observation. `TestQuintLogPatternCardinalityLedger`
independently derives 1,100 distinct valid patterns, checks the ungrouped ready
probe against the exact same scope and the actual grouped refusal HTTP 502, and
requires the absence of count, rows, groups and time-series payloads. Its two-action
model allows one explicit failed read; no partial top list becomes evidence.

Final native acceptance passed with **65 guaranteed-changed negative controls**:
main baseline plus 41 controls in **40.885s**, ownership plus 12 in **11.270s**,
and cardinality plus 12 in **6.712s**. Every control changed serialized evidence
and was rejected. They cover raw-body/identity/group/time corruption, duplicate
rows/groups, rounded or wrong-denominator shares, scope drift, lost unclassified
rest, altered service comparison, capture/hash/custody mutation, stale owners,
extra source effects, and partial high-cardinality payloads.

The finite models cover the observed action sequences and effects; they are not
proofs of every browser schedule, all source telemetry, or the evaluator. Raw-fact
normalization, membership, counts, fractions and hashes are checked independently
before replay. The first native display guard retained the obsolete UI state name
`oversized`; the deployed UI matches the Go contract `oversize`. That diagnostic is
preserved, and the final oracle uses the agreed state without changing application
code, source facts or semantic expectations.

- [Main ledger](../artifacts/log-patterns/log-patterns-7e40a8e9f4/ledger.json),
  [native validation](../artifacts/log-patterns/log-patterns-7e40a8e9f4/native-validation.txt)
  and [full capture custody](../artifacts/log-patterns/log-patterns-7e40a8e9f4/capture-custody.json).
- [Ownership ledger](../artifacts/log-patterns/log-patterns-7e3f5ef9fc/ownership.json)
  and [native validation](../artifacts/log-patterns/log-patterns-7e3f5ef9fc/native-validation.txt).
- [High-cardinality refusal ledger](../artifacts/log-patterns/log-patterns-bccde52ccd/cardinality.json)
  and [native validation](../artifacts/log-patterns/log-patterns-bccde52ccd/native-validation.txt).
- [Initial display-state diagnostic](../artifacts/log-patterns/log-patterns-7e40a8e9f4/native-validation-rejected-ui-state-alias.txt).

Reproduce the native checks individually with `GOO_LOG_PATTERN_LEDGER`,
`GOO_LOG_PATTERN_OWNERSHIP_LEDGER` or `GOO_LOG_PATTERN_CARDINALITY_LEDGER` pointing
to its actual ledger, using the Go/cache environment above and the corresponding
`TestQuintLogPatternLiveLedger`, `TestQuintLogPatternOwnershipLedger` or
`TestQuintLogPatternCardinalityLedger` entrypoint. Without its actual ledger each
entrypoint explicitly skips.

### Log-pattern comparisons across time (183)

`TestHegelLogPatternComparisonCanonicalBoundary` checks the narrow existing count
comparison protocol for 70 generated valid pairs, including known-empty and
changed-read states. Malformed pattern IDs are injected into either side with
positive group counts equal to that side's population count; the rejection must
specifically identify `body_pattern_v1`. This prevents unrelated count/state
errors from masking a missing canonical-ID guard, including when the untouched
opposite side is empty or changed. Legacy service distributions still accept
arbitrary exact string values. Adaptive bucket widths keep generated scopes from
1 ms through 120 minutes valid.

`TestHegelLogPatternComparisonExactClientModel` invokes the actual client module
through Node for 80 generated pairs and all three metric orderings. Independent
standard-library `big.Int`/`big.Rat` arithmetic checks the full identity union,
counts, per-second rates, percentage shares, current-minus-baseline differences
and exact ordering. Cases exceed 2^53, use unequal-duration windows with equal
rates, include an empty side with known zero rates and undefined shares, and
include changed-read accounting mismatches. Unknown evidence preserves reported
counts but cannot infer missing-side zeros, rates, shares, differences or absence.
The property also checks immutable input/output snapshots, exact adjacent previous
windows and the original questions retained by pure planning.

The generated campaigns passed in **17.416s**: **150 examples, 240 metric
projections and 640 malformed response-binding controls**. Those controls reject
mismatched source bases, counts, states, result rows, environments, windows,
canonical identities and distribution fields. Stdout is retained in
[log-pattern-comparison-properties.txt](../artifacts/log-pattern-comparison-properties.txt).
These generated cases are pure API/model evidence. Separate actual source reads,
capture custody and finite observed UI lifecycle acceptance are recorded below.

```sh
cd verification
PATH=/workspace/.toolchains/go/bin:$PATH GOPATH=/workspace/.go \
GOMODCACHE=/tmp/goo-module-cache GOCACHE=/workspace/.cache/go-build \
XDG_CACHE_HOME=/workspace/.cache GOTOOLCHAIN=local GOMAXPROCS=2 \
go test -run '^TestHegelLogPatternComparison' -v .
```

`TestLogPatternComparisonFullTwoThousandUnion` separately checks the actual API
and client model with 1,000 distinct groups on each side and a 2,000-identity union.
The independent exact-rate/order oracle requires every identity rather than a
combined 1,000-group truncation. This deterministic boundary passed in **0.862s**;
stdout is retained in
[log-pattern-comparison-union.txt](../artifacts/log-pattern-comparison-union.txt).
The property campaigns above used the legacy Go-cache profile; the reproduction
profile shown here follows the environment's current module/build-cache paths.

The actual across-time acceptance passed independently against ordinary raw log
fixtures. `TestQuintLogPatternTimeLiveLedger` derives each side's complete pattern
set separately from its exact fixed selector and half-open event-time window,
then verifies the full identity union, raw source pages, group/time totals, exact
counts/rates/shares/deltas, all three metric orderings, DOM exact attributes and
shared visual scales. The common shape has 320 records over the saved 120-second
scope and 160 over the current 60-second scope: both rates are exactly **8/3 logs/s**,
while count bars have a 2:1 ratio. Exact values and titles remain rational strings;
CSS bar widths independently follow the display contract's floor to hundredths
of a percentage point. Shares use a fixed shared 0–100% axis.

The original saved capture deliberately groups by service. Loading its scope
preserves its original selector/window, then replaces presentation with the same
pattern profile for explicit fresh reads. Its original **400** source records and
all 191,983 stored bytes remain unchanged after 12 late baseline-only logs become
visible. The actual fresh baseline contains **412**, with current **400**. Both
source-read clocks follow the actual ready probe, while linked source-capture
clocks establish the comparison capture's later fresh reads. Native checks retain
the complete original capture's typed receipt hash, raw file SHA256, receipt ID,
400-record membership, public-page prefix and before/after byte equality. Fresh
comparison payloads are complete and independently hash-validated; paginated
linked source pages are validated as pages rather than falsely rehashed as full
captures. Reusable configuration retains exact questions rather than observed
counts.

`TestQuintLogPatternTimeEmptyLedger` verifies a real zero-record preceding gap:
its rates and counts are known zero, shares and share differences are undefined,
and the complete other-side group union remains visible despite the API's empty
`no_data` row array. `TestQuintLogPatternTimeOwnershipLedger` verifies two real
upstream successful reads whose deliveries are respectively aborted or held across
navigation. Failed delivery produces no comparison protocol, comparison section
or absence labels. A held response cannot publish after return; explicit recovery
rereads both scopes. A retained hidden-but-connected side link cannot navigate,
stage another question or read source data.

The finite models replay **20 main, 3 empty and 7 ownership actions**. The main
trace accounts for nine logical source API operations, three pure comparison
calls, one configuration write and six storage-only GETs. Storage GETs include the
saved scope, freshly captured side pages, and reopened comparison/side pages.
Staging, metric changes, side/parent return, scope loading and reopening do not
add source reads. These are observed API/effect sequences, not internal SQL counts
or proofs of every browser schedule. Independent raw-fact arithmetic, scope,
custody and presentation checks run before replay. Generated changed-read cases
exercise unknown semantics; the actual failure journey records transport loss
rather than manufacturing inconsistent source telemetry.

All **93 guaranteed-changed serialized controls** were rejected:

- Main baseline plus 55 controls: **40.999s**.
- Known-empty baseline plus 18 controls: **9.250s**.
- Failed/held ownership baseline plus 20 controls: **9.897s**.

Controls cover unequal-window denominator errors, count/rate confusion, lost
negative signs, missing union/unclassified groups, incorrect absence or
unavailability, exact source scopes, late data beyond an inspection page,
capture-byte/hash/custody mutation, stale read clocks, configuration drift,
independent side scales, clipped/rounded exact labels and hidden source effects.

Initial observer diagnostics are retained. The old custody helper assumed a
literal `docker cp` description; this fixture records the actual read-only query
container capture-store transport instead. The 183 checker validates that actual
description together with all original bytes/hashes/membership/clocks. The first
visual oracle also assumed unquantized CSS widths and a fitted percentage domain;
it now independently calculates the documented hundredth-percent floor and fixed
0–100% share domain. Exact rational model/data/title checks were unchanged. No
application code or raw fixture evidence was modified to pass these checks.

- [Main ledger](../artifacts/log-pattern-time/log-pattern-time-d9bcc1b3fe/ledger.json),
  [native validation](../artifacts/log-pattern-time/log-pattern-time-d9bcc1b3fe/native-validation.txt)
  and [original capture custody](../artifacts/log-pattern-time/log-pattern-time-d9bcc1b3fe/capture-custody.json).
- [Known-empty ledger](../artifacts/log-pattern-time/log-pattern-time-568c93a96c/empty.json)
  and [native validation](../artifacts/log-pattern-time/log-pattern-time-568c93a96c/native-validation.txt).
- [Failed/held ownership ledger](../artifacts/log-pattern-time/log-pattern-time-519626dc3b/ownership.json)
  and [native validation](../artifacts/log-pattern-time/log-pattern-time-519626dc3b/native-validation.txt).
- [Initial observer rejection](../artifacts/log-pattern-time/log-pattern-time-d9bcc1b3fe/native-validation-rejected-custody-frozen-assumptions.txt)
  and [isolated diagnostic](../artifacts/log-pattern-time/log-pattern-time-d9bcc1b3fe/native-validation-diagnostic.txt).

Reproduce one actual checker at a time using the tested module/build-cache profile:

```sh
cd verification
PATH=/workspace/.toolchains/go/bin:$PATH GOPATH=/workspace/.go \
GOMODCACHE=/tmp/goo-module-cache GOCACHE=/workspace/.cache/go-build \
XDG_CACHE_HOME=/workspace/.cache GOTOOLCHAIN=local GOMAXPROCS=2 \
GOO_LOG_PATTERN_TIME_LEDGER=../artifacts/log-pattern-time/log-pattern-time-d9bcc1b3fe/ledger.json \
go test -run '^TestQuintLogPatternTimeLiveLedger$' -v .
```

Use `GOO_LOG_PATTERN_TIME_EMPTY_LEDGER` with
`TestQuintLogPatternTimeEmptyLedger`, or
`GOO_LOG_PATTERN_TIME_OWNERSHIP_LEDGER` with
`TestQuintLogPatternTimeOwnershipLedger`, for the respective receipts above.
Without the appropriate actual ledger each entrypoint explicitly skips.

### Trace-page latency breakdown (184)

`trace_page_breakdown_test.go` and `trace_page_oracle_test.go` check supplied-page interval coverage independently of the normative merging implementation. The endpoint-cell partition oracle is cross-checked against unit-grid occupancy on small integer intervals. Eighty generated pages exercise overlap, zero-length intervals, translation beyond binary64 precision, safe trillion-fold scaling, input immutability and permutation (240 transformed pages plus 240 permutations). Seventy further generated cases compare the whole normative Go/actual-Node DTO and the independent graph oracle, including duplicates, cycles, missing parents, outside intervals, overflow, malformed fields and nullable versus empty group labels. Eight deterministic authority boundaries include links that must never create child edges; a separate group-sum case exceeds uint64 without wrapping. The expanded campaign passed **4.592s**; [actual stdout](../artifacts/trace-page-breakdown-properties.txt).

The actual-ledger native checks independently validate source membership, raw physical timestamps/durations/parent IDs/attribute namespaces, all page-local interval measures, exact reason sets, group indexes and known/unknown counts. Full-query inclusive duration/status aggregates remain separate from page-only coverage. DOM checks bind exact values, shared group maxima, knownness, exact titles, independently floored 0.01% CSS widths, equal physical track widths and unclipped desktop/mobile labels. The physically preserved duplicate IDs, cycles, outside-parent timing and the 126-record query split into pages of 100 and 26 all passed. A child's unavailable residual does not poison an otherwise valid ancestor edge; a parent outside the supplied page does not invalidate the row's own child coverage.

All three actual ledgers passed, with **80 guaranteed-changed rejecting controls**. Each control checks that serialized evidence changed before requiring rejection. Six controls are also replayed through Quint: an unexpected source effect and wrong action order for each lifecycle.

| Check | Actual artifact | Rejected controls | Result |
| --- | --- | ---: | --- |
| `TestQuintTracePageBreakdownLiveLedger` | [main ledger](../artifacts/trace-page-breakdown/trace-breakdown-36054c3400/ledger.json), [stdout](../artifacts/trace-page-breakdown/trace-breakdown-36054c3400/native-validation.txt) | 38 | PASS 7.415s |
| `TestQuintTracePageGraphsLedger` | [graph/page ledger](../artifacts/trace-page-breakdown/trace-breakdown-382ef74648/graphs.json), [stdout](../artifacts/trace-page-breakdown/trace-breakdown-382ef74648/native-validation.txt) | 26 | PASS 6.927s |
| `TestQuintTracePageOwnershipLedger` | [ownership ledger](../artifacts/trace-page-breakdown/trace-breakdown-96fed1dbe0/ownership.json), [stdout](../artifacts/trace-page-breakdown/trace-breakdown-96fed1dbe0/native-validation.txt) | 16 | PASS 5.903s |

The three qobs/Quint model pairs have **7 / 6 / 3 observed actions**. Main effects are search 1, trace expansion plus its existing linked-log read 3, source-free group highlight/clear 3, selected-row linked-log read 4, explicit fresh capture 5, and source-free reopen 5. The six graph cases reach 20 logical source operations, including the second trace page and its existing linked-log read. Ownership's three actions retain the three-read setup while closed/hidden controls remain inert and a current group highlight resumes without a source read. Raw event names map to `observe_`-prefixed model actions. These finite replays check recorded owner/source discipline, not every possible application schedule or internal SQL request count.

The main capture retains all five actual records. Its complete stored representation is **8,651 bytes**, raw SHA256 `f5baae3da9a4d968dde7fcc2c7ab05c7be4e47fd42f981d78c5665edb82dc452`, receipt `de613dc3648092b7bd4a1ad1e7379506a34255df66d75771fe190c7c3e5ad64a`. Before/after bytes are identical. The native check hashes the complete typed representation from the stored bytes, validates raw SHA/length, original question/membership and custody-after-source clocks, then checks the saved/reopened public payload against it semantically.

Initial observer rejections are preserved in [the first diagnostic](../artifacts/trace-page-breakdown/trace-breakdown-36054c3400/native-validation-rejected-initial-observer.txt), [isolated guards](../artifacts/trace-page-breakdown/trace-breakdown-36054c3400/native-validation-diagnostic.txt) and [capture investigation](../artifacts/trace-page-breakdown/trace-breakdown-36054c3400/native-validation-diagnostic-details.txt). The existing waterfall enriches raw rows with a non-authoritative `duration_ms` Number alias. The final oracle validates exactly that derived conversion, removes only that alias for comparison, and still checks every authoritative raw field. Browser JSON roundtripping also removes ClickHouse's raw-row slash escape in `GET \/checkout`; public semantic equality therefore does not reproduce the original raw-message hash. The complete stored typed digest does reproduce the receipt. Neither correction changes application code or fixture evidence, and no full-capture hash guard was dropped. Temporary diagnostic output helpers were removed.

Reproduce serially after browser/actor ownership is released (each live entrypoint skips if its artifact environment variable is absent):

```sh
cd /workspace/goo/verification
export PATH=/workspace/.toolchains/go/bin:$PATH GOPATH=/workspace/.go
export GOMODCACHE=/tmp/goo-module-cache GOCACHE=/workspace/.cache/go-build
export XDG_CACHE_HOME=/workspace/.cache GOTOOLCHAIN=local GOMAXPROCS=2
go test -run '^Test(HegelTracePage|TracePageBreakdownAuthority)' -v .
GOO_TRACE_PAGE_LEDGER=/workspace/goo/artifacts/trace-page-breakdown/trace-breakdown-36054c3400/ledger.json go test -run '^TestQuintTracePageBreakdownLiveLedger$' -v .
GOO_TRACE_PAGE_GRAPHS_LEDGER=/workspace/goo/artifacts/trace-page-breakdown/trace-breakdown-382ef74648/graphs.json go test -run '^TestQuintTracePageGraphsLedger$' -v .
GOO_TRACE_PAGE_OWNERSHIP_LEDGER=/workspace/goo/artifacts/trace-page-breakdown/trace-breakdown-96fed1dbe0/ownership.json go test -run '^TestQuintTracePageOwnershipLedger$' -v .
```

Observed coverage is not CPU/self time, complete exclusive time or a critical path; trace completeness remains unverified. Inclusive group sums may overlap in time. No new endpoint, query, persistence format or source completeness claim is introduced by this verification.

### Supplied trace-page comparisons (185)

`trace_comparison_oracle_test.go` derives both sides from raw facts with the independent endpoint-cell/graph oracle, builds the exact nullable service/operation identity union, and computes signed integer differences and relative starts with `math/big`. It never uses `CompareTracePages` to produce expected values. Repeated labels are never zipped or deduplicated into invocation matches. A unique-label candidate additionally requires reported labels, a single valid reported trace on each page, unambiguous valid row identities, valid row shape and equal nonempty reported span kinds. Missing groups do not become zero; incomplete metric sums withhold their differences independently of other known measures.

The pure campaign in `trace_comparison_test.go` passed **220 generated examples and eight fixed authority/knownness boundaries in 6.166s**: [actual stdout](../artifacts/trace-comparison-properties.txt). Eighty examples check the raw oracle, side swap and page permutation; seventy compare actual Node/Go whole DTOs against the oracle, including odd-coefficient scaling that exercises signed duration/relative-start values beyond binary64 precision; seventy test simultaneous page translations and exact positive affine scaling. Fixed cases distinguish known zero, missing labels, present empty labels, absent groups, repeated labels, kind mismatch/unreported kind and unknown timing with known inclusive duration. The initial smaller-delta campaign also passed and is retained as `artifacts/trace-comparison-properties-initial-pass.txt`; the final generator deliberately strengthens large-delta coverage. This stateless projection uses generated metamorphisms rather than an artificial evaluator swarm; actual owner state transitions are checked separately below.

The three real ordinary-OTLP ledgers passed on their first native runs, with **80 guaranteed-changed rejecting controls**, including six traces rejected by Quint itself. Each corruption is checked for a serialized change before rejection. No application code or raw fixture was changed to pass these native checks.

| Check | Actual artifact | Rejected controls | Result |
| --- | --- | ---: | --- |
| `TestQuintTraceComparisonLiveLedger` | [main ledger](../artifacts/trace-comparison/trace-comparison-618c4bebb6/ledger.json), [stdout](../artifacts/trace-comparison/trace-comparison-618c4bebb6/native-validation.txt) | 38 | PASS 7.639s |
| `TestQuintTraceComparisonPartialLedger` | [partial/problem ledger](../artifacts/trace-comparison/trace-comparison-ae88eb2a0c/partial.json), [stdout](../artifacts/trace-comparison/trace-comparison-ae88eb2a0c/native-validation.txt) | 22 | PASS 22.960s |
| `TestQuintTraceComparisonOwnershipLedger` | [owner ledger](../artifacts/trace-comparison/trace-comparison-82a9feba5a/ownership.json), [stdout](../artifacts/trace-comparison/trace-comparison-82a9feba5a/native-validation.txt) | 20 | PASS 9.414s |

`trace_comparison_live_test.go` independently validates exact raw timestamp/duration strings, trace/span/parent IDs, reported span kinds, namespace-qualified attribute/resource maps, scope, physical row membership and full-query inclusive duration/status summaries. The main reference and current queries retain their distinct 6-second and 60-second windows. Their query widths do not normalize span-duration deltas or set the display axis: both row placements use the maximum observed page extent, derived from reported intervals. Exact card indexes, matching states, nanosecond titles, shared physical tracks and independently floored 0.0001% placement geometry bind the displayed comparison to those pages. Qualified field differences retain raw typed state/value metadata, distinguish present empty from missing, and keep identical keys in attribute/resource namespaces separate.

The main fixture verifies root inclusive duration 100→130ms and time outside observed direct children 50→75ms; the lookup's signed difference is -10ms, repeated prepare rows remain ambiguous, dispatch kinds do not pair, absent groups do not acquire zero durations, and the marker retains a real zero. The problem fixture withholds the outliving child's parent's residual difference while retaining independently known child measures. The partial query retains full count 126 and its independent aggregate sums while the compared page contains 100 rows, including 99 fanout rows. No aggregate sum is substituted for that supplied page.

The existing reference capture was created by an explicit retained setup request before browser reads; it is not a newly persisted comparison. The complete stored capture is **12,477 bytes**, raw SHA256 `c5d4a6ab3be045df0ed6338f171b3da8fc5127d0c2df5e06094ee5055ce16c0c`, receipt `a3fe17e9079d11802fe0b62847e1a5b86126e52d70e35df5bfc64b6aaec35b0d`. Native checks verify identical before/after bytes, the complete stored typed receipt digest, original question and seven-record membership, custody-after-source chronology and semantic saved/reopened equality. The stored representation remains the hash authority; browser-reserialized raw rows are not substituted for it.

The three qobs/Quint model pairs have **8 / 3 / 8 observed actions**. The main browser watch records six existing Explore source operations: search plus expansion/linked-log reads for each side. Pin, local comparison, pair-attribute inspection and capture reopen add none. The three partial/problem actions reach nine operations. The owner trace begins with six operations, retains the hidden comparison without letting its controls mutate it, requires explicit re-expansion after return (eight), holds a real next-page response (twelve), and rejects its acceptance after a natural environment-draft invalidation. Explicit fresh search plus expansion/linked logs recovers at fifteen. Native guards check the passive DOM states before replay: route-hidden retained controls may remain enabled in the DOM but are inert; pending/stale authority clears the comparison and disables pin/compare. Each model separately rejects a changed source counter and wrong action order.

Reproduce serially after browser/actor ownership is released (live tests skip when their artifact variable is absent):

```sh
cd /workspace/goo/verification
export PATH=/workspace/.toolchains/go/bin:$PATH GOPATH=/workspace/.go
export GOMODCACHE=/tmp/goo-module-cache GOCACHE=/workspace/.cache/go-build
export XDG_CACHE_HOME=/workspace/.cache GOTOOLCHAIN=local GOMAXPROCS=2
go test -run '^Test(HegelTraceComparison|TraceComparisonKnownness)' -v .
GOO_TRACE_COMPARISON_LEDGER=/workspace/goo/artifacts/trace-comparison/trace-comparison-618c4bebb6/ledger.json go test -run '^TestQuintTraceComparisonLiveLedger$' -v .
GOO_TRACE_COMPARISON_PARTIAL_LEDGER=/workspace/goo/artifacts/trace-comparison/trace-comparison-ae88eb2a0c/partial.json go test -run '^TestQuintTraceComparisonPartialLedger$' -v .
GOO_TRACE_COMPARISON_OWNERSHIP_LEDGER=/workspace/goo/artifacts/trace-comparison/trace-comparison-82a9feba5a/ownership.json go test -run '^TestQuintTraceComparisonOwnershipLedger$' -v .
```

The models replay these finite observed owner/source sequences; they do not prove all schedules, internal SQL request counts or telemetry completeness. Label alignment does not establish shared invocation identity, complete traces, CPU/self time or a critical path. Group duration sums may overlap. No endpoint or comparison persistence format is added.

### Trace-wide span-condition search (186)

`trace_search_oracle_test.go` interprets raw logical fields independently, builds an ID set for each condition and intersects those sets within the explicit environment and half-open fixed window. It derives exact matching-record counts and deterministic representative witnesses afterward, including namespace-qualified raw `fieldValues` and missing/null versus present-empty distinctions. It does not use `Match`, `ReferenceTraceSearch` or the SQL compiler as an expected-value oracle. One observed span may satisfy several independent conditions; repeated records count as records, while reported trace IDs are distinct. Parent filters belong only to the first seeded condition; added conditions may match other services.

The pure campaign passed **300 generated examples in 6.115s**: [actual stdout](../artifacts/trace-search-properties.txt). Ninety examples check full-population intersection, condition/record permutation, bounded prefixes and monotonic added matching records. Seventy numeric examples exercise ten operators each (700 operator scenarios) over exact int64/decimal64 strings, including invalid/empty/missing parsing and values beyond binary64 precision. Seventy actual-Node contextual requests validate through Go without parent mutation or filter leakage into added conditions. Seventy typed compiler compositions verify scope, map keys and string values stay in parameters. Fixed cases distinguish cross-trace false joins from allowed same-span matches, duplicate-record counts, and qualified missing-versus-empty witness ties. Stateless set/predicate metamorphisms are used here; actual owner state is checked separately below.

The [initial rejection](../artifacts/trace-search-properties-rejected-first.txt) and [isolated diagnostic](../artifacts/trace-search-diagnostic.txt) are retained: the test generator initially declared unsupported `Parse: canonical-integer`. The existing API's `canonical-decimal` profile also names base-10 integer parsing. Correcting that test declaration preserved raw values and expected arithmetic; no production change or relaxed membership assertion was needed. Temporary diagnostic source was removed.

Both final ordinary-OTLP native baselines passed on their first actual runs, with **80 guaranteed-changed rejecting controls**, including four corrupted traces rejected by Quint itself. Each control checks that serialized evidence changed before requiring rejection; no application or raw fixture changed to pass these gates.

| Check | Actual artifact | Rejected controls | Result |
| --- | --- | ---: | --- |
| `TestQuintTraceSearchLiveLedger` | [main ledger](../artifacts/trace-search/trace-search-fb788e547b/ledger.json), [stdout](../artifacts/trace-search/trace-search-fb788e547b/native-validation.txt) | 62 | PASS 8.396s |
| `TestQuintTraceSearchOwnershipLedger` | [owner ledger](../artifacts/trace-search/trace-search-84a5306a6a/ownership.json), [stdout](../artifacts/trace-search/trace-search-84a5306a6a/native-validation.txt) | 18 | PASS 7.905s |

`trace_search_live_test.go` independently derives membership, exact full totals, sorted bounded ID prefixes, per-condition matching-record counts, deterministic witness metadata and every qualified raw proof value from fixture records. Setup source probes prove **294 records / 20 trace IDs** actually exist: common environment over the broader window has **291 / 19**, and the other environment has **3 / 1**. The requested fixed common scope has **288 / 18** before predicate intersection. This proves the excluded environment/time controls are present; it does not conflate broad setup coverage with the requested question. Native checks validate the full grouped probe populations and retained raw prefixes.

The parent predicate matches 135 records while its inspection page contains 100. Trace search returns 15 matching reported IDs; an independent API request with limit 2 still reports full total 15 and `hasMore`, and a separate impossible second condition produces known `no_data`. The cross-service trace uses different representative spans; the same-span trace legitimately uses one span for both conditions. The repeated trace has 120 matching records for each condition, independent of the parent or trace inspection page. Its explicit continuation retains full trace count 241 across two actual pages of 100 records; the second-condition representative is absent from the first page and present in the second. The native oracle checks raw identities, timestamps, durations, statuses, kinds, maps and the separate full-query aggregates. It also validates the subsequent source-free trace-page comparison with the independent interval/delta oracle.

DOM checks bind displayed IDs, witness condition indexes/counts, exact timestamp/duration titles and typed qualified values to the actual source result. The original parent predicate is required in condition 1 with the selected service/operation seed; condition 2 remains independent. Trace continuations preserve the common environment and fixed bounds but open the selected trace across services, rather than treating representative witnesses as a trace page. No new capture or comparison receipt is created by this flow; the separate legacy custody regression is not presented as a newly saved trace-search result.

The two qobs/Quint models replay **10 / 8 observed actions**. Main browser effects reach 10 source operations: parent Explore, one trace-search Run, three explicit trace expansions with existing linked-log reads, and a later trace page with its linked-log read. Staging, witness disclosure, pinning and comparison add none. Two separately recorded API trace-search probes (bounded/empty) and setup readiness/presence reads are outside that browser counter. The owner model reaches five source operations, proves a closed editor cannot alter the next explicit request, and rejects closed/hidden retained actions. A real completed backend response is held, a visible condition edit supersedes it, and only a fresh Run publishes rows. Query cancellation is recorded as a control request, not another telemetry source read. Both models separately reject an unexpected source count and wrong action order.

Reproduce serially after browser/actor ownership is released (live tests skip without their explicit artifact variable):

```sh
cd /workspace/goo/verification
export PATH=/workspace/.toolchains/go/bin:$PATH GOPATH=/workspace/.go
export GOMODCACHE=/tmp/goo-module-cache GOCACHE=/workspace/.cache/go-build
export XDG_CACHE_HOME=/workspace/.cache GOTOOLCHAIN=local GOMAXPROCS=2
go test -run '^Test(HegelTraceSearch|TraceSearchSameSpan|TraceSearchQualifiedWitness)' -v .
GOO_TRACE_SEARCH_LEDGER=/workspace/goo/artifacts/trace-search/trace-search-fb788e547b/ledger.json go test -run '^TestQuintTraceSearchLiveLedger$' -v .
GOO_TRACE_SEARCH_OWNERSHIP_LEDGER=/workspace/goo/artifacts/trace-search/trace-search-84a5306a6a/ownership.json go test -run '^TestQuintTraceSearchOwnershipLedger$' -v .
```

These finite traces validate observed client source/owner discipline, not every schedule or internal SQL request count. Representative witnesses and distinct reported IDs do not establish unique invocations, distinct spans per condition, parent topology, ordering, causality, complete traces, complete ingestion or absence of late data. No live malformed/all-zero OTLP identity ingestion is claimed; identity exclusion is covered by generated logical records and separate backend checks.

## Incoming HTTP dashboard slice (C2a.1)

`TestHegelHTTPDashboardPopulationAndIsolation` uses 24 generated scope/literal
examples with exhaustive namespace, span-kind and method-presence combinations.
Its small independent predicate interpreter checks each actual HTTP/log widget
population. `TestHTTPDashboardNativePriorityAndCandidateLimits` checks exact
native priority, independent units/grain, mutable metadata immunity and explicit
empty selection; `TestHTTPDashboardFallbackAndUnknowns` covers six hint/key/signal
boundaries and invalid explicit choices. These focused pure checks passed in
0.036s (`artifacts/http-dashboard-properties.txt`). No generated lifecycle model
is needed for this pure planner.

The opt-in `TestHTTPDashboardObservedPopulations` independently derives matching
records from ordinary OTLP facts and actual returned typed questions. It checks
full counts/groups (including missing versus empty routes), duration sums,
recorded span status, page uniqueness and raw attribute/scope/time fidelity.
Against journey187's accepted `http-dashboard-13dc64d238/ledger.json`, all 19
applicable source responses passed in 0.055s; a guaranteed changed count was
rejected for every response. The adjacent `native-validation.txt` retains stdout.
Browser intent/stale-owner effects and native measurement semantics remain covered
by their respective journey/kernel checks; this test does not model schedules,
prove schema conformance or infer requests from span-record counts.

With the toolchain/cache environment above, reproduce after browser ownership is
released:

```sh
go test -run '^Test(HegelHTTPDashboard|HTTPDashboardFallback|HTTPDashboardNative)' -v .
GOO_HTTP_DASHBOARD_LEDGER=/workspace/goo/artifacts/http-server-dashboard/http-dashboard-13dc64d238/ledger.json go test -run '^TestHTTPDashboardObservedPopulations$' -v .
```

The live test skips unless its artifact variable is supplied. Artifact paths are
local acceptance receipts, not required repository inputs or CI fixtures.

## Legacy incoming RPC dashboard slice (C2a.2)

`TestHegelRPCDashboardRecordPopulation` uses 16 generated exhaustive grids across
service/resource namespace, reported kind, missing/empty/custom system and method
values. It reuses the independent predicate interpreter to check every actual
RPC/log record question without calling the production matcher. Six candidate
boundaries distinguish flat keys from positive hints and reject the newer
`rpc.system.name` alias/resource-key substitutions. Deterministic checks retain
HTTP automatic priority, explicit RPC intent and exact native millisecond/scope
identity under discovery permutation and changed record counts. The focused
campaign passed in 0.075s (`artifacts/rpc-dashboard-properties.txt`). The first
invocation lacked writable `XDG_CACHE_HOME`; its infrastructure diagnostic is
retained separately, with no semantic assertion failure.

`TestRPCDashboardObservedPopulations` is opt-in via `GOO_RPC_DASHBOARD_LEDGER` and
reuses the ordinary raw-fact/full-population oracle from HTTP. It checks the
actual returned questions, full groups/counts/status/durations, raw page identity
and scope, and rejects guaranteed changed counts. Actual journey188 `rpc-dashboard-8bcb4af8ed/ledger.json` passed in 0.091s: all
18 applicable responses, including the 120-record cross-system method population
and its actual trace continuation, passed with changed-count rejection. The
adjacent `native-validation.txt` retains stdout. An initial observer diagnostic
identified omitted trace/span identity fields in the shared raw-fact map; adding
those raw fields corrected the oracle without changing fixtures or application
semantics. The rejected log is retained as
`native-validation-missing-oracle-identity.txt`. The shared-oracle refactor also
passed accepted journey187's 19 responses plus the explicit 188 skip/compile gate
in 0.083s (`artifacts/rpc-dashboard-shared-oracle-regression.txt`). No new formal
lifecycle model or fixed campaign quota is introduced.

After browser ownership is released, use the environment above:

```sh
go test -run '^Test(HegelRPCDashboard|RPCDashboardCandidate|RPCDashboardNative)' -v .
GOO_RPC_DASHBOARD_LEDGER=/workspace/goo/artifacts/rpc-server-dashboard/rpc-dashboard-8bcb4af8ed/ledger.json go test -run '^TestRPCDashboardObservedPopulations$' -v .
```

## Current database client dashboard slice (C2b)

`TestHegelDBDashboardPopulation` uses 16 generated exhaustive service/resource
namespace, reported kind and missing/empty/custom current-system grids, with
legacy `db.system` supplied independently as an exclusion control. The shared
independent predicate interpreter checks all actual DB/log widget questions.
Four candidate boundaries distinguish positive hints, flat keys, resource-key
spoofs and legacy aliases. Deterministic checks cover optional dimension priority,
HTTP/RPC precedence, explicit DB choice, native seconds-only eligibility, exact
scope/grain and stable default ordering under descriptor permutation/count
changes. The focused campaign passed in 0.098s
(`artifacts/db-dashboard-properties.txt`); the actual-ledger test compiled and
skipped without its artifact variable.

`TestDBDashboardObservedPopulations` reuses the independent raw-record oracle via
`GOO_DB_DASHBOARD_LEDGER`. Actual journey189
`db-dashboard-00281d8421/ledger.json` passed on its first invocation in 0.145s:
25 full-population responses, including DB 137 versus mixed 189, literal SELECT
120, explicitly filtered 108 and actual trace continuation 1, matched the raw
facts. Each guaranteed changed count was rejected. The adjacent
`native-validation.txt` retains stdout; no observer correction, fixture or
application change was needed. No new model, mandatory generated case quota or
synthetic lifecycle replay is introduced for this pure-planner addition.

After browser ownership is released, use the toolchain/cache environment above:

```sh
go test -run '^Test(HegelDBDashboard|DBDashboardCandidates|DBDashboardNative)' -v .
GOO_DB_DASHBOARD_LEDGER=/workspace/goo/artifacts/db-client-dashboard/db-dashboard-00281d8421/ledger.json go test -run '^TestDBDashboardObservedPopulations$' -v .
```

## Messaging role dashboard slices (C2b.2)

`TestHegelMessagingDashboardRolePopulations` uses 12 generated exhaustive grids
for both roles across service/resource namespace, reported kind and missing/empty/
custom systems. The shared independent predicate interpreter checks every actual
role/log question. Focused deterministic checks cover four hint-role combinations,
resource-key and missing-system refusals, literal dimension priority, all family
precedence, explicit Producer intent, native processing seconds-only eligibility,
exact scope/grain and stable ordering under permutation/record-count changes.
The first campaign passed in 0.145s
(`artifacts/messaging-dashboard-properties.txt`); the actual-ledger entrypoint
compiled and skipped without its artifact variable.

`TestMessagingDashboardObservedPopulations` uses
`GOO_MESSAGING_DASHBOARD_LEDGER` with the shared independent ordinary raw-fact
oracle. Actual journey190
`messaging-dashboard-bc0f633c21/ledger.json` passed on its first invocation in
0.225s: 27 responses matched full raw populations/groups/status/durations and
raw page scope/time/attributes/identities, including consumer 137, producer 120,
mixed 309, destination 120, explicit filtered 108 and trace continuation 1.
A guaranteed changed count was rejected for each response (27 controls). The
adjacent `native-validation.txt` retains stdout. No observer correction or
application/fixture change was needed. This pure-planner extension introduces no
new formal lifecycle model or mandatory evidence quota.

After browser ownership is released, use the toolchain/cache environment above:

```sh
go test -run '^Test(HegelMessagingDashboard|MessagingDashboardCandidate|MessagingDashboardNative)' -v .
GOO_MESSAGING_DASHBOARD_LEDGER=/workspace/goo/artifacts/messaging-dashboard/messaging-dashboard-bc0f633c21/ledger.json go test -run '^TestMessagingDashboardObservedPopulations$' -v .
```


## Generic startup and optional capabilities (C1)

No additional Hegel campaign or lifecycle model was added: startup flags and
capability states form a small finite contract already checked by
`TestGenericStartupWithoutSampleFiles`,
`TestStartupProfilesFailClosedExplicitConfiguration`,
`TestGenericExplicitOperationPackageRemainsAvailable` and
`TestRuntimeCapabilitiesHTTPWireFixtures` in `cmd/goo`, plus
`tests/test_server_startup.py`. These distinguish absent optional configuration,
invalid explicit input, unavailable family responses and telemetry failures.
They do not certify source connectivity or a production deployment.

Actual [journey191](../journeys/191-generic-startup-storyboard.md) uses isolated Go
and Python processes with no sample grammar/configuration/definitions. Accepted
main `artifacts/generic-startup/generic-python-e570bbe8e2/ledger.json` passed in
20s. Its asset-only `runtime.json` and read-only `file-audit.json` match 132 asset
hashes, the frozen binary and the complete capture store, confirm cleanup, and
compare the saved/reopened pages. Complete capture SHA256:
`5a7cccde32af802e66062fec59148f21012dbadadfd9bd27efb12f73bb369844`.
The audit ran no telemetry queries, build or native campaign.

The actor at `generic-python-38477cf34c/bombadil/acceptance-summary.json` passed
30.9s (six phases, 465 snapshots, eight source operations and one plan). The main's
`offline/offline.json` passed 2s against an actually unavailable localhost source:
valid discovery 502, optional-family 503, capability 200 and immutable retained
capture GET. The existing lab regression passed 6s. Artifact durations describe
individual bounded checks, not a universal performance budget.

The first two main attempts found real defects: automatic local tail startup and
a disabled example-catalog request. `artifacts/generic-startup/main-first.log`
and `main-second.log` remain rejected diagnostics. The accepted third run retained
the strict source-free and disabled-example assertions; this was not first-pass
acceptance. The Python-tagged OTLP fixtures are generated ordinary telemetry,
not evidence of executing a separately instrumented Python application.

Reproduce only with the lab source/collector available and the browser slot free:

```sh
# From repository root, using its supported Go toolchain:
go test ./cmd/goo -run 'Test(GenericStartup|StartupProfiles|GenericExplicitOperation|RuntimeCapabilitiesHTTP)'
python3 -m unittest discover -s tests -p test_server_startup.py -v
go build -o /tmp/goo-generic-191 ./cmd/goo
GOO_GENERIC_BINARY=/tmp/goo-generic-191 npx playwright test journeys/generic-startup.spec.js
GOO_GENERIC_BINARY=/tmp/goo-generic-191 GOO_GENERIC_BOMBADIL=1 npx playwright test journeys/generic-startup-bombadil.spec.js
GOO_GENERIC_BINARY=/tmp/goo-generic-191 GOO_GENERIC_LEDGER=/absolute/path/to/ledger.json npx playwright test journeys/generic-startup-offline.spec.js
```

## Native interval to record context (C3)

`TestHegelNativeRecordContextExactMembership` checks 24 generated nanosecond
intervals above 2^53 across counter/histogram parents, both record signals and
missing/empty/named resource namespaces. Independent `big.Int` geometry and raw
fact membership validate millisecond enclosure plus exact half-open membership,
other-instance exclusion, immutable inputs and the strict shared-field whitelist.
`TestNativeRecordContextRefusalsAndPoints` covers canonical bounds, window limits,
invalid signal/identity, pinned-stream replacement and pure gauge point versus
lookaround semantics. The first focused campaign passed in 0.037s
(`artifacts/native-record-context-properties.txt`). No production evaluator is the
expected membership oracle.

Actual journey192 passed bounded native acceptance in 6.878s:

- `TestQuintNativeRecordContextObserved`: 6.85s, accepted
  `artifacts/native-record-context/native-context-a57c48baf4/ledger.json`;
  six semantic and two finite-model controls rejected.
- `TestNativeRecordContextCasesAndOwnership`: 0.02s, accepted
  `native-context-1a693076d7/cases.json` and
  `native-context-1480119d7a/ownership.json`; four changed case counts rejected.

The main checks exact115 raw records, broader trace4/linkedlogs4, integer
boundaries, page identity/scope/time/attributes and retained parent evidence.
Selection resolves the actually displayed Raw record against the original exact
stream set. A rejected initial observer assumed only one stream; all source and
return guards were already true. The first and isolated diagnostic logs are
retained beside final `native-validation.txt`; no fixture/application change was
made to satisfy it.

The existing `population_drilldown` model replays ten steps derived from nine
observed UI events: stage/back/history and five actual source operations, including
two reads in trace expansion. It validates this observed depth/counter protocol;
independent raw-fact checks, not the model, validate interval arithmetic and
population membership. Its two changed counter/order controls reject. The older
fixed-phase `native_navigation` model was not reused. No new model framework or
case quota was introduced.

The four actual scenarios cover histogram empty/missing namespace, a flagged
unknown native interval and an empty record interval. Held-response ownership
checks distinguish two telemetry reads from one cancellation control POST; Return
and stale-response rejection add no source read. The browser main initially had
an obsolete Expand-button selector and passed after a harness-only correction.
The accepted actor (25.8s, eight phases, 418 snapshots, two reads) and separate
3.6s native-entry frame (one fresh read, source-free selection) retain their own
receipts. Child record filters persist when shared/saved; tab-local native origin
is not a durable native citation.

With the toolchain/cache environment above and browser ownership released:

```sh
go test -run '^Test(HegelNativeRecordContext|NativeRecordContextRefusals)' -v .
GOO_NATIVE_RECORD_CONTEXT_LEDGER=/workspace/goo/artifacts/native-record-context/native-context-a57c48baf4/ledger.json \
GOO_NATIVE_RECORD_CONTEXT_CASES=/workspace/goo/artifacts/native-record-context/native-context-1a693076d7/cases.json \
GOO_NATIVE_RECORD_CONTEXT_OWNERSHIP=/workspace/goo/artifacts/native-record-context/native-context-1480119d7a/ownership.json \
go test -run '^Test(QuintNativeRecordContextObserved|NativeRecordContextCasesAndOwnership)$' -v .
```

## Counted-values source projection (C4)

`TestHegelCountedValuesReferenceAndSourceBoundary` uses 24 generated raw datasets
with independent canonical int64 filtering and missing/empty/literal partitions,
for both record and resource dimensions. An in-memory HTTP RoundTripper supplies
those aggregates to the real source decoder, checking exactly two bounded source
requests, detached question identity, count/group conservation, raw-read bases and
read-clock ordering. Deliberate count disagreement remains
`changed_between_reads` with diagnostic groups. Eight malformed response cases
and caller mutation after the first read exercise refusal and detachment.

The focused gate passed in 0.031s (`artifacts/counted-values-properties.txt`).
The first attempt was blocked by socket sandboxing; replacing the fake listener
with injected in-memory transport avoids network permissions. A second diagnostic
corrected the test's dual numeric/untyped field declaration to the existing
Numeric-only predicate DSL. Both diagnostics are retained; no application source
was changed to satisfy the tests. This is source wire/decoder/reference-boundary
coverage, not SQL execution parity. Actual journey193 supplies the real
ClickHouse population evidence described below.

`TestCountedValuesObserved` passed the accepted actual
`artifacts/counted-values-projection/counted-projection-ab82d8e588/ledger.json`
on its first invocation in 0.177s (test body 0.13s). An independent raw-fixture
predicate/numeric oracle derives large143 and small5 complete group partitions,
missing versus empty values, original full143/page100 and explicit missing1 row
membership/attributes/time. It verifies exact parent projection, question binding,
read receipt structure/clocks and the held-response stale-publication receipt.
Eight serialized, guaranteed changed controls reject wrong total/group counts,
missing-to-empty collapse, invalid receipt, wrong binding, a rounded >2^53
threshold, changed-read state and stale publication. Stdout is retained at
`artifacts/counted-values-projection/native-validation.txt`.

The observed page request sequence has five telemetry API POSTs: three full
Explore and two counted-values requests. One query-cancellation POST is a control,
not a read. The small-population direct API request and setup readiness probes are
outside that page journal. This is exact-scope/raw-membership and bounded observed
owner verification, not a claim to observe every internal source SQL statement or
prove all race schedules. The accepted browser main passed 21.7s and actor passed
31.6s (seven phases, 511 snapshots, three source operations with one counted lookup).

No new generic model is added. The old single-filter-editor ledger is a one-step
staging check, not a suitable execution/cancellation lifecycle proof for this
journal. Existing broad capture tests retain legacy wire/hash invariants.

Using the toolchain/cache environment above after browser ownership is released:

```sh
go test -run '^Test(HegelCountedValues|CountedValuesMalformed)' -v .
GOO_COUNTED_VALUES_LEDGER=/workspace/goo/artifacts/counted-values-projection/counted-projection-ab82d8e588/ledger.json go test -run '^TestCountedValuesObserved$' -v .
```

## Service record-aggregate projection (C4 second caller)

`TestHegelRecordAggregatesLegacyProjectionParity` uses 18 generated raw datasets
with null/empty/value groups, durations above 2^53 and all recorded status classes.
Independent integer summaries/order statistics feed the real old/new source
decoders through socket-free in-memory transport. Valid aggregate projections
match while primary reads fall 5→3 and dimension reads 4→2; receipt presence and the
absence of rows/fields/plan/token are checked. Group/series duration disagreement
retains changed-read diagnostics without quantile merging. The focused campaign
passed in 0.088s (`artifacts/record-aggregates-properties.txt`). This is decoder/source
boundary parity, not SQL execution or capture-byte equivalence proof; existing
legacy fixtures and broad capture tests retain their own contract checks.

The shared 187–190 observed verifier now branches explicitly on
`goo/record-aggregates/v1`, validating complete groups/status/duration/order
statistics/time series against raw span facts and separately supplied log facts.
Full supporting/drilldown Explore results retain raw-page guards; no synthetic
rows or weakened legacy DTO acceptance are introduced. The final shared-validator regression passed in 0.103s: accepted journey187
now checks 22 full span responses, including three supporting metadata pages;
the new projection entrypoint compiled in that pre-browser gate. Completed
journey194 acceptance is recorded below.
`artifacts/record-aggregates-legacy-validator.txt` retains stdout. This is an
archived-187 validator regression, not a fresh replay of every 187–190 browser
journey after their transport expectations changed.

Actual 194 native acceptance passed: main and owner together 1.008s (main 0.77s,
owner 0.19s), then the owner-only explicit original-HTTP equality guard passed
0.218s (body 0.16s). The final log is
`artifacts/service-dashboard-projection/native-validation.txt`. Main
`service-projection-b7b0685a04/ledger.json` covers raw 137 spans, 155 independent
logs (ERROR 23/INFO 132), four route groups, exact per-group/global order statistics,
zero-filled time buckets and per-read receipts. Full supporting witness and
explicit drilldown pages keep raw identity/attributes/time guards. The full
137-row stored capture (100-row public page) validates its content-addressed ID,
unchanged 138964 bytes and SHA256
`9837ae1af29939e979f715421ac830077674ae05b4ee551bcbd3d7ba011256c2`.
Eight guaranteed changed main controls reject count, group quantile, series,
scope, receipt, inspection-field leakage, missing full rows and a hidden return read.

Owner `service-projection-fbc939b42b/ownership.json` retains the actual complete
All-spans 198 DTO and its actual pure-plan receipt with original service/scope;
fresh HTTP recovery must equal the original exact question. Four changed owner
controls reject held count/binding, stale visibility and a fresh receipt error.
An initial observer incorrectly bound the held read to the original HTTP 137 plan;
`native-validation-original-profile-diagnostic.txt` preserves that rejected
assumption. Correcting its plan binding changed no fixture or application source.

The accepted browser main 19.9s/owner 8.0s and actor 31.3s (nine phases, 462 snapshots,
11 source API operations) remain separate from native checks. Initial harness
failures involved unsupported capture browser-history navigation and a collector
waiting on canceled bodies. The accepted collector binds partial-body diagnostics
to actual request-failure/cancellation metadata and preserves true header status;
it supplies no positive substitute data. Header 202 cancellation receipts with
`bodyObserved:false` are controls, not telemetry bodies or upstream-completion
proof. Complete held DTOs remain strictly validated. Fixed-question Back is
source-free; capture return is explicit Services navigation, not a fabricated
history edge. No new formal model is required for this projection adoption.

Using the toolchain/cache environment above after browser ownership is released:

```sh
go test -run '^Test(HegelRecordAggregates|RecordAggregatesChanged)' -v .
GOO_SERVICE_AGGREGATES_LEDGER=/workspace/goo/artifacts/service-dashboard-projection/service-projection-b7b0685a04/ledger.json \
GOO_SERVICE_AGGREGATES_OWNERSHIP=/workspace/goo/artifacts/service-dashboard-projection/service-projection-fbc939b42b/ownership.json \
go test -run '^TestServiceRecordAggregates(Observed|Ownership)$' -v .
```

`TestHegelStockObservations` checks signed fractional cumulative stocks and epoch preservation under descending values, reordered arrival and duplicate replay. It is an in-memory prerequisite, not source/dashboard acceptance; see [contract](../docs/CUMULATIVE_STOCKS.md).

## Stock measurement integration (C2c)

The existing `TestHegelStockObservations` remains the kernel property: decreases,
accumulation epochs, arrival permutation and identical replay are already covered.
The integration adds a typed native sum path and `result.stocks`; it does not
change float64 observations into exact-integer values. Source/observed checks
focus on raw exporter values, epochs, stream identity, source/replay mapping
and full capture bytes. Actual journey195 acceptance is recorded below; no new lifecycle model or
redundant kernel campaign is claimed.

`TestHegelStockAdapterIdentityAndEpochs` passed on its first invocation in 0.141s
(`artifacts/stock-integration-properties.txt`). Twelve generated signed-fraction
shifts cross six distinct namespace/instance streams. Independent physical input
facts check every timestamp, value and accumulation epoch, including decreases
and epoch transitions; valid serialized replay succeeds and an edited epoch is
refused. This tests public adapter/replay integration without calling the stock
kernel as the expected oracle. The pre-existing kernel property was not rerun.
`TestStockIntegrationObserved` passed on its first invocation in 0.037s (body 0.02s)
against `artifacts/cumulative-stocks/cumulative-stock-c553c6dc4d/ledger.json`.
Independent raw-fact grouping validates eleven physical reports/seven exact streams,
values, accumulation epochs, missing/conflicting observations and freshness. It
checks complete raw source rows as a multiset, not just the derived display,
then verifies saved/reopened payloads and the complete immutable capture/content ID.
Six changed controls reject value, epoch, stream identity, state, missing source
row and altered reopen data. No source call, production stock evaluator oracle or
new formal model is used. Stdout: `artifacts/cumulative-stocks/native-validation.txt`.

The accepted capture is 12964 bytes, SHA256
`599056e688d0ed0627049978d9d89d8f09191359ad4b13f0faee191330cbd37b`;
its before/after sidecars match. Browser main 9.5s and actor 30.3s (six phases,
one explicit read) retain separate receipts. The supplemental pure dashboard-plan
probe initially mismatched namespace with discovered definition and correctly
refused 400; binding the actual discovery scope produced 200 without application
changes. Signed fractional samples and generic labels are engine probes, not
physical connection-count or semantic-convention conformance claims. Inherited
mobile stream-card density remains a presentation limitation.

With the toolchain/cache environment above, after browser ownership is released:

```sh
go test -run '^TestHegelStockAdapterIdentityAndEpochs$' -v .
GOO_STOCK_INTEGRATION_LEDGER=/workspace/goo/artifacts/cumulative-stocks/cumulative-stock-c553c6dc4d/ledger.json go test -run '^TestStockIntegrationObserved$' -v .
```

## Automatic pool stock candidate and domain (C2c)

`TestHegelPoolSameRowWitnessAndDetachedDomain` checks 12 generated identity/label
cases across missing/empty/custom state combinations and split versus same-row
witnesses. It verifies detached opted definitions and equality of selection hashes
with executed domain definitions. The first focused gate passed in 0.034s
(`artifacts/pool-integration-properties.txt`). Finite domain cases cover zero,
2^53−1, negative/fractional/2^53 refusals, missing-flag exemption and valid replay.
The existing stock kernel campaign was not repeated. Critical raw-decimal rounding,
scientific-integer and hexadecimal cases passed a separate bounded gate in 0.012s
(`artifacts/pool-domain-exact-boundaries.txt`).

`TestPoolIntegrationObserved` passed on its first invocation in 0.362s (body 0.32s)
against `artifacts/pool-connections/named-pools-7d8247745c/ledger.json`.
Independent physical-row and timestamp grouping validates 13 reports/ten streams,
exact source identities, epochs, domain-preserving questions, stale/missing/conflict
semantics and complete native/capture results. The passive UI model is checked
against the full stream identity except state: five groups/two ineligible streams,
per-state latest values and DOM side counts, including worker-B idle 0 versus
unavailable values and the literal custom state. It also checks actual generic
signed-stock/domain 502 and bounded negative-metadata receipts. Six changed controls
reject dropped domain, changed capture question, dropped ineligible streams,
instance merge, unknown-to-zero conversion and a changed reopen receipt.
Stdout: `artifacts/pool-connections/native-validation.txt`.

The full opted capture retains 16904 bytes and SHA256
`e659f1ddbc9da4dad4e441e88b136b920849873e336765b7ae9219b454ae6b0e`,
with equal before/after bytes, content-addressed ID and public receipt metadata.
The accepted main 23.9s followed an initial 11.9s harness rejection: the supplied
26th-stream negative metadata control exceeded the existing 16 KiB endpoint budget.
Compact control preflight and the complete corrected main preserve admission and
raw identities; no application source changed. The actor 30.6s/eight phases/478
snapshots uses a separately ingested ordinary fixture, not journey195 reuse.
No new lifecycle model, source calls or stock-kernel campaign are introduced.

With the toolchain/cache environment above after browser ownership is released:

```sh
go test -run '^Test(HegelPoolSameRow|PoolDomainRaw)' -v .
GOO_POOL_INTEGRATION_LEDGER=/workspace/goo/artifacts/pool-connections/named-pools-7d8247745c/ledger.json go test -run '^TestPoolIntegrationObserved$' -v .
```

### Independent pool signals (journey197)

`TestHegelPoolSignalsIdentityAndScope` and `TestPoolSignalsPreviewAndPin` passed in0.068s (`artifacts/pool-signals-properties.txt`). Twelve generated labels exercise ten identity mismatches each, exact ms/ns bounds, detached outputs, capacity-only domain and executed-question hash; deterministic checks cover name-independent deduplication, instrument order, preview indices24/25, pinned-parent refusal and invalid omission counters. These are focused planner checks, not another stock/histogram kernel campaign.

The actual main ledger is `artifacts/pool-signals/pool-signals-64f0827254/ledger.json`; ownership is `pool-signals-a40b948f32/ownership.json`. Main passed14.4s and ownership4.5s. The separately ingested actor fixture `pool-signals-16eac4ec83/bombadil/acceptance-summary.json` passed31.0s with nine phases,405 snapshots and ten observed source requests. Pure pool-planning POSTs are counted separately from telemetry and legacy planning calls.

The corrected combined actual gate passed in0.373s (main body0.27s, ownership0.09s), with eight changed controls rejected; stdout is `artifacts/pool-signals/native-validation.txt`. The first ownership run passed while the first main run rejected the incomplete observer selector.

`TestPoolSignalsObserved` independently selects full raw resource/instrument identities, checks capacity epochs and actual zero, wait buckets and the exact P95 enclosing bucket, original windows, explicit-read/local-action discipline, saved raw measurements and complete unchanged capture bytes/content IDs. `TestPoolSignalsOwnershipObserved` checks the real held positive planner response could not repopulate options or add reads after leaving. Five main and three ownership serialized changed controls exercise scope, raw value, domain, hidden source read, reopened payload and owner mutations. Existing native ownership is reused; no additional Quint model or arbitrary-schedule claim is made. The initial observer rejection is retained: expected raw membership initially omitted the deliberate resource-extra control; the oracle now reconstructs the complete resource and scope/version before selection, with no fixture or application change.

Run only the bounded actual gate with the toolchain/cache environment described above:

```sh
GOO_POOL_SIGNALS_LEDGER=/workspace/goo/artifacts/pool-signals/pool-signals-64f0827254/ledger.json \
GOO_POOL_SIGNALS_OWNER_LEDGER=/workspace/goo/artifacts/pool-signals/pool-signals-a40b948f32/ownership.json \
go test -run '^TestPoolSignals(Observed|OwnershipObserved)$' -v .
```

## Gotogether consumer pilot

The [isolated gotogether pilot](../docs/GOTOGETHER_PILOT.md) exercised pinned
external onboarding and shadowed one existing capture workflow. Existing quintgo
imports and dependencies remain authoritative and unchanged. The experiment
found a reproducible malformed-log parser defect; its expected-failing regression
and ready-to-file issue are retained as text evidence, not added to normal CI.
No gotogether runtime, skill install or Hegel upgrade was applied to this project.

The [gotogether follow-on pilot](../docs/GOTOGETHER_FOLLOWUP.md) verifies the
reported parser fix at pinned `65093ec` and tests a build-overlay cutoff mutant
against the actual lifecycle preparer. Six faithful schedules pass; qhegel
shrinks the mutant to two necessary actions within its duplicate-noise generator.
Production and existing verification module dependencies remain unchanged.

The [current gotogether review](../docs/GOTOGETHER_CURRENT_REVIEW.md) checks
`771dcce` against the latest upstream adapter/differential/compiled-model tests.
The [implemented shadow pilot](../docs/GOTOGETHER_ACQUISITION_PILOT.md) now uses
its own pinned `verification/gotogether` module; normal Hegel/quintgo dependencies
remain unchanged. Quint is upgraded to 0.33.1. Run `npm run test:gotogether-controls`
for the CI controls and, with a compiled generic binary and the existing telemetry
lab, `GOO_GENERIC_BINARY=/absolute/path/to/goo npm run test:gotogether-shadow`.
The existing native gate remains authoritative; the shadow is a separate check.
The [current #220 migration](../docs/GOTOGETHER_220_FOLLOWUP.md) pins `40b7a6c`,
uses native settlement, gzip compiled models, doctor and checked matrices, and
exercises tool-free model claims with explicit unavailable-replay diagnostics.

### Compact pool view (journey198)

`verification/pool_view_test.go` adds an independent reduced-rational oracle over actual raw adapter inputs. Twelve generated used/maximum pairs cross six clock/epoch/missing-value modes; zero epochs withhold the ratio even when both equal0. Independent identity mismatches refuse composition, clocks/bases remain separate and outputs cannot mutate caller evidence. This focused gate passed0.103s (`artifacts/pool-view-properties.txt`). A separate guaranteed table covers0/0,0/1,1/1,used>maximum and exact integers up to2^53−1; it passed0.017s (`artifacts/pool-view-boundaries.txt`). No old kernel or gotogether campaign was rerun.

Actual main `artifacts/pool-view/pool-view-cb9c0ef820/ledger.json` passed21.1s; ownership `pool-view-79f71bfe7e/ownership.json` passed12.0s. The separately ingested actor fixture passed31.5s across eleven phases/285 snapshots, with eleven source requests, one pool planner and one pure view call. Main page observations record fourteen source calls, two pure pool planners and two pure compositions; six direct boundary API reads/compositions are outside that page counter. The real-source cases include aligned3/10, zero capacity, different observation time, different epoch, stale used, conflicting used and used above capacity. Epoch0 remains a property-only case.

`TestPoolViewObserved` and `TestPoolViewOwnershipObserved` passed0.549s combined (main0.37s, ownership0.17s); eight main and four owner serialized changed controls were rejected. The gate independently checks complete raw count populations, selected optional identity/membership, stock samples/epochs/zero/staleness, wait buckets and P95 range, full state membership, exact reduced ratio, read clocks/bases and explicit-read versus cached/local/pure-call effects. Individual capture retains the original exact question and raw evidence:6626 bytes, SHA256 `ff1b9cbdbf55f18974c496d6d25874add639450954a05878c448bc11540c1ae3`, unchanged complete bytes and content-addressed receipt. This is not a paired-view capture or transaction proof.

The first main observer run rejected a comparator that incorrectly required count and capacity metric name/unit to match. The corrected cross-signal relation compares full shared resource/resource-schema/scope/version/schema/attributes while each individual raw source still must match its own exact metric/unit. The original rejection is retained in `artifacts/pool-view/native-validation.initial-observer.txt`; application and fixture were unchanged. The first ownership run passed. The final log is `artifacts/pool-view/native-validation.txt`.

The three real held-response cases cover close, deliberate retained selection event and leave: each actual related-source read completes without a pure composition, published view or extra source call after invalidation. This preserves the existing native read-owner algebra; direct observed checks are used without adding a redundant Quint model. Neither arbitrary concurrent schedules nor durable compact-view custody is claimed.

With the toolchain/cache environment above, run only the actual bounded gate:

```sh
GOO_POOL_VIEW_LEDGER=/workspace/goo/artifacts/pool-view/pool-view-cb9c0ef820/ledger.json \
GOO_POOL_VIEW_OWNER_LEDGER=/workspace/goo/artifacts/pool-view/pool-view-79f71bfe7e/ownership.json \
go test -run '^TestPoolView(Observed|OwnershipObserved)$' -v .
```

### Explicit host resources (journey199)

`TestHegelHostAuthorityAndRawIdentity` generates ten host IDs and crosses gauge/stock with missing, present-empty and named service identities. Seven raw identity/window edits per combination must refuse, while valid results preserve exact raw maps and caller bytes. `TestHostAuthorityDoesNotRelaxServiceOrCounter` checks legacy service kernels, unsupported host counter/histogram authority and omitted resource wire compatibility. This focused gate passed0.269s (`artifacts/host-resource-properties.txt`). A separate guaranteed zero/stale/missing/conflicting-latest table for both host kernels passed0.008s (`artifacts/host-resource-boundaries.txt`). No broad or counter-kernel campaign was repeated.

Actual main `artifacts/hosts/host-observed-fbac46c3b3/ledger.json` passed11.9s; ownership `host-observed-e69e4254ba/ownership.json` passed4.5s. Inventory retained sixteen physical metadata observations as eight exact full-resource/resource-schema identities. Default activation performed three logical source requests: one inventory and two independent native measurements. Matching-resource Logs and Spans each returned the actual application record with a real service name; absence of a service key in the metric parent did not become an absence predicate. The separate actor `host-observed-fa0ffde660/bombadil/acceptance-summary.json` passed30.6s, eight phases/400 snapshots, four source requests and one pure host planner. A later bounded CSS display replay is separate evidence, not a semantic main/actor rerun.

`TestHostResourceObserved` and `TestHostResourceOwnershipObserved` passed0.225s combined (main0.18s, owner0.03s), rejecting ten main and three owner serialized changed controls. The independent oracle derives full inventory membership from raw points, validates exact explicit host authority and source selection, all CPU/memory raw samples and epoch/value preservation, exact positive parent resource predicates for record context, returned raw resource/service fields, observed source-free staging/retained Back/reopen and actual network-bound clocks/bases. Complete individual capture bytes remained unchanged:5618 bytes, SHA256 `cea836acf2036872bb751cda541614c22b58faa0307a2bfeab0cf1d2a10fd668`, original content-addressed ID and exact question. It does not hash the public page as if it were the full store.

Initial main observer diagnostics are retained under `artifacts/hosts/`: the first raw checker assumed a single selected observation and rejected the real memory4096→2048 sequence across two epochs; it now verifies every matched raw sample. A subsequent journal check used byte equality on JSON RawMessage rows whose indentation differed across otherwise identical ledger branches; only that DTO binding now uses canonical complete JSON equality. Source field/value comparisons remain strict and capture custody remains byte-exact. The first ownership run passed. No application or fixture changed to satisfy the oracle. Final stdout is `artifacts/hosts/native-validation.txt`.

No additional Quint model is introduced: explicit discovery, pure planning, native read, staged record context, individual capture and stale-owner rejection reuse the established ownership algebra. The new authority boundary is covered by generated raw checks and actual journals. This does not claim arbitrary concurrent schedules, whole-host health, a complete host inventory or cross-resource identity equivalence.

Run the bounded actual gate using the toolchain/cache environment above:

```sh
GOO_HOST_RESOURCE_LEDGER=/workspace/goo/artifacts/hosts/host-observed-fbac46c3b3/ledger.json \
GOO_HOST_RESOURCE_OWNER_LEDGER=/workspace/goo/artifacts/hosts/host-observed-e69e4254ba/ownership.json \
go test -run '^TestHostResource(Observed|OwnershipObserved)$' -v .
```


A final host-authoring regression separately checks omitted/null/empty services
and dimensionless exact-stream attributes. `Read` canonicalizes fresh host YAML
before hashing; direct JSON question/capture shapes remain unchanged. Unit
round-trip/hash tests pass in 0.029s and actual publish/duplicate/fresh catalog
checks in 0.134s, including all nine collection combinations and the unchanged
service YAML storage fixture. Host sharing/recovery shape-immutability checks
pass in 0.74s. No semantic/browser/actor campaign is repeated for this authoring
boundary; the updated binary and two modules have actual hash/MIME checks, the
original pure plan is unchanged and the original capture SHA is rechecked.

### Exact Go runtime stocks (journey200)

`TestHegelGoRuntimeExactPopulationAndDefaults` varies twelve reported process identities and independently checks positive same-stream candidates, duplicate/custom-component separation, a same-process memory+goal default pair, explicit goroutine selection, order invariance and detached executed definitions. `TestGoRuntimeAdmissionAndPreviewBoundaries` rejects wrong gauge/unit/schema/delta/monotonic/service-instance/host authority and checks first25 and omission-overflow boundaries. These focused tests passed0.041s (`artifacts/go-runtime-properties.txt`). The separate complete planner check guarantees stack/other/custom/missing memory types remain independent candidates, exact executed hashes/windows, two defaults and caller custody; it passed0.136s (`artifacts/go-runtime-dashboard-boundaries.txt`). No kernel campaign was repeated.

Actual main `artifacts/runtime-observations/runtime-observed-220f90ed2a/ledger.json` passed17.3s; ownership `runtime-observed-99f75b3052/ownership.json` passed5.2s. These are generated ordinary OTLP reports, not telemetry claimed to come from a running instrumented Go application. The default observations were one memory component (other16384By) and a GC heap goal262144By from worker-a; explicit goroutine-only Apply returned7. Initial source count was8, native Run9, fresh individual capture10, and goroutine Apply12: that last action reread one record aggregate and exactly one native measurement. Pure planning, selection, retained Back and frozen reopen are distinguished from source reads.

The independent raw-ledger gate checks exact service/instance/full resource/resource-schema/scope/version/schema/attributes, selected raw row membership and all reported values/epochs, opted integer domain, default memory/goal versus explicit goroutine, network-bound clocks/bases and actual request/event source effects. Complete individual capture remained6132 byte-identical bytes, SHA256 `860494a978114b26c7e75e4c79be8169974ebcfa0e65aacf004ccb9cde8a8771`, with its original question/content-addressed receipt. Nine main and four owner serialized changed controls target instance/component/schema/raw rows/basis/read clock/local read/goroutine unit/capture and stale publication. No new Quint model is introduced for the unchanged explicit native read/planner/retained-owner algebra.

The final observed gate passed0.329s (main0.25s, ownership0.06s), with all thirteen controls rejected; log `artifacts/runtime-observations/native-validation.txt`. The initial0.477s pass is retained separately. A bounded final rerun verified the subsequently added raw request-journal crosscheck; no properties, application or fixture were repeated/changed to obtain acceptance. There were no native observer failures.

The separate actor passed32.0s across eight phases/284 snapshots, final source9 from baseline8. Its bounded schedules and the offline gate do not prove runtime leak diagnosis, GC pause/activity inference, complete heap totals or arbitrary scheduling. Epoch changes remain stock observations, never counter rates or merged process values.

Run only the bounded actual gate with the toolchain/cache environment above:

```sh
GOO_GO_RUNTIME_LEDGER=/workspace/goo/artifacts/runtime-observations/runtime-observed-220f90ed2a/ledger.json \
GOO_GO_RUNTIME_OWNER_LEDGER=/workspace/goo/artifacts/runtime-observations/runtime-observed-99f75b3052/ownership.json \
go test -run '^TestGoRuntime(Observed|OwnershipObserved)$' -v .
```

### Kubernetes resource observations (journey201)

`TestHegelPodResourceVariantsAndFamilyCounts` derives source groups from ten generated raw fact sets, each crossing three pod-UID presence variants and five source families. An independent raw-fact oracle checks full identity/schema availability, counts and min/max clocks, UID actionability, single-read behavior, arrival/read-clock-independent basis and caller facts. `TestPodDiscoveryBudgetsAndWholeRefusal` covers100 returned variants versus101 observed, the1001 source-group sentinel, duplicate groups and malformed schema/count/clock/family/environment/label limits. These passed0.049s (`artifacts/pod-discovery-properties.txt`). A separate test proves an omitted variant's count changes basis while leaving the visible100 identical, and rejects an identity over16KiB despite valid individual labels; it passed0.027s (`artifacts/pod-discovery-basis-boundaries.txt`). Transport is injected and grouped; real ClickHouse SQL parity is a separate backend gate, not claimed by this fake transport.

Actual main `artifacts/kubernetes/pod-observed-c31414e48a/ledger.json` passed12.4s, discovery owner `pod-observed-930153d43f/ownership.json` passed5.8s and Services suspension/recovery `runtime-observed-d0f8f65630/services-ownership.json` passed10.2s. The ordinary generated OTLP source contained eighteen raw variants, twenty-two family groups and twenty-four physical rows. Trace unknown schema (`null`) and reported empty schema remained separate. Contextual Logs/Spans returned4/3 records with missing cluster UID and namespace predicates, including real application service attributes. Local facets, staging and retained Back left source counts unchanged; discovery/explicit context Runs progressed1→2→3.

`TestPodDiscoveryObserved`, `TestPodDiscoveryOwnershipObserved` and `TestPodServicesDepartureObserved` passed first in0.251s combined (0.06/0.02/0.15s), rejecting nine main, three Kubernetes owner and four Services owner serialized changed controls. The raw oracle reconstructs each five-family group and complete resource/schema membership, binds read clock/basis to the actual source response, checks exact contextual predicates and raw record membership, and crosschecks source journals. Real held responses cannot publish rows after scope edit/tab departure or launch follow-on service work. Services supporting span rows and held runtime stocks are independently checked; completed retained tabs remain source-free, and explicit goroutine Apply rereads actual matching data. No native observer diagnostic/failure occurred; stdout is `artifacts/kubernetes/native-validation.txt`.

This inventory-only slice creates no capture/store or new metric authority. No additional Quint model is added for unchanged explicit discovery/read/staging/retained-owner semantics. The new raw variant/grain/authority distinctions are covered by independent generated and actual-source checks, not claims about arbitrary concurrent schedules or physical Kubernetes objects. Final actor `artifacts/kubernetes/pod-observed-4252f0d44a/bombadil/acceptance-summary.json` passed31.2s (33.2s invocation), phases0–8/428 snapshots, final source2, terminal true and exact logs4. A separate fresh-fixture display receipt `artifacts/kubernetes/pod-observed-d166c357ff/display.json` passed9.6s (12.6s invocation): one inventory, zero contextual Runs, full-width details/scoped nested tables, qualifiers/UTC labels and source-free toggles/stage/Back. Passive presentation commit `ff12b8f` left the source binary unchanged; no native or semantic campaign was repeated for it.

Run only the bounded observed gates with the toolchain/cache environment above:

```sh
GOO_POD_DISCOVERY_LEDGER=/workspace/goo/artifacts/kubernetes/pod-observed-c31414e48a/ledger.json \
GOO_POD_DISCOVERY_OWNER_LEDGER=/workspace/goo/artifacts/kubernetes/pod-observed-930153d43f/ownership.json \
GOO_POD_SERVICES_OWNER_LEDGER=/workspace/goo/artifacts/kubernetes/runtime-observed-d0f8f65630/services-ownership.json \
go test -run '^Test(PodDiscoveryObserved|PodDiscoveryOwnershipObserved|PodServicesDepartureObserved)$' -v .
```

### Exact pod-native memory gauges (journey202)

`TestHegelPodNativeAuthorityAndRawReplay` crosses ten raw pod UID identities with both admitted receiver gauges and five raw values (zero, ordinary bytes, negative, fractional and unsafe integer), requiring exact resource/schema/UID/cluster identity and service-authority isolation. Raw invalid byte counts remain generic gauge evidence. Profile/authoring checks cover20 usage variants plus working set (both defaults retained before the16-candidate cap, five omissions), the separate semconv usage-only profile, known-schema requirement, fresh YAML nil-map canonicalization versus unchanged direct JSON custody, unsupported source-kind crossover and old service/host kernel boundaries. A guaranteed stale/missing/conflict table refuses older-value fallback. This focused gate passed0.491s (`artifacts/pod-native-properties.txt`). Positive preview indices24/25 and seven missing required metadata fields were checked separately in0.014s (`artifacts/pod-native-preview-boundaries.txt`).

Actual main `artifacts/pod-memory/pod-memory-5979da1993/ledger.json` passed14.8s and owner `pod-memory-e424b30f5f/ownership.json` passed11.6s. These are generated ordinary OTLP reports matching explicit profiles, not a running kubeletstats receiver, Kubernetes cluster or phase/readiness health claim. Primary usage32768By and working-set16384By each retain exact Collector0.137.0 receiver scope/version and empty scope schema. Eight deliberately opened controls cover partial/semconv usage-only/stale/conflicting/missing/negative/fractional/unsafe evidence. Raw negative/fractional/unsafe samples stay observed while the displayed byte counts and timeline are masked; no stored value is replaced by zero.

Main page source22 comprises one pod inventory, nine exact resource-metadata reads, eleven explicit gauge reads and one fresh individual capture. Eleven pure plans include existing native stage/Run planning. The two-default budget is unchanged: eight later control panels were explicitly opened, each adding metadata and one selected measurement. Stage, retained Back, facets, frozen reopen and blocked-POST reload add no source calls. Each input's read clock/basis is bound to the actual response journal rather than inferred from a shared snapshot.

Complete individual gauge custody is checked against the full store:6062 byte-identical bytes, SHA256 `3f09e5b7e315f322ffe65b41314feb63fbdc12aa23f5896cf474b89946b9070a`, exact original question/content-addressed receipt and unchanged raw samples. There is no composed pod snapshot/capture authority. Native record-context actions remain absent for this gauge-only resource slice.

`TestPodNativeObserved` and `TestPodNativeOwnershipObserved` passed on the first corrected invocation in 0.545s (main 0.41s, ownership 0.12s), rejecting ten main and four owner serialized changed controls. The independent oracle checks all raw gauge rows and timestamp groups, exact resource/schema/UID and receiver profile, stale/conflicting/missing states, valid byte titles and invalid timeline masks, network-bound clocks/bases, explicit source costs and complete immutable capture custody. Five genuine held-response cases cover metadata/filter, native/close, native/row replacement, metadata/tab departure and native/scope edit; no late pure plan, follow-on read or publication is allowed. Final stdout is `artifacts/pod-memory/native-validation.txt`.

The initial main observer declared timeline point values as numeric pointers, but the shared presentation contract carries valid values as exact decimal strings. JSON decoding failed before the full oracle ran; separate diagnostics confirmed every raw profile/state check passed. The observer DTO was corrected to string pointers, decode errors are now explicit, and invalid masked point values still must be absent. Initial diagnostics (`native-validation.initial-observer.txt`, `native-observer-diagnostic.txt`, `native-observer-diagnostic2.txt`) are retained. The first ownership run passed. No application, fixture, raw evidence or assertion contract changed; no additional campaigns followed the corrected pass.

The corrected actor `artifacts/pod-memory/pod-memory-5c0d43f61d/bombadil/acceptance-summary.json` passed32.4s (33.9s invocation), phases0–8/449 snapshots, final source5/pure2/terminal true. Its initial harness selector hit a nested timeline-point button instead of direct Inspect; the preserved diagnostic was corrected only by narrowing that selector, with no application change. Main/owner receipts passed first and were not repeated. No display replay was needed. No additional Quint model is introduced for the existing explicit native/panel owner algebra; raw authority and five actual invalidation cases are checked directly.

Run the bounded actual gate with the toolchain/cache environment above:

```sh
GOO_POD_NATIVE_LEDGER=/workspace/goo/artifacts/pod-memory/pod-memory-5979da1993/ledger.json \
GOO_POD_NATIVE_OWNER_LEDGER=/workspace/goo/artifacts/pod-memory/pod-memory-e424b30f5f/ownership.json \
go test -run '^TestPodNative(Observed|OwnershipObserved)$' -v .
```

### Categorical pod phase observations (journey 203c)

`TestPodPhaseObserved` independently derives state evidence from ordinary raw OTLP fixture facts, without calling the production phase evaluator. It matches the full resource/resource schema, pod UID, attributes, exact receiver scope/version, empty instrumentation schema and unit, fixed window and raw row multiset. Timestamp groups independently determine duplicate/conflicting/missing observations and freshness. Exact numeric code membership determines only Pending/Running/Succeeded/Failed/Unknown labels; it never orders severity, computes a phase average or converts a label into health. Fresh code 5 remains observed telemetry labelled Unknown. Unsupported and fractional codes retain raw code without an invented domain label, including when stale; missing/conflicting observations have no code or label. Native results must use `states`, with no scalar result sections.

The observed gate binds metadata, exact planned questions, source response clocks/bases, every categorical component sample and `current` sample, and separate displayed domain/quality. Mixed memory resources retain the two memory defaults and expose phase as an explicit candidate. The source-free explicit phase-candidate stage/Back is checked before the separate phase-only resource executes its one default. Seven actual boundary resources cover reported Unknown, unsupported/fractional code, stale supported/unsupported code, conflict and missing data. Five wrong-version/scope/schema/unit/kind resources retain metadata but admit no phase read. The source journal contains exactly 22 named events, 27 telemetry API operations and 17 pure plans: one inventory, 14 exact metadata lookups, 11 native measurements (including the two memory defaults) and one fresh individual capture. These are browser-observed API operations, not a claim about upstream SQL query counts.

Actual first-pass main `artifacts/pod-phase/pod-phase-0313f9b522/ledger.json` passed in 24.6s; owner `pod-phase-a272d10e81/ownership.json` passed in 14.6s. They used generated ordinary OTLP, not a running Kubernetes cluster or k8sclusterreceiver. Separate synthetic categorical component/SSR checks passed in 2.5s and 8.8s; those are not substituted for ordinary-source integration evidence. The prior pod-memory owner regression also passed in the same browser batch.

The corrected bounded native gate passed in **0.627s** (main 0.54s, owner 0.07s), rejecting **12 main + 4 owner serialized changed controls**. Controls change domain labels, observed Unknown quality, unsupported/fractional classification, pod/schema authority, raw rows, basis/read clock, local read count, categorical rendering and capture identity. Five genuine held-response cases cover metadata/filter, native/close, native/row replacement, metadata/tab and native/scope; late responses cannot change publication, source count, pure planning or retained owner state. No new lifecycle model or arbitrary-schedule proof is claimed for this reused native owner algebra.

Complete individual state capture remained byte-identical at 6,145 bytes, SHA256 `ea2851f4c30cb122fcb825e68a4d4de936aa1964fd93b659233f0247838dd9c2`, content ID `5c9a9c2a15d4bb0e4c11b37db29d60c6f163411b049868052f354e43c7f7981f`. The gate reads the actual full before/after store files, verifies content addressing and the original exact question/raw state rows; it does not hash the public page as a complete store. Capture reopening, including a reload with telemetry POSTs blocked, remained source-free. There is no scalar phase comparison, readiness alias, health inference or new inventory custody store.

The initial native main rejected an outdated 21-event observer expectation: the frozen journey had added `explicit-phase-candidate-staged-back` with the source count unchanged at 4. Independent diagnostics confirmed all inventory, metadata, raw domain/quality, exact-question, component and refusal predicates already passed. The observer now checks the exact 22-action source/pure-plan sequence and corresponding request journal. The first owner run passed. Original stdout and detailed diagnostics remain in `artifacts/pod-phase/native-validation.initial-observer.txt` and `native-observer-diagnostic.txt`; final stdout is `artifacts/pod-phase/native-validation.txt`. No application, fixture or browser main was changed or repeated to satisfy this correction, and no tests followed the corrected pass.

The corrected actor `artifacts/pod-phase/pod-phase-f636229d27/bombadil/acceptance-summary.json` passed in 31.0s (32.2s invocation), phases 0–8 with 379 snapshots, final source 4 / pure plans 2 / terminal true. An initial actor status-selector diagnostic was corrected in the harness only, with no application change. The receipts establish bounded ordinary-source behavior, not source authenticity, physical pod state or arbitrary concurrent scheduling.

With the toolchain/cache environment documented above, reproduce only the bounded observed gate:

```sh
GOO_POD_PHASE_LEDGER=/workspace/goo/artifacts/pod-phase/pod-phase-0313f9b522/ledger.json \
GOO_POD_PHASE_OWNER_LEDGER=/workspace/goo/artifacts/pod-phase/pod-phase-a272d10e81/ownership.json \
go test -run '^TestPodPhase(Observed|OwnershipObserved)$' -v .
```

### Container-readiness native prerequisite (204a)

`TestHegelContainerReadinessAuthorityAndZeroQuality` exercises 60 reported
container IDs/codes/freshness combinations. Codes 0/1 map to observed Not ready/
Ready independently of stale quality; unsupported values remain raw. Replacement
IDs with the same pod/name are rejected, as are tiny nonzero decimals rounding
to zero and invented Healthy pod labels. The table tests add conflict/missing/
empty-source cases, resource-schema separation, literal ID preservation, wrong
profiles and scalar-unit isolation. This uses native source/evaluation contracts,
not actual collector ingestion or a browser readiness journey.

The new property plus existing pod-state quality/replay properties pass together
in 0.393s. After sharing the private categorical kernel,
`TestPodPhaseObserved` replays the prior accepted ordinary-source main ledger and
its twelve rejecting controls in 0.505s. It performs no telemetry requests or
browser repetition and preserves the previously captured phase bytes/semantics.
No new Quint model is claimed for this pure decoder/source-authority prerequisite.

With the established cache/toolchain environment, run from this module:

```sh
go test -run 'TestHegel(ContainerReadiness|PodState)' -count=1 .
GOO_POD_PHASE_LEDGER=/workspace/goo/artifacts/pod-phase/pod-phase-0313f9b522/ledger.json \
go test -run '^TestPodPhaseObserved$' -count=1 .
```

Discovery, UI and real ordinary OTLP/ownership/actor validation remain the next
slice. The running lab and its actual 203c screenshots are unchanged.

### Container-readiness discovery and ordinary-source adoption (204b)

`TestHegelContainerReadinessDiscoveryAuthority` passes in 0.103s (0.09s test body). Ten generated literal container/pod identities exercise the public metadata Source decoder and dashboard planner with full resource/schema preservation. Missing and empty container IDs and names remain unsupported; reported metadata cannot acquire service or pod authority. The checks preserve the two-read default budget, keep memory defaults ahead of categorical candidates, and verify input immutability and arrival-order independence. This is generated adapter/planner evidence, not an actual receiver or cluster test.

`TestContainerReadinessObserved` and `TestContainerReadinessOwnershipObserved` passed on the first actual invocation: main 0.75s and ownership 0.05s, rejecting 12 main and four owner serialized changed controls. They share the independent raw categorical oracle with the phase wrapper, retaining distinct exact profiles, authority and label domains. The container domain is 0/1 (Not ready/Ready); zero is supported reported evidence, and freshness remains independent. Eight actual boundary resources cover reported zero, a replacement container ID, unsupported/fractional code, stale supported/unsupported code, conflicting reports and a latest missing-data flag after earlier Ready. The separate phase/readiness pair is checked against both raw result populations; mixed memory keeps its two memory defaults. No new lifecycle model is claimed for the reused native owner protocol.

Actual ordinary-OTLP main `artifacts/container-readiness/container-ready-bbe4e5ac12/ledger.json` passed in 55.9s; owner `container-ready-3e854f1ce6/ownership.json` passed in 15.2s. The exact 24-event journal contains 32 telemetry API operations and 19 pure plans: one inventory, 16 resource metadata lookups, 14 native reads and one fresh individual capture. Stage, retained Back, categorical display and blocked-POST frozen reload add no telemetry reads. These are browser-observed API costs, not upstream SQL counts. Five real held-response withdrawal cases preserve owner state, publication, URL and counters; malformed and unavailable metadata cannot manufacture a readiness read.

The full individual capture remains byte-identical at 6,719 bytes, SHA256 `c8811efbcf80172fa3338852d974f40c0910610c45d6a17fa068f349f1e883bf`, content ID `b269d19fe1c3d8d9eef8bed76f6723f829c194825a695cf65729217734e250dc`. The native gate validates complete stored before/after bytes, exact question, raw rows, domain/quality, receipt and content addressing, not a paginated public-page hash. It also binds exact resource/schema/container authority, source clocks/bases and every component sample/current value. Controls reject changed labels, quality/domain, identity/schema, raw membership, clock/basis, local read count, rendered label and reopened receipt.

Because the raw helper was shared, the same invocation also replayed the prior accepted 203c main `artifacts/pod-phase/pod-phase-0313f9b522/ledger.json` (0.65s) and the fresh prior-phase owner regression `pod-phase-b73122ee9f/ownership.json` (0.13s), retaining its 12 + 4 changed controls. All four tests passed together in **1.608s**, with no observer correction, application change, ingestion or browser repetition. Stdout is `artifacts/container-readiness/native-validation.txt`. No subsequent campaign was needed.

Final-assets actor `artifacts/container-readiness/container-ready-c4b854e7c5/bombadil/acceptance-summary.json` passed in 42.4s, nine phases / 167 snapshots, final source 4 / plans 2 / terminal true. A bounded display-only fresh receipt `container-ready-a2b7e4c5e5/display.json` uses three source operations and one pure plan after a caption-only correction; the accepted semantic ledger was not repeated. The prior phase owner browser regression passed in 18.3s. These fixtures use ordinary OTLP and the actual source adapter, not a running Kubernetes cluster or k8sclusterreceiver; labels do not prove probe success, pod health or physical readiness.

With the toolchain/cache environment above, run from this module:

```sh
GOO_CONTAINER_READY_LEDGER=/workspace/goo/artifacts/container-readiness/container-ready-bbe4e5ac12/ledger.json \
GOO_CONTAINER_READY_OWNER_LEDGER=/workspace/goo/artifacts/container-readiness/container-ready-3e854f1ce6/ownership.json \
GOO_POD_PHASE_LEDGER=/workspace/goo/artifacts/pod-phase/pod-phase-0313f9b522/ledger.json \
GOO_POD_PHASE_OWNER_LEDGER=/workspace/goo/artifacts/pod-phase/pod-phase-b73122ee9f/ownership.json \
go test -run '^(TestContainerReadiness|TestPodPhase)(Observed|OwnershipObserved)$' -v .
```

### Reported Kubernetes workload contexts (journey 205)

`TestHegelKubernetesWorkloadContextScope` exercises the public pure JavaScript helper through Node and compiles every resulting question with the Go exploration compiler. Twelve generated missing/empty/present combinations cover the three cluster/namespace qualifiers plus the selected workload UID/name, across Deployment, ReplicaSet, StatefulSet, DaemonSet, Job and CronJob and both logs/spans (144 questions). An independent Go predicate oracle requires exactly the environment and these five fields: no pod, container, service or unrelated workload constraint may leak in. The helper must preserve inputs, perform no fetch, keep facets local, reject a different environment and reject ns-bound overrides. Wrong-scope and missing-versus-empty UID mutations are rejected. The final source gate passed in 0.972s; after extracting and hardening the shared scope checker, the focused property passed again in 1.16s. This checks a pure adapter and executable query shape, not cluster ownership or production telemetry authenticity.

Actual ordinary-OTLP main `artifacts/workload-context/workload-context-77da2fc2a2/ledger.json` passed in 19.2s; owner `workload-context-c53e32f9cf/ownership.json` passed in 8.6s. `TestKubernetesWorkloadObserved` independently checks complete inventory groups, workload facet keys including missing/empty qualifiers, all eight facet cases and the no-workload option. It requires the exact two-signal set logs+spans and derives each three-record population from raw resource attributes and the original applied inventory window. The population includes the original record, replacement container ID and sibling pod with a different ReplicaSet; different deployment UID, cluster, namespace, environment and out-of-window records remain excluded. Returned resource/attribute maps, timestamps, trace IDs, unique membership and count are checked independently. Reported Deployment and ReplicaSet attributes are separate contexts, not an inferred owner chain.

The exact 12-action journal contains seven browser-observed telemetry API operations and two pure plans: one inventory, two explicit record reads, one exact native metadata lookup, two native readiness reads (default and explicit Run), and one fresh individual capture. Facets, staging, retained Back/focus and frozen reload add no telemetry reads. These are API operation costs, not upstream SQL counts. `TestKubernetesWorkloadOwnershipObserved` checks the genuine held Explore response against the same independent raw population, then requires retained URL, facet, focus, publication and counters to remain unchanged after Back withdraws ownership. No new Quint model or arbitrary-schedule claim is introduced for the unchanged record/native owner protocol.

The corrected actual native gate passed in **0.524s** (main 0.44s, owner 0.06s), rejecting **19 main + four owner serialized changed controls**. Main controls include duplicate-signal contexts, extra top-level field/any/numeric predicates, raw-wire ns bounds, wrong environment/UID semantics, missing/duplicate rows, facet/resource changes, native identity/clock, extra local read, receipt identity, and missing/nonzero actual source flags. The complete individual readiness capture remains byte-identical at **8,193 bytes**, SHA256 `a5ee560a7de880da6288413392d8e845327185d67e6b9fb7002ef652e0ba2ded`, content ID `cf8157897a9fcad3576586a3314fd372916a00a2b932ba69380de0dbeb252940`. The gate checks full stored bytes, exact original native question/raw observations and content addressing; public pages are not substituted for retained store contents.

Initial observer failures are retained. The first bound raw membership to fixture-creation times rather than the authoritative applied inventory request, and its wire envelope rejected the application's explicit empty `groupBy:[]`. The corrected observer binds the exact original applied window, permits only an empty grouping projection and still rejects any additional predicate/projection/ns authority. Ownership then passed. A separate main diagnostic isolated omitted fixture/OTLP flags: protobuf's omitted scalar flags mean zero, while the actual source rows explicitly report flags 0. A 205-local detached normalization now verifies the retained OTLP resource/schema, scope/version/schema, metric/unit, attributes, timestamp and integer value before supplying only that omitted-zero default to the unchanged categorical oracle. Actual source flags and all immutable fixture/store files remain strict and untouched. Original stdout, the window-corrected failure and guard diagnostic remain in `artifacts/workload-context/native-validation.initial-observer.txt`, `native-validation.window-corrected.txt` and `native-observer-diagnostic.txt`; final stdout is `native-validation.txt`. No application change or browser main repetition was used to satisfy these observer corrections, and no campaign followed the corrected pass.

Final actor `artifacts/workload-context/workload-context-4bba599166/bombadil/acceptance-summary.json` passed in 31.6s (32.8s invocation), nine phases / 450 snapshots, final source 2 / terminal true. Earlier partial-identity harness and terminal CDP timeout diagnostics are retained; they do not establish application failures. A CSS-only mobile full-row correction has a separate bounded fresh display receipt `workload-context-ee710324ce/display.json` (8.4s, three source operations / one plan), without repeating the accepted semantic main. This is ordinary OTLP integration evidence, not an actual Kubernetes API, cluster or verified workload membership.

With the documented toolchain/cache environment, run from this module:

```sh
go test -run '^TestHegelKubernetesWorkloadContextScope$' -v .
GOO_WORKLOAD_LEDGER=/workspace/goo/artifacts/workload-context/workload-context-77da2fc2a2/ledger.json \
GOO_WORKLOAD_OWNER_LEDGER=/workspace/goo/artifacts/workload-context/workload-context-c53e32f9cf/ownership.json \
go test -run '^TestKubernetesWorkload(Observed|OwnershipObserved)$' -v .
```

### Explicit container memory context (journey 206)

`TestHegelContainerMemoryIndependentAlignment` passed on its first run in **0.482s** (0.47s body). Eight generated value/qualifier contexts exercise 22 modes plus full three-role compositions. Genuine public scalar-gauge results construct inputs; independent integer/rational expectations determine exact working-set/request and working-set/limit percentages. Checks cover reported zero, zero/absent/no-data denominator, stale/missing/conflicting observations, full resource/schema/attribute/time/freshness mismatches, literal ID/pod/name and missing-versus-empty qualification, negative/fractional/rounded-fraction/unsafe byte values, and stale-invalid domain versus observation quality. Requests remain byte-identical; separate read clocks and bases survive composition. This is bounded pure/source-adapter verification, not an actual receiver or cluster test.

The actual main `artifacts/container-memory/container-memory-a36db96747/ledger.json` passed in 37.4s; five-case owner `container-memory-930ea80256/ownership.json` passed in 17.1s. `TestContainerMemoryObserved` reconstructs every raw gauge row and timestamp group independently, checks exact container authority and pinned role profiles, certifies safe integer bytes from original decimal strings, and derives percentages/refusals without calling the production evaluator or composer. The first two receiver variants deliberately differ in full resource/schema: their independent working-set/request/limit values remain visible while percentages are withheld. Seven explicitly loaded boundary contexts cover aligned 50%/25%, zero denominator, partial inputs, unsafe raw value, stale, conflict and missing data. Fractional/rounded cases are covered by the generated adapter tests; they are not claimed as additional live composed boundary reads.

The exact 18-action journal contains **34 browser-observed telemetry API operations, 11 pure plans and eight pure compositions**: one inventory, nine exact metadata lookups, 23 selected native reads and one fresh individual capture. First/second metadata discovery performs no value read; selecting roles is local, each explicit load reads at most three chosen roles, and the existing two-default budget is unchanged. Staging, retained Back/focus, disclosure and frozen reopen do not add telemetry reads. These are observed API costs, not upstream SQL counts. Exact applied inventory windows, selected source variants, every composed input/output's network binding and independent clocks/bases are checked. Display checks require supplied values and quality, common zero-based byte scales with the existing 0.01%-quantized bars, and exact percentage tooltips; matching clocks/resources do not establish an atomic snapshot.

The bounded actual gate passed on its **first invocation in 1.814s**: main 1.65s, five-case owner 0.12s and closed-disclosure owner 0.03s. It rejected **16 main + six owner + four disclosure serialized changed controls**. Controls change a withheld or known percentage, zero/partial/unsafe/stale semantics, raw membership, literal identity/schema, clock/basis, compatible variants, local source/composition effects, displayed value and receipt. Owner controls include actual metadata count corruption and late publication/counters. Five real held replies cover metadata/filter, measurement/close, measurement/role edit, composition/variant and measurement/tab departure. The additional `container-memory-dc230fb189/disclosure-ownership.json` browser receipt passed in 9.2s; its genuinely held metadata reply cannot populate options, plan, compose or publish after the source disclosure closes (source2 / plans0 / compositions0). This extends direct observed cancellation checks for the same owner algebra; no new Quint model or arbitrary concurrent-schedule proof is claimed.

Complete individual working-set custody remains byte-identical at **6,436 bytes**, SHA256 `7b6acd7772ed4ae266c82e238765d3a0fdda2dfe562a9bdb5fa708001368f8da`, content ID `ee3313d33bb73a041259172eff6e779a1b1f363f582d4286f80172425b64b823`. The gate reads complete stored before/after bytes, verifies content addressing, exact original question and raw gauge samples, and requires public saved/reopened evidence equality. This is an individual fresh read/capture, not a composed multi-source receipt. Frozen reload with telemetry POSTs blocked is source-free. Stdout is `artifacts/container-memory/native-validation.txt`; there was no native observer correction, application/fixture change or subsequent campaign.

The accepted semantic main was retained through answer-first disclosure/layout polish. A separate bounded final display receipt `container-memory-10e83dffb9/display.json` passed in 15.2s (source10 / plans4 / compositions2). The aligned-only 206d frame has a separate actual receipt `container-memory-ca31753a9d/aligned-frame.json` (7.5s, source5 / plan1 / composition1); a manual frame concern prompted stronger DOM/font/paint capture guards and the targeted replay. Subsequent pixel/OCR checks confirm the original frame already contained the labels and clocks; no application or rasterization defect was established. Final-assets actor `container-memory-83fcdeaad3/bombadil/acceptance-summary.json` passed in 31.1s, 13 phases / 440 snapshots, final source7 / plans3 / compositions1 / terminal true. Main, owner, disclosure and actor use generated ordinary OTLP with the real source adapter; no running kubeletstats/k8scluster receiver, verified Kubernetes entity, health, capacity availability, alias union or container aggregation is asserted. The successful pure property was not repeated after UI-only polish.

With the documented toolchain/cache environment, run from this module:

```sh
go test -run '^TestHegelContainerMemoryIndependentAlignment$' -v .
GOO_CONTAINER_MEMORY_LEDGER=/workspace/goo/artifacts/container-memory/container-memory-a36db96747/ledger.json \
GOO_CONTAINER_MEMORY_OWNER_LEDGER=/workspace/goo/artifacts/container-memory/container-memory-930ea80256/ownership.json \
GOO_CONTAINER_MEMORY_DISCLOSURE_LEDGER=/workspace/goo/artifacts/container-memory/container-memory-dc230fb189/disclosure-ownership.json \
go test -run '^TestContainerMemory(Observed|OwnershipObserved|DisclosureOwnershipObserved)$' -v .
```

### Exported container CPU cores (journey 207)

`TestHegelContainerCPUExportedDecimals` passed on its first run in **0.511s** (0.49s body). Eight generated fractional value/qualifier contexts cover 23 modes plus three-role compositions. The independent decimal oracle parses coefficient/exponent text, normalizes terminating decimals and compares exact IEEE rounding boundaries rather than reusing the composer's parser or `ParseFloat` eligibility. It accepts fractional and non-shortest reported decimals, scientific notation, subnormal/large values and values outside the integer-byte domain; it preserves explicit zero and rejects negative/nonzero-underflow input. Exact usage/request and usage/limit rational percentages are checked independently, including over-100% results, tiny-positive `<0.1%` text and bounded approximate scientific text. Source inputs remain byte-identical; independent clocks/bases, identity/qualification, resource/schema/attributes/time/freshness, stale/missing/conflict/no-data states and refusal to treat CPU time as a usage role are checked. These rationals describe the exported source decimal, not original Kubernetes quantities or greater precision than the receiver.

Actual ordinary-OTLP main `artifacts/container-cpu/container-cpu-576bd5f540/ledger.json` passed in 50.4s; five-case owner `container-cpu-070b6fd735/ownership.json` passed in 41.2s; disclosure owner `container-cpu-cbb1cf804b/disclosure-ownership.json` passed in 14.1s. The live oracle independently verifies raw gauge membership and timestamp-group quality, canonical decimal core values, pinned receiver roles, literal container context and complete stream identity. It derives exact ratios or explicit refusal from source rows without calling the production evaluator/composer. Differing receiver resource maps/schemas leave independent values visible and withhold percentages. Nine explicitly loaded boundaries cover 50%/25%, 300%/150%, zero denominator, partial inputs, negative invalid domain, valid fractional 0.1 cores, stale, conflict and missing observations. Current live snapshot values are short canonical decimals; the pure property covers subnormal/long normalized outputs. The snapshot checker currently reuses the 128-character source-admission parser, so a dedicated canonical-output parser is required before claiming live snapshot coverage for normalized strings above that length. The production canonical output contract remains up to 512 characters.

The exact 20-action journal contains **42 browser-observed telemetry API operations, 13 pure plans and ten pure compositions**: one inventory, eleven metadata lookups, 29 explicit native reads and one fresh individual capture. Metadata discovery adds no value read, local role selection adds no source operation, and each explicit Load reads at most three selected roles; the existing automatic two-default budget is unchanged. Stage, retained Back/focus and frozen reload are source-free. Input questions use the original applied inventory window, not fixture-creation times. Each result and composition is bound to actual responses, independent read clocks and bases. Shared fractional-core scales use the existing 0.01%-quantized bar widths and retain exact exported-value/percentage tooltips. Usage is an already averaged gauge in cores: no rate, reset, cumulative-time subtraction, saturation, throttling or health inference is asserted.

The six-test bounded native gate passed on its **first invocation in 5.710s**. CPU tests passed main **3.36s**, five-case owner **0.17s**, disclosure owner **0.06s**, rejecting **18 + six + four = 28** serialized changed controls. Controls include invented/clamped percentages, fractional-to-zero coercion, zero/partial/negative/stale semantics, raw membership, identity/schema, clocks/bases, selected variants, local source/composition counts, displayed value and receipt identity. Five genuinely held replies cover metadata/filter, measurement/close, measurement/role, composition/variant and measurement/tab; closing the source disclosure separately forbids late metadata options, plans, compositions or publication. No new Quint model or arbitrary-schedule proof is claimed for the reused owner protocol.

Only the private raw-gauge oracle was parameterized by its pinned-role classifier; the memory-only wrapper and integer-byte rules remain unchanged. The justified existing 206 observed regression ran in the same invocation: main **1.89s**, owner **0.16s**, disclosure **0.05s**, retaining its **16 + six + four = 26** rejecting controls. Thus **54** changed controls were rejected across the two actual immutable receipt sets. The successful Hegel property was not repeated. Stdout and exact test names are retained in `artifacts/container-cpu/native-validation.txt`; no native failure, observer correction, application/fixture edit, duplicate gate or browser repeat occurred.

The individual CPU usage capture remains byte-identical at **6,377 bytes**, SHA256 `573b800ef141d2af4623d7926197eed574080f9a0dc3623f405c14b272140678`, content ID `71ce83c995e51b591967a6ab22eb27a15572624af200f1ff606dcd06c7ada646`. The gate reads complete before/after store files, verifies content addressing, the exact original question/raw gauge rows and saved/reopened equality. This is a fresh individual read/capture, not a composed transactional receipt. Final actor `container-cpu-9971104c2f/bombadil/acceptance-summary.json` passed on its first run in 31.1s (32.9s invocation), 13 phases / 418 snapshots, final source7 / plans3 / composition1 / terminal true. The fixtures use ordinary OTLP and the actual source adapter, not a running kubeletstats/k8scluster receiver or Kubernetes cluster. Source/profile pins do not attest collector provenance or physical capacity.

With the documented toolchain/cache environment, run from this module:

```sh
go test -run '^TestHegelContainerCPUExportedDecimals$' -v .
GOO_CONTAINER_CPU_LEDGER=/workspace/goo/artifacts/container-cpu/container-cpu-576bd5f540/ledger.json \
GOO_CONTAINER_CPU_OWNER_LEDGER=/workspace/goo/artifacts/container-cpu/container-cpu-070b6fd735/ownership.json \
GOO_CONTAINER_CPU_DISCLOSURE_LEDGER=/workspace/goo/artifacts/container-cpu/container-cpu-cbb1cf804b/disclosure-ownership.json \
GOO_CONTAINER_MEMORY_LEDGER=/workspace/goo/artifacts/container-memory/container-memory-a36db96747/ledger.json \
GOO_CONTAINER_MEMORY_OWNER_LEDGER=/workspace/goo/artifacts/container-memory/container-memory-930ea80256/ownership.json \
GOO_CONTAINER_MEMORY_DISCLOSURE_LEDGER=/workspace/goo/artifacts/container-memory/container-memory-dc230fb189/disclosure-ownership.json \
go test -run '^TestContainer(CPU|Memory)(Observed|OwnershipObserved|DisclosureOwnershipObserved)$' -v .
```

### Shared container Resources workspace (journey 208)

Before the browser run, the existing two independent Hegel properties and six frozen 206/207 raw/custody/owner replays passed together on their first invocation in **9.627s**. CPU property 1.12s / memory property 0.59s exercised the public composition wrappers after the private Go kernel extraction. CPU main/owner/disclosure replays passed 3.99/0.48/0.08s; memory passed 2.92/0.24/0.11s, retaining all **54** existing rejecting controls. Those offline replays validate the persisted evidence and verifier seams; the separate backend frozen-HTTP tests establish new implementation wire preservation. Stdout is `artifacts/container-resources/prior-native-validation.txt`. This accepted prior gate was not repeated after the browser campaign.

New actual main `artifacts/container-resources/container-resources-4f9a0df436/ledger.json` passed in 19.6s, selective-family owner `container-resources-ee69b49ff5/ownership.json` in 21.1s, and metadata/compose/tab withdrawal `container-resources-5fb0c695cc/withdrawal.json` in 11.3s. The new observer reuses the independent memory/CPU raw and domain oracles, binds each selected question key to approved shared metadata candidates and actual network replies, and verifies both families' rendered units, values and clocks. Two shared metadata discoveries feed both families. Memory Load reads only memory, CPU Load preserves memory, and an explicit memory reload reads only memory while retaining the accepted CPU HTML. The browser directly asserts both retention directions; the native gate checks the retained payload/HTML artifacts, per-family Load intents, complete raw membership and request provenance.

The exact twelve-action main journal has **21 source API operations, five pure plans and five pure compositions**. Direct telemetry POSTs are inventory 1 + metadata 3 + measurements 16 = 20; one fresh individual capture POST adds the twenty-first operation. Fifteen selected measurements come from five explicit three-role family loads; the individual native Run is the sixteenth. Shared metadata, local selectors, family disclosure, stage/Back and frozen reopen do not initiate another family's reads. Pure compositions are checked against their actual memory/CPU endpoints and role-specific questions; composition totals alone do not establish family provenance. The existing two-default budget and individual capture APIs/wire remain unchanged.

The three new raw tests passed on their **first invocation**: main **3.33s**, five-case owner **0.34s**, withdrawal **0.09s**, rejecting **twelve + six + four =22** serialized changed controls. Controls cover extra reads/compositions, cross-family payload/value contamination, wrong source selection/scope, missing sibling completion, canceled memory publication, corrupt raw results, missing intended composition, wrong clock/receipt and altered Load intents. Actual held replies establish both obligations: next-source/Sources-close and memory-only metadata completion preserve pending CPU, while memory ambiguity/role edits cancel memory only and global close cancels both. Separate metadata-close, pure CPU composition-role edit and tab withdrawal reject late publication/follow-on work. No pure application execution-state seam exists, so no duplicate Hegel state/swarm machine was invented.

`TestQuintContainerResourcesObserved` passed in **37.441s** after the tooling repairs below. It validates **nine finite observed traces / 58 macrosteps** (main, five selective owners, three withdrawals) through qobs and the TypeScript Quint backend, and rejects **four model-only bad traces** that bypass the semantic gate: extra source read, load before metadata, canceled unaffected CPU, and uncleared affected memory. The model binds source/plan/composition counts, logical accepted metadata count and per-family pending/accepted projections reconstructed from actual receipts and snapshots. Fixed three-read main and one-read held-owner macrosteps match this bounded journey. `active` and `pendingMetadata` are internal control guards, not separately observed proof; actual metadata withdrawal is checked in Go. Family provenance belongs to the endpoint/question/raw checks. This is finite trace validation, not MBT-generated application schedules, arbitrary concurrency or a full UI proof. Per-trace JSON and summaries are adjacent to the main ledger as `protocol-00-main` through `protocol-12-bad-memory-pending`.

The initial combined invocation retained the three raw passes but failed before model typechecking: Node could not resolve `yargs` after the complete dependency tree had been relocated under `/tmp/goo-node-modules-203c`, whose directory name changes ordinary ancestor `node_modules` lookup. An isolated reusable launcher **`/tmp/goo-quint-208/quint`** restores `NODE_PATH` only for the existing CLI; it reports **Quint 0.32.0**, with CLI SHA256 `ac12595b1cb7253feec93c79417615c6eb20fc3b6a3df35c5e3530b24e90a501` under Node 24.19.0. No package was installed and no project/Playwright/Bombadil dependency tree changed. Runtime details are retained in `artifacts/container-resources/quint-runtime-receipt.json`. A subsequent typecheck exposed a missing explicit `bool` return annotation on the model's typed update action; that annotation alone was added, then direct typechecking passed. Only the Quint test was rerun; its pure semantic precondition was rechecked, while the three raw test gates and controls were not repeated. Initial stdout is `native-validation.initial-tooling.txt`; the typecheck diagnostic is `native-model-validation.initial-syntax.txt`; final stdout is `native-model-validation.txt`. No application, immutable artifact or semantic expectation was changed for either repair. Missing Quint fails rather than skips.

Complete individual CPU custody remains byte-identical at **6,407 bytes**, SHA256 `17c2d718aff5053f9ad9a5c801447d87ca203db2545e678b6afcb23c902a2df4`, content ID `b7268cfe509330e635e2efc50df68a88e43a878402b2da5fc4bd5dad2034ec2a`. The gate reads full before/after store files, checks content addressing, exact question/raw gauge evidence and saved/reopened equality; no shared multi-family receipt or atomic snapshot is implied. The initial ownership harness tried to select an absent disabled role and was corrected before its accepted run; no application change was needed. A real mobile label-wrap issue received a scoped CSS-only fix and separate final display receipt `container-resources-6786ebe35e/display.json` (41.8s, source 16 / plans 3 / compositions 4). Final actor `container-resources-b301bd7c8d/bombadil/acceptance-summary.json` passed with configured 30s / testcase 41.8s (44.2s invocation), phases0–10 / 357 snapshots, final source 10 / metadata 2 / plans 3 / compositions 2 / terminal true. These are ordinary generated OTLP observations, not a running receiver or Kubernetes cluster. Current UI values are the short canonical decimal/byte cases in these receipts.

With the documented Go toolchain/cache environment, reproduce the bounded actual gate from this module. The reusable launcher supplies the exact existing Quint runtime; keep it with its receipt rather than deleting it as a transient task helper.

```sh
QUINT_BIN=/tmp/goo-quint-208/quint \
GOO_CONTAINER_RESOURCES_LEDGER=/workspace/goo/artifacts/container-resources/container-resources-4f9a0df436/ledger.json \
GOO_CONTAINER_RESOURCES_OWNER_LEDGER=/workspace/goo/artifacts/container-resources/container-resources-ee69b49ff5/ownership.json \
GOO_CONTAINER_RESOURCES_WITHDRAWAL_LEDGER=/workspace/goo/artifacts/container-resources/container-resources-5fb0c695cc/withdrawal.json \
go test -run '^(TestContainerResources(Observed|OwnershipObserved|WithdrawalObserved)|TestQuintContainerResourcesObserved)$' -v .
```

### 209 held container resource history (accepted)

`container_history_test.go` adds two bounded independent Hegel properties. The
public JavaScript `contextQuestion` helper runs in Node with fetching forbidden;
its complete predicate AST compiles through Go, preserves exact missing/empty
resource qualifiers, and admits only raw timestamps in the selected half-open
nanosecond range. Enclosing milliseconds do not admit either outside endpoint.
The second property constructs replayable held memory/CPU evidence, then checks
raw timestamp groups, duplicate row indices, conflicting/missing reports, invalid
domains, true zero, independent provenance, and freshness at the original question
end, including exact max-gap equality and one nanosecond beyond it. Expected
history values and states come from raw facts and independent domain arithmetic,
not the production history composer or its gauge samples.

The two properties passed in **0.551s** (0.50s context; 0.04s projection), eight
examples each. The first invocation stopped before tests because the restarted
environment lacked verification-only pinned modules and sandboxed proxy access;
restoring those exact dependencies with checksums enabled allowed the unchanged
properties to pass. Logs are `/tmp/goo-209-history-properties.txt` and
`/tmp/goo-209-history-properties-restored.txt`. No prior ignored 206–208 raw
artifacts survived the environment reset, so no old raw replay is claimed here.

Fresh 209 acceptance uses ordinary generated OTLP, not an actual receiver or
Kubernetes cluster. Main `artifacts/container-history/container-history-8d952431ba/ledger.json`
passed in **14.4s**; owner `container-history-9f023bc8ac/ownership.json` passed in
**10.4s**. There are 282 raw metric reports and 16 raw record controls. The
independent oracle binds all nine memory and 272 CPU history points to exact raw
timestamp groups, duplicate indices, original exported values, domains and
observation quality; each held question/read clock/raw-row tuple is independently
SHA-bound to its evidence basis. It checks full-family scale preservation through
256-point paging, exact selected-point raw evidence, and matching logs/spans with
three raw members each under exclusive nanosecond bounds. Local selection/range
changes and retained Back create no reads. Actual browser assertions separately
check point selection leaves the context range unchanged and loading CPU retains
the exact memory HTML.

Main has **13 source effects** (12 direct telemetry POSTs plus one fresh capture),
**three pure plans**, **two latest compositions** and **two pure histories**.
The original individual CPU-request capture is **7,268 bytes**, ID
`fb5a358a49d310e32a01ddb0fbe41126c90d81a0909b54937c3d36297c5d142d`,
SHA-256 `6b8c87b0683aa022cf76c0dd9e42c7cab167b55b950ab23b0da315841237f15d`.
Full before/after store bytes are identical, the complete receipt hash verifies,
and frozen reopen performs no POST. No multi-series atomic custody is inferred.

`TestContainerHistoryObserved` first passed in **6.84s** with **12** serialized
changed controls. Final self-review then added an explicit context-label versus
compiled-question signal binding and a synchronized wrong-signal-copy mutant;
the justified main-only hardening rerun passed in **7.825s** (body 7.80s), with
**13** controls. Owner passed initially in **1.49s** with **four**. History-value,
raw-index, quality, basis and clock mutants also update the duplicated network
response, so transport equality alone cannot reject them: independent raw and
provenance checks must fail. Other controls target paging/domain changes,
duplicate context signals, a copied logs question/result under a spans label,
raw membership count, local reads/history effects and
frozen receipt substitution. Five real held-history cases establish withdrawal
on family-role edit, disclosure close, scope change and global close, while an
unrelated sibling load preserves accepted memory history. The owner source
counter ends at 16, with five plans, six compositions and six histories.

The first combined invocation was not green: owner passed, but the main observer
counted source-free `GET /api/captures` list requests as capture POSTs. Restricting
that endpoint tally to POSTs corrected the observer without changing exact effect
totals, raw checks or artifacts. Initial stdout is
`artifacts/container-history/native-validation.initial.txt`; the corrected main
pass is in `native-validation.corrected.txt`; final signal hardening is in
`native-main-hardened.txt`. The first model execution then
exposed quintgo's generated empty-parameter module import for a model without
constants. Adding the explicit `MAX_READS: 32` bounded safety parameter made the
existing generated import valid; no application, fixture, toolkit dependency or
semantic expectation changed. `native-validation.initial-model.txt` preserves
that parser diagnostic. Only the model was rerun after the raw gates passed.

Final `TestQuintContainerHistoryObserved` passed in **11.485s** (body 11.46s):
**six actual finite traces / 25 macrosteps**, plus **three rejected model-only
bad traces** for an extra local read, context Run before the held range, and a
late withdrawn history effect. Logs are in
`artifacts/container-history/native-model-validation.txt`; per-trace JSON and
reports sit beside the main ledger. The model checks fixed observed
range/context/read/capture and held-history macrosteps. Its `phase` is an internal
order guard, not independently observed application state. Go binds actual
family provenance and withdrawal/publication snapshots; there is no
arbitrary-concurrency, generated schedule or full UI proof. No duplicate pure
execution state machine or additional state/swarm quota was introduced.

The actual actor `container-history-80d29e55e4` passed in **35.8s**, phases 0–14,
46 snapshots, ending at source 10 / plans 3 / compositions 2 / histories 2. The
generic component passed in 1.5s. Final presentation-only display acceptance
`container-history-0bcbb90786/display.json` passed in 7.6s on a separate fresh
fixture; semantic main/capture bytes remain unchanged. Fresh current-208 ownership regressions passed
in 15.9s and 7.0s; these are new runtime executions, not recovered historical raw
replays. The initial main harness empty-`groupBy` normalization diagnostic is
retained separately; neither it nor the observer correction required app changes.

Reproduce from `verification/` with restored pinned dependencies and Quint 0.32:

```sh
export PATH=/workspace/.toolchains/go/bin:$PATH
export GOPATH=/workspace/.go GOMODCACHE=/tmp/goo-module-cache
export GOCACHE=/tmp/goo-go-build-cache-20261023 GOTOOLCHAIN=local GOMAXPROCS=2
export QUINT_BIN=/workspace/goo/node_modules/.bin/quint
export GOO_CONTAINER_HISTORY_LEDGER=/workspace/goo/artifacts/container-history/container-history-8d952431ba/ledger.json
export GOO_CONTAINER_HISTORY_OWNER_LEDGER=/workspace/goo/artifacts/container-history/container-history-9f023bc8ac/ownership.json
go test -run '^TestHegelContainerHistory' -v .
go test -run '^TestContainerHistory(Observed|OwnershipObserved)$' -v .
go test -run '^TestQuintContainerHistoryObserved$' -v .
```

The recorded execution used the initial combined selector, then corrected main
and model, model-only, and the justified signal-hardening main-only check. No
property, owner or successful model campaign was repeated; the main rerun was
required by its new semantic guard and rejecting control. Missing Quint fails rather than
skips. The old `/tmp/goo-quint-208` launcher was lost in the environment reset;
209 uses the restored normal dependency path above.


## Automatic resource defaults (210)

`TestResourceDefaultsObserved` checks the actual native replies against existing
independent OTLP/raw-row, SHA basis, family and all-timestamp history oracles. It
checks exact issued budgets and distinct native source keys, including byte-exact
held usage reuse; four changed controls must fail. Final ledger validation passes
in 1.53s. `TestHegelResourceDefaultWithdrawal` passes eight generated actual-JS-owner
schedules (0.96s); its deterministic unit transport is distinct from the two live
held-response journeys. No duplicate execution state machine or swarm quota.

`TestQuintResourceDefaultsObserved` passes in 10.19s: one actual five-macrostep
trace plus two rejected model-only bad traces (a local source read and a primary
reread during capacity). It uses the initial semantic main ledger; final compact
presentation has a separate raw-validated ledger with the same effect sequence.
This is bounded observed-effect replay, not arbitrary concurrency proof.

```sh
export GOO_RESOURCE_DEFAULTS_LEDGER=/workspace/goo/artifacts/resource-defaults/resource-defaults-86eba9655d/ledger.json
# From verification/, with the pinned Go/Hegel/Quint tools described above:
go test -run '^(TestResourceDefaultsObserved|TestHegelResourceDefaultWithdrawal)$' -v .
export GOO_RESOURCE_DEFAULTS_LEDGER=/workspace/goo/artifacts/resource-defaults/resource-defaults-bc8b259b77/ledger.json
go test -run '^TestQuintResourceDefaultsObserved$' -v .
```

Source/API/native checks from 208/209 remain active; only their historical manual
entrance browser specs are explicit skips, replaced by 210 main/owners/actor.
The generic value-timeline SSR/detached journey remains active. See the
[210 evidence](../docs/evidence/resource-defaults-210.json) for exact runtime
receipts, frame hashes, harness diagnostics and declared limitations.


## Decimal CPU-time rates (211)

`TestHegelDecimalCounterStateSwarm` reuses counter increase/gap/restart/decrease/
duplicate rules under a fractional affine transform with a large offset. Eight
examples configure 20 steps each, independently checking exact delta/rate and
withheld arithmetic for unknown intervals. `TestHegelCPUTimeRecordContextParity`
draws eight exact sub-ms host intervals and compares JS mapping to Go/SQL planning.
Actual combined execution passes in 0.622s; initial no-test setup is excluded.

`TestCPUTimeObserved` independently checks fresh OTLP/raw rows, full identities,
outer and kernel SHA bases, six expected interval cases, exact rational rates,
context AST and raw timestamps/attributes/trace/span IDs, read budgets and complete
9,752-byte unchanged capture. Final hardened pass is 0.12s with seven rejected
controls; no production counter evaluator supplies its expected numerical result.

`TestQuintCPUTimeObserved` validates one actual browser trace / five macrosteps
and rejects one extra-read trace (4.97s). `TestQuintObservedDecimalCounterEpochs`
reuses `model/counter.yaml` with exact integer tenths as model units: actual decimal
evaluator epoch/gap/late-repair steps pass and a restart-crossing rate fails
(10.56s). The shared helper's original integer case passes (9.71s). These finite
models cover declared effects/epochs, not arbitrary decimal concurrency or source
authenticity. Live withdrawal and gap/missing cases are separate browser evidence.

```sh
# From verification/, with the pinned tools/cache settings described above:
export GOO_CPU_TIME_LEDGER=/workspace/goo/artifacts/cpu-time/cpu-time-1bbbd4aa3b/ledger.json
go test -run '^TestCPUTimeObserved$' -v .
go test -run '^TestQuintCPUTimeObserved$' -v .
go test -run '^TestQuintObservedDecimalCounterEpochs$' -v .
go test -run '^TestHegel(DecimalCounterStateSwarm|CPUTimeRecordContextParity)$' -v .
```

The final pinned-profile cumulative-only refusal guard was deployed after browser/
model acceptance. Final source/HTTP checks pass; one real source reexecution of
the original fixed question has identical rows/counters. Browser/model runs were
not repeated for this refusal-only guard. See [evidence](../docs/evidence/cpu-time-211.json).


## Host network throughput (212)

`TestHegelNetworkByteAdmission` draws safe-boundary and fractional raw byte values;
`TestHegelNetworkOwnerSchedules` draws actual JavaScript-owner first-reply/
withdrawal/release schedules. Eight examples each pass in 0.931s. The deterministic
unit transport is distinct from live held-response acceptance. No duplicate
execution state machine or fixed swarm quota was added.

`TestHostNetworkObserved` passes in 0.10s with seven rejected controls. It reuses
independent raw/std-SHA/rational-interval and host-context helpers extracted from
the CPU-time oracle. Both directions, exact six interval cases, common 0–1024
By/s plot scales/unknowns, exact record AST/raw membership, issued source budgets
and complete unchanged 10,082-byte capture are checked. The prior CPU raw oracle
still passes (0.09s); the production rate evaluator is not an expected-value oracle.

`TestQuintHostNetworkObserved` passes in 14.01s: one actual seven-step main trace
plus one rejected bad local-read trace. This validates observed effect ordering
and counts, not arbitrary concurrency. The live closure case (8.9s), ambiguity/
interface case (15.7s) and bounded actor (31.9s, 282 snapshots, phases 0–8) are
separate evidence. All acceptance campaigns passed on their first execution.

```sh
# From verification/, with the existing pinned tools/cache settings:
export GOO_HOST_NETWORK_LEDGER=/workspace/goo/artifacts/host-network/host-network-3daa78a5ba/ledger.json
go test -run '^TestHostNetworkObserved$' -v .
go test -run '^TestQuintHostNetworkObserved$' -v .
go test -run '^TestHegelNetwork' -v .
```

See [evidence](../docs/evidence/host-network-212.json) for actual receipts, exact
source costs, byte-domain limits, frame hashes and declared source/model scope.

Final display follow-up: charts now disclose when the existing 200-point presentation cap omits observations or intervals. A focused 201-interval renderer check verifies the count, retained full result, and unchanged shared scale; both focused Node test files passed (0.311 s). This omission-only branch was added after the successful live campaigns; those campaigns and their screenshots were not rerun.

213 uses `host_disk_test.go` for Hegel byte-domain admission and existing network
shared-owner generated schedules. `host_disk_live_test.go` independently checks
actual disk ledger raw facts, rational intervals, shared scale, contextual records,
capture bytes and source POST costs. `model/host_disk.qnt` and `.yaml` validate
one actual seven-step effect trace and reject an added local read. Shared
`hostRateRaw` derives clipped/omitted pair intervals from recorded bounds, with
fixed fixture reset/epoch cases; this is a finite oracle, not arbitrary counters.

Run with `GOO_HOST_DISK_LEDGER=/absolute/path/to/ledger.json` and
`QUINT_BIN=/absolute/path/to/quint` using:

```sh
go -C verification test -run '^(TestHostDiskObserved|TestQuintHostDiskObserved)$' -v .
```

Accepted package3.805 s: disk.17 s, prior CPU.16 s and network.17 s, Quint3.27 s.
The bounded Bombadil actor covers staging/retained Back; main Playwright executes
actual records and capture. See [storyboard](../journeys/213-host-disk-storyboard.md).

214 adds `host_filesystem_test.go`: eight-example Hegel stock-domain/order/decrease
and actual paired-owner withdrawal properties. `host_filesystem_live_test.go`
independently reconstructs finite unique-timestamp stock values/epochs/freshness
and latest states, exact host-wide Query AST and membership, capture bytes and
issued POST budgets. Eleven changed controls reject; missing/zero/absent cases
are separately exercised by actual browser journeys. `model/host_filesystem.qnt`
and `.yaml` validate one actual seven-step trace and reject one local reread.

Set `GOO_HOST_FILESYSTEM_LEDGER=/absolute/path/to/ledger.json` and
`QUINT_BIN=/absolute/path/to/quint`, then run:

```sh
go -C verification test -run '^(TestHostFilesystemObserved|TestQuintHostFilesystemObserved)$' -v .
```

Accepted raw 0.16 s/Quint 2.30 s, package 2.479 s. The initial observer expected atNS
in chart points; existing timelines encode a point as fromNS=toNS. This observer
correction needed no app change/live rerun. The Bombadil actor covers native stock
Run and retained Back; main Playwright executes host context and capture.

215 adds `filesystem_utilization_test.go`: original fraction admission and generated
actual nested-owner schedules (eight examples each; 0.416 s). The schedule driver
exercises response headers/body versus child close, parent close, scope withdrawal,
disposal and mount switches while retaining byte evidence. A missing helper import
in the first harness extraction was fixed, with focused UI and property checks.

`filesystem_utilization_live_test.go` independently reconstructs finite raw gauge
values/freshness/identity and reuses the independent byte-stock oracle. It checks
separate scales, reported 0.625 instead of the unrelated byte-number division 0.375,
full capture bytes and issued POST costs. Nine changed controls reject. The
`model/filesystem_utilization.qnt`/`.yaml` binding accepts one actual seven-step
trace and rejects an extra local read. Separate browser/Hegel cases cover missing,
invalid, ambiguous and withdrawn results; this is not exhaustive state coverage.

Set `GOO_FILESYSTEM_UTILIZATION_LEDGER=/absolute/path/to/ledger.json` and
`QUINT_BIN=/absolute/path/to/quint`, then run:

```sh
go -C verification test -run '^(TestFilesystemUtilizationObserved|TestQuintFilesystemUtilizationObserved)$' -v .
```

Accepted raw 0.11 s/Quint 2.11 s, package 2.233 s.

216 is a UI-only round. Existing network/filesystem/nested Hegel owner properties
pass eight examples each (1.391 s). `host_controls_live_test.go` validates every
actual native result using prior independent raw-profile helpers, then binds nine
plot keys to exact plan questions and checks point/time/state/unit/domain/coverage
parity, full capture and issued read budgets. Six changed controls reject.
`model/host_controls.qnt`/`.yaml` validate nine actual main steps and reject a local
read; main ends at14 issued source POSTs, while the separate Bombadil filesystem
workflow ends at9. Neither model proves arbitrary concurrency or source authenticity.

Set `GOO_HOST_CONTROLS_LEDGER=/absolute/path/to/ledger.json` and
`QUINT_BIN=/absolute/path/to/quint`, then run:

```sh
go -C verification test -run '^(TestHostControlsObserved|TestQuintHostControlsObserved)$' -v .
```

Accepted raw 0.18 s/Quint 2.19 s, package 2.379 s. The first browser check exposed
a second inspection step inside Evidence; direct local lazy attribute mounting
fixed it, and the revised journey passed. Root Go/API/backend behavior is unchanged.

### Record environment propagation — 250

`record_environment_flow_test.go` exercises real Query/Tail/normalization
constructors: 200 Hegel cases and nine bounded observed Quint traces (three valid
scopes and six dropped-selector/changed-policy controls). The model is
`model/record_environment_flow.qnt`; this is constructor conformance, not live
source validation or exhaustive model checking. Run from this module with the
usual Go/cache setup and `QUINT_BIN` pointing to the root `node_modules/.bin/quint`:

```sh
go test -run '^(TestHegelRecordEnvironmentFlow250|TestQuintObservedRecordEnvironmentFlow250)$' -count=1 -v .
```

The real source, tail, capture/reopen and freeze checks are in journey 247.

## Native interval histograms272

`TestHegelCanonicalNativeHistogramParity` and
`TestHegelCanonicalNativeHistogramMalformed` generate 100 actual measurement
results, project one evaluated interval through the Go and JS constructors and
compare the complete canonical DTO. They cover s/ms, exact binary64 bounds
(including subnormal/maximum finite values), empty layouts, known-zero and
uint64-maximum counts, cumulative increments and malformed descriptor/scope data.
`TestCanonicalNativeHistogramEvaluatedRefusals` runs six actual evaluator
unknown cases: missing values, gap, decrease, changed layout, changed epoch and a
clipped boundary. A known interval remains usable despite another interval's gap.

```sh
cd verification
go test -run 'TestHegelCanonicalNativeHistogram|TestCanonicalNativeHistogramEvaluatedRefusals' -count=1
```

`journeys/272-native-histogram.spec.js` uses real OTLP delta/cumulative exports,
local shared-chart/table inspection and Saved reopening. It writes the observed
seven-step trace under `artifacts/scoped-272/model-trace.json`; the matching Quint
check rejects seven altered traces and an unfinished prefix. `ModelSmoke` is a
separate generated smoke case, not a substitute for that observed trace.
Set `GOO_NATIVE_HISTOGRAM_BOMBADIL=1` to exercise Saved known/table/zero/unknown
transitions with zero POST requests. Documentation frames show the selected chart
or diagnostic directly. Retain compact trace/ledger/summary; successful raw
campaign screenshots and disposable isolated capture stores can be removed.

## Native fixed-time histogram projections — 273

`native_histogram_time_contract_test.go` generates 100 actual measurement/evaluator
cases and compares lazy Go/JS selected-time-bucket DTOs. Coverage includes declared
width greater than per-export gap, exact nanosecond anchors, short final windows,
delta/cumulative increments, known-zero reasons and malformed source/scope policy.
Six actual evaluator cases verify refusal of missing values, boundary crossings,
layout changes, incomplete windows, clipped question boundaries and reset data.
The deterministic null-reasons control rejects malformed observed metadata.

`journeys/273-native-time-histogram.spec.js` ingests actual OTLP exports and records
local selected/table/zero/unknown/final/Saved effects. Its observed Quint ledger
requires exact width/index/span facts; ten altered traces and an unfinished prefix
must fail. `GOO_NATIVE_HISTOGRAM_TIME_BOMBADIL=1` enables the Saved 30-second campaign
covering all six local inspection states with zero POSTs. Explicit captures and
independent QA requests are separate from the browser measurement-effect ledger.
Keep only compact ledgers/model trace/campaign summary under `artifacts/scoped-273`.

## Captured native histogram comparisons274

`native_histogram_comparison_contract_test.go` drives actual native evaluation and
`CompareHistogramWindows`, compares Go and browser held pair constructors, and
checks the compact metadata emitted by actual `CompareEvidence`. The campaign
includes independent windows/clocks, delta/cumulative exports, exact binary64
bounds, large counts and malformed/withheld inputs. A two-stream case confirms
that existing whole-comparison withholding is not bypassed by a known local row.

Run the focused contracts and model smoke from this module:

```sh
go test -run 'Test(HegelCanonicalNativeHistogramPair|CanonicalNativeHistogramPairWholeComparisonWithheld|QuintNativeHistogramPairModelSmoke)' -count=1
```

The real journey is `journeys/274-native-histogram-comparison.spec.js`; set
`GOO_NATIVE_HISTOGRAM_PAIR_BOMBADIL=1` to run its Saved browser campaign. It uses
real OTLP→ClickHouse measurements, existing capture/document comparison controls,
local count/share switches and immutable saved comparison reopening. The observed
Quint ledger has a separate required-input test with
`GOO_NATIVE_HISTOGRAM_PAIR_LEDGER=.../model-trace.json`. Mutants and an unfinished
prefix must fail. These effect claims concern browser source requests after
capture setup; explicitly saving captures remains a separate source operation.
Keep compact model/ledger/campaign summaries and documentation frames, then remove
successful raw campaign artifacts and the disposable isolated capture store.

### Optional saved-view findings —293

`GOO_ATTACHMENT_BOMBADIL=1 playwright test journeys/293-preserve-attachment.spec.js --workers=1`
runs the isolated generic Go server against the real OTLP/ClickHouse lab. One
explicit Run precedes source-free disclosure, retained-child/Back, stale-control,
fresh-Save and pending-destination checks. Exact saved IDs and finding text must
survive into two explicitly published investigation revisions. The independent
Bombadil campaign completes only after observing its exact card and stored
revision, with zero telemetry reads.

The nine-step observed Quint replay is
`GOO_PRESERVE_ATTACHMENT_LEDGER=../artifacts/attachment-293/model-trace.json go test -run TestQuintPreserveAttachmentObservedBrowserLedger -count=1`
from this module. Six corrupted observations and an unfinished prefix must fail.
The actual JavaScript identity helper has direct frontend tests; no duplicate Go
implementation is used as a property oracle. Keep compact ledgers/results and the
three generated storyboard frames; discard successful raw campaign/store copies.

## Connected responder journey — 294

Run `playwright test journeys/294-responder-flow.spec.js --workers=1` from the
repository root against the local OTLP/ClickHouse lab. The isolated generic Go
server starts without seeded saved definitions or captures. The browser authors
the scope, grouping, optional measures, capture, comparison and saved definition.
Fixture ingestion/readiness polling is separate from browser request accounting.
The recorded budget counts HTTP operations, not physical ClickHouse reads inside
subscriptions or capture evaluation. See the 294 storyboard for completed outcomes.

The existing focused-root Hegel property and 286 observed Quint/Bombadil campaign
remain the semantic/lifecycle checks for the unchanged root derivation. New measure
controls are checked against real before/after browser requests and refusal outcomes,
without introducing a duplicate query planner or model.

## Contextual comparison discovery — 295

`GOO_CONTEXTUAL_COMPARISON_BOMBADIL=1 playwright test journeys/295-contextual-comparison.spec.js --workers=1`
from the root runs the unseeded Activity-to-captured-comparison journey and an
independent 30-second external-driver campaign. Native disclosure opening/closing,
explicit measure routing and baseline choice must not acquire evidence. A delayed
catalog result cannot overwrite a newer title search. The sole picker moves among
aggregate, comparison and staged/settings contexts without creating a second owner.

Bombadil removes a configured comparison, uses the actual capture picker, then
explicitly prepares the reference again. Completion requires observing canonical
counts of 2 and 3, with one Explore request, at most two comparisons, no writes and
at most one picker. Existing 290/291 observed Quint regressions retain the semantic
comparison checks; this UI relocation introduces no duplicate query planner/model.
Retain the compact ledger/campaign summary and four storyboard frames; remove
successful raw capture-store/campaign copies.

## Authorable template binding — 296

From the root, run
`GOO_AUTHORED_TEMPLATE_BOMBADIL=1 playwright test journeys/296-authored-template.spec.js --workers=1`.
The isolated generic server starts without saved resources; real OTLP database-client
fixtures drive native authoring, existing-catalog inspection, a different destination
grouping, stale-preview refusal, configuration-only application and save/reopen.
The main HTTP budget includes two service-overview Explore requests plus four
explicit population Runs and three view saves. No telemetry is read by template
preview or Apply. An unrelated sticky trail is hidden only in the applied-frame
screenshot capture style.

In this module, run
`go test -run 'TestHegelAuthoredTemplate|TestQuintAuthoredTemplateModelSmoke' -count=1`
for 100 generated cases over the actual Go expansion/browser protocol and the
sixteen-step lifecycle's six corrupt traces plus unfinished-prefix refusal.
Replay the real browser observations with
`GOO_AUTHORED_TEMPLATE_LEDGER=../artifacts/template-296/model-trace.json go test -run TestQuintAuthoredTemplateObservedBrowserLedger -count=1`.
The external-driver campaign observes a real Bars→Table/p95 application over target
rows. Its fetch wrapper delegates unchanged and counts write methods, avoiding a
false write count for catalog GETs. Keep compact ledgers/API observations/campaign
summary and four storyboard frames; discard successful raw capture-store/campaign
copies. Main fixture setup/polling is excluded from browser accounting.

## Supplied record lists — 297

From the root, run
`GOO_RECORD_LIST_BOMBADIL=1 playwright test journeys/297-record-list.spec.js --workers=1`.
The main journey authors a List through real discovered DB services and the existing
view/template catalog, then checks qualified values, native lazy Details, selection
refusal, old-table DOM retirement, independent paging and save/reopen. A separate
actual-OTLP log fixture uses a seeded configuration to test serialized attributes,
detached properties, missing/empty states and withdrawal of forged page metadata.
It is not presented as a second unseeded authoring journey.

Run `go test -run 'TestHegelRecordListDeclarationsAndSuppliedPages|TestQuintRecordListModelSmoke' -count=1`
in this module. Hegel exercises 50 valid and 50 refused cases against actual Go
record declarations/template expansion and JS record display/page admission; no
parallel record validator is used as an oracle. Replay the actual 21-step browser
ledger with
`GOO_RECORD_LIST_LEDGER=../artifacts/record-list-297/model-trace.json go test -run TestQuintRecordListObservedBrowserLedger -count=1`.
Six corrupted ledgers and an unfinished prefix must fail.

The independent external-driver campaign requires actual List→Details→Table→List,
then one explicit page read with three rows at offset 100 and one open supplied
Details pane, while the aggregate identity stays held. Its budget is one Explore,
one page request and zero writes. The selected p95 header and value are checked in
the initial viewport; all remaining fields and snapshot guarantees remain intact.
Keep compact results and three generated frames, remove successful raw stores and
campaign directories. Fixture readiness polling is separate from browser accounting.

## Shared Table/List interactions — 298

The actual selection helper is exercised with 100 Hegel state/swarm cases covering
page positions (including duplicate occurrences), the 20-observation cap,
submission/busy locks and revision retirement. Run from the repository root:

```sh
go -C verification test -run '^(TestHegelRecordInteractionSelectionStateSwarm|TestQuintRecordInteractionsModelSmoke)$' -count=1 -v .
GOO_RECORD_INTERACTIONS_BOMBADIL=1 playwright test journeys/298-record-interactions.spec.js
GOO_RECORD_INTERACTIONS_LEDGER="$PWD/artifacts/record-interactions-298/model-trace.json" go -C verification test -run '^TestQuintRecordInteractionsObservedBrowserLedger$' -count=1 -v .
```

Use the configured Go/Node toolchains and local OTel/ClickHouse lab as in the
neighboring journey instructions. The native journey uses independently observed
Keep results and source requests, including a gated real response, retired mounts,
source-free Back and exact live/capture index mapping. The observed Quint ledger
rejects corrupted read/page/write/selection/presentation state and unfinished runs.
The external Bombadil actor must reach selection, Keep, Table/List changes,
explicit paging and inspection under the bounded read/write budget. Public List
SSR/detached use remains a separate passive component contract. Keep compact
results and documentation frames; discard successful raw campaign/store copies.

## Time-aware reusable templates — 299

The generated checks execute actual Go expansion and browser declaration
validation, including 50 valid bindings and 50 acquisition refusals. Source and
destination interval widths must match before the specimen query is replaced;
hidden/complete-only settings do not relax measure or interval-count admission.

```sh
go -C verification test -run '^(TestHegelTimeTemplateTargetBinding|TestHegelTimeTemplateAcquisitionRefusals|TestQuintTimeTemplateModelSmoke)$' -count=1 -v .
GOO_TIME_TEMPLATE_BOMBADIL=1 playwright test journeys/299-time-aware-template.spec.js
GOO_TIME_TEMPLATE_LEDGER="$PWD/artifacts/template-299/model-trace.json" go -C verification test -run '^TestQuintTimeTemplateObservedBrowserLedger$' -count=1 -v .
```

Use the configured local Go/Node/Quint toolchains and OTel/ClickHouse lab. The real
native journey authors timing in one discovered DB service, rejects missing and
mismatched destination intervals without telemetry reads, explicitly configures and
runs the destination, then applies/paginates/saves/reopens without importing source
scope. The 22-step observed model rejects seven corrupted ledgers and an unfinished
prefix. The external actor independently applies the saved template and pages while
holding the timeline basis, with one Explore, one expansion, one page and no writes.
Keep compact ledgers and actual documentation frames, not successful raw campaign
or duplicate store copies. See the [storyboard](../journeys/299-time-aware-template-storyboard.md).

## Comparison templates with a destination baseline — 300

```sh
go -C verification test -run '^(TestHegelComparisonTemplateDestinationBinding|TestHegelComparisonTemplateRefusals|TestQuintComparisonTemplateModelSmoke)$' -count=1 -v .
GOO_COMPARISON_TEMPLATE_BOMBADIL=1 playwright test journeys/300-comparison-template.spec.js
GOO_COMPARISON_TEMPLATE_LEDGER="$PWD/artifacts/template-300/model-trace.json" go -C verification test -run '^TestQuintComparisonTemplateObservedBrowserLedger$' -count=1 -v .
```

Use the pinned local Go/Node/Quint toolchains and OTel/ClickHouse lab. Fifty valid
and fifty refused generated cases execute both actual Go expansion and JS handoff.
The native journey creates both captures through the UI, authors a comparison,
changes service/grouping, refuses missing input, explicitly rejects a wrong-root
capture on Prepare, retires an old metadata reply and applies/verifies the chosen
destination baseline. Apply performs no capture-content or telemetry read. The
21-step observed model rejects eight corrupted traces and an unfinished prefix.

The Capture → Explore path checks fresh controls over the exact held aggregate
with no read, including refusal of reattached old controls. A separate gated real
Keep checks paused selected/submitted state across Saved → Explore and deliberate
page replacement, with no intent retry or old-response paint. The independent
external actor finishes with the chosen baseline, exact 102→103 counts and held
page-100 comparison, bounded requests, zero writes and zero specimen-capture reads.
Retain compact summaries and the three actual documentation frames; remove
successful raw campaign and duplicate store copies. See the
[storyboard](../journeys/300-comparison-template-storyboard.md).

## Supplied-span timing records — 301

```sh
go -C verification test -run '^(TestHegelSuppliedWaterfallGeometryAndDeclarations|TestHegelSuppliedWaterfallAdmissionRefusals|TestQuintSuppliedWaterfallModelSmoke)$' -count=1 -v .
GOO_SUPPLIED_WATERFALL_BOMBADIL=1 playwright test journeys/301-supplied-span-waterfall.spec.js
GOO_SUPPLIED_WATERFALL_LEDGER="$PWD/artifacts/waterfall-301/model-trace.json" go -C verification test -run '^TestQuintSuppliedWaterfallObservedBrowserLedger$' -count=1 -v .
```

Use the configured local Go/Node/Quint toolchains and OTel/ClickHouse lab. One
hundred generated cases exercise actual geometry and Go/JS declaration admission,
including ambiguous/missing/cyclic parents, exact ns, common-scale translation and
original indexes. The native journey uses real multi-trace spans, Keeps a visually
reordered parent at original page index one, inspects with the keyboard, explicitly
expands to another service, and preserves kind/query through template reuse and
paging with held measurements. No saved definition is API-seeded in that journey.
The 15-step observed model rejects seven mutants and an unfinished prefix.

A separate supplied-data lane starts from an actual response, explicitly adds
synthetic invalid timing/identity values and tests SSR/detached/8-field admission,
inert slots and replacement withdrawal without source authority. Bombadil must
finish explicit Run, view changes, Keep, paging and Inspect with held timing, one
Explore/one page/one Keep and zero other writes. Native desktop/375 px checks
reject horizontal overflow and nested controls; computed styling rejects leaked
card chrome. Keep compact results and three actual bounded frames, not successful
raw campaign/store copies. See the [storyboard](../journeys/301-supplied-span-waterfall-storyboard.md).


### Records-only saved views — 302

`journeys/302-record-only.spec.js` records the real native workflow; enable its
optional campaign with `GOO_RECORD_ONLY_BOMBADIL=1`. The standalone driver is
`bombadil/record-only.ts`. The observed step ledger is supplied with
`GOO_RECORD_ONLY_LEDGER` to `record_only_ledger_test.go`, which validates
`model/record_only_302.qnt` and rejects altered reads and unfinished prefixes.
`record_only_property_test.go` checks actual Go/JavaScript admission and reuse
with Hegel, including grouping preservation and unsupported-role refusals.
See the [storyboard](../docs/journeys/302-record-only-views.md).


### Trace inspector → editable records view — 303

`journeys/303-trace-as-view.spec.js` exercises real cross-service OTLP data and
native nested, typed-environment root, and Activity handoffs. Its observed ledger
is passed through `GOO_TRACE_VIEW_LEDGER` to `trace_view_ledger_test.go`, replaying
`model/trace_view_303.qnt` with corrupted and unfinished negative controls.
`trace_view_property_test.go` checks actual Go/JavaScript configuration agreement,
fixed bounds, exact trace identity and environment-policy preservation with Hegel.
The handoff is app-owned navigation; existing record component/Bombadil campaigns
retain responsibility for passive display contracts.
See the [storyboard](../docs/journeys/303-trace-as-view.md).


### Grow raw records into a breakdown — 304

`journeys/304-add-breakdown.spec.js` exercises the actual Activity/typed-environment
entry, raw records, explicit Add breakdown staging, full Run, count comparison,
ordinary Save/reopen/reuse, and preserved span-waterfall grouping. Its observed
ledger replays the bounded 304 model with corrupted and unfinished controls;
transition properties compare actual JavaScript configuration to Go admission.
Existing record display campaigns retain their passive component contracts.
See the [storyboard](../docs/journeys/304-add-breakdown.md) for exact commands.


### Portable YAML view definitions — 305

`journeys/305-portable-view.spec.js` authors/export-downloads a real view in one
store, imports it into a fresh empty store through preview and existing Save, then
checks explicit original-question Run and destination presentation reuse. Its
observed transport ledger validates source-free encode/decode/import steps with
negative controls; an extra held real-decode response checks close/reopen retry
and stale-preview retirement outside the main budget. Fifty Hegel cases cover
actual Go canonical YAML roundtrip, independent mutable output, supported flat/
composed forms, typed scope and malformed transport. Backend Go/API fixtures own
strict parser/refusal and code-managed-example checks. See the
[storyboard](../docs/journeys/305-portable-view.md) for exact commands.


### Repository → CLI → catalog — 306

`journeys/306-view-cli.spec.js` executes the actual compiled CLI on the checked
repository file before starting a product server, rejects duplicate YAML against
an HTTP tripwire, then imports a reviewed scoped copy into an empty catalog.
The browser verifies explicit Open/Run and destination template reuse. The observed
CLI/browser ledger in `view_cli_ledger_test.go` checks `model/view_cli_306.qnt`
with altered-count/scope and unfinished-prefix controls. Existing codec properties
remain the AST authority; Go CLI tests cover transport/receipt bounds and actual
store identity. See the [storyboard](../docs/journeys/306-view-cli.md).


### Authored cohort continuity — 307

`journeys/307-authored-cohorts.spec.js` uses real log groups, record paging and
structured-field staging to compare authored count selections with held parent
and independently read remainder. The observed ledger in
`authored_cohort_ledger_test.go` checks `model/authored_cohort_307.qnt` with altered
read/write/scope and unfinished-prefix controls. Existing facet/partition Hegel
properties exercise actual JavaScript planners against Go predicate membership.
A separate injected rest-read failure proves no false pair/automatic retry, then
explicit actual-read recovery. Go HTTP fixtures separately validate the expanded
count-cohort response through OpenAPI and shared JS admission, including empty,
diagnostic and duration-summary cases. See the
[storyboard](../docs/journeys/307-authored-cohorts.md).

## Atomic loaded-match selection — 325

`TestHegelLoadedMatchSelectionAtomic325` checks 30 generated command sequences
against an independent union oracle. It covers original hidden/evicted selections,
exact 20/21 limits, duplicate identity versus derived size, expiry, malformed and
mixed ownership, clone failure, detached planning, immutable inputs and full object
identity on refusal. `TestHegelHeldFindState324` remains the Find/state regression.
Run both from this module with the configured Go/Hegel environment:

```sh
go test -run 'TestHegel(LoadedMatchSelectionAtomic325|HeldFindState324)$' -count=1 -v
```

The [native storyboard](../docs/journeys/325-select-loaded-matches.md) separately
checks real OTLP logs/spans, paused-only and stale controls, keyboard focus, exact
original Keep references and source budgets. The bounded Bombadil specification
`bombadil/loaded-match-selection.ts` uses a genuine UI-saved Activity view with
fresh real records. Require all phases through verified phase 8, one explicit tail
and zero writes; process exit zero alone is insufficient. Fixtures/readiness reads
are separate from the page ledger. See [validation](../VALIDATION.md) for results.

## Kept observation → staged trace view — 327

`TestHegelKeptTraceContinuation327` generates 30 cases using actual Go-validated
kept-tail, kept-result-page and kept-saved-capture receipts. Both members of each
receipt produce 180 views admitted by Go view validation/compilation. The oracle
checks per-occurrence versus fixed page bounds, five environment representations,
namespace presence, exact trace-only Waterfall scope, omitted original filters,
invalid IDs/indices/scope and detached input/output ownership.

```sh
go test -run '^TestHegelKeptTraceContinuation327$' -count=1 -v
```

Focused frontend tests cover inspector cache renewal, stale member actions,
retained focus and irreversible per-visit return leases. The
[native task](../docs/journeys/327-kept-trace-continuation.md) independently checks
real OTLP, catalog reopening, exact source questions and immutable custody,
source-free staging, zero-IO completed-read return and cancellation/late response
refusal. A pending-read return may send only its original query-cancellation
control POST; it must not reread telemetry or kept contents/catalogs.
Existing GET retention-configuration and GET recipe-definition metadata during
view setup are counted separately; neither is a telemetry or stored-evidence
read. POST recipe planning remains outside that exception. The bounded actor in
`bombadil/kept-trace-view.ts` must reach verified phase 6 with exactly one source
page, zero kept/catalog reads and zero writes after instrumentation. Initial
receipt opening is separate. See [validation](../VALIDATION.md) for actual results.

## Kept log → surrounding logs — 328

`TestHegelKeptLogContext328` reuses the actual Go-valid receipt fixture with 327's
trace-continuation regression. It checks log-only context without trace identity,
per-member versus fixed page bounds, independent clipped radius calculations,
exact reported service/namespace and environment, original-filter omission,
namespace absence/empty/value distinctions and invalid/unknown reporting refusal.
Both paths retain their existing Go view/query validation and compilation checks.

```sh
go test -run '^TestHegelKept(TraceContinuation327|LogContext328)$' -count=1 -v
```

The [native journey](../docs/journeys/328-kept-log-context.md) independently
exercises real OTLP namespace distractors, explicit source acquisition, trace
coexistence and unchanged kept custody/retained return. Metadata setup GETs and
pending-read cancellation control remain separate from source/custody reads.
`bombadil/kept-surrounding-logs.ts` starts at a genuine kept receipt; require
verified phase 6, exactly one source/page read and zero kept/catalog reads or writes
after instrumentation. Initial stored opening is separate. See
[validation](../VALIDATION.md) for actual outcomes and limits.

For a focused driver retry before pruning native artifacts, set
`GOO_KEPT_CONTEXT_ACTOR_ONLY=1` for the 328 journey. This requires the genuine main
summary, capture store and original source records; it does not seed new receipts
or create another fixture/Keep. The normal journey still creates real OTLP inputs
and UI-kept receipts. Document focused replay results separately from a combined
journey invocation. Temporary stores are removed after review, so rerun the normal
journey to create fresh replay inputs after cleanup.


## Shared qualified surrounding-context planner — 329

The existing 328 Hegel property now compares the direct Discovery planner with
the kept adapter. Together with 327 it checks sixty generated cases and admits
900 views through Go validation/compilation (720 surrounding, 180 trace). Radius
variants use 1, 30 and 300 seconds; separate offset-100 queries compile without
pretending that an initial ExplorationView can start on a later page. Exact
namespace presence, typed environment, clipping, detached inputs and invalid
reporting refusal are checked independently. Compilation is not SQL execution.
See the [review](../docs/reviews/SURROUNDING_CONTEXT_ARCHITECTURE_329.md) and
[real source journey](../docs/journeys/329-qualified-log-context.md).


## Kept content search — 330

`TestKeptContentSearchProperties330` generates twenty catalogs through public
Freeze/KeepRecords admission. Its independent membership oracle checks both
signals, literal punctuation/Unicode/whitespace, admitted fields, matching-record
multiplicity, first-member/field witnesses, bounded continuation and query-binding
negative controls. Run with `go -C verification test -run '^TestKeptContentSearchProperties330$' -count=1 .`.
The [native journey](../docs/journeys/330-kept-content-search.md) uses genuine
OTLP and UI Keeps; `GOO_KEPT_CONTENT_BOMBADIL=1` enables the thirty-second catalog
campaign. Completion must observe actual search DTOs and exact receipt opening,
with zero source reads or custody writes after instrumentation. Exit zero alone
is insufficient. See [contract](../docs/KEPT_CONTENT_SEARCH.md).


## Matching kept member and route visit — 331

`TestHegelKeptMatchNavigation331` drives the actual captures owner through
`fixtures/kept-route-331.mjs`, with passive rendering/transport mocked. Generated
scenarios exercise duplicate events, pending hints, explicit retries, fresh visits,
abort-insensitive completions and refused inspection. Mutation controls remove
same-ID sharing and late-result admission, and must fail. Browser focus, genuine
receipt verification and custody/source accounting belong to the
[native journey](../docs/journeys/331-kept-matching-record.md), including its
thirty-second actor. See [contract](../docs/KEPT_MATCH_NAVIGATION.md).


## Capture route and campaign admission — 332

`TestHegelCaptureRoute332` and `TestHegelKeptMatchNavigation331` exercise actual
capture adapters with passive rendering/transport doubles. Run them together:
`go -C verification test -run '^TestHegel(CaptureRoute332|KeptMatchNavigation331)$' -count=1 .`.
The expanded capture fixture includes Activity-origin Save departure/ABA and
original requested attachments, separately from GET/Refresh admission. Mutation
controls must reject unsafe joining, late reads, Save authority and queued
HashChangeEvent retirement. It does not establish native browser focus or source
execution; those belong to the [real journey](../docs/journeys/332-capture-route.md).

All shared Bombadil finish calls now require positive trace observations and no
recorded violations. Optional named/model selectors identify the expected extractor;
journeys retain their own completion/result/IO checks. See
[campaign admission](../docs/CAMPAIGN_ADMISSION.md) for the stable result shape and
the distinction between process `exited` and a completed task.


## Activity previous-window composition — 333

`TestHegelActivityWindowComparison333` exercises the actual exported entry planner
and existing checked builders, then validates/compiles both questions in Go.
Thirty cases cover exact clocks, namespace predicates, typed scope, detached inputs,
phase/dirty/active refusal and loaded-count irrelevance. Compile admission is not
source execution. Run `go -C verification test -run '^TestHegelActivityWindowComparison333$' -count=1 .`.
The [native journey](../docs/journeys/333-activity-window-comparison.md) supplies
ordinary OTLP populations and retained Activity behavior; its actor requires the
expected model snapshots and its own verified completion through shared admission.

## Fixed-question presentation — 358

`TestHegelFixedQuestionEditor358` runs forty schedules through the actual local
presentation helper and question Session, with independent phase/read/lease/raw
draft and receipt checks. `TestQuintFixedQuestionProtocol358` exercises the actual
generated wrapper before browser work. `TestQuintFixedQuestionObserved358` requires
`GOO_FIXED_QUESTION_358_REPORT` pointing to the final genuine journey summary;
without it, that explicit observed test skips rather than claiming validation.
The required native gate sets it and passes with zero skips.

The observed adapter admits fourteen real facts and six corrupted-report controls,
then validates the display/read protocol against `model/fixed_question_358.yaml`.
Whole-query/data/draft admission and viewport geometry remain separate claims.
`bombadil/fixed-question358.ts` requires visible positive completion and two exact
reads; retained screenshot-driver output is not a substitute for actual result
frames. See [validation](../VALIDATION.md) and the
[storyboard](../docs/journeys/358-fixed-question-presentation.md).

## Captured span-page waterfall — 360

`TestHegelSavedWaterfall360` exercises the actual saved-page controller/admission
and passive timing model with an independent Go BigInt/identity/parent/scale
oracle and forty state/swarm schedules. Mocked record-result ports observe owner
commands; the native journey proves the real component and inspector.
`TestQuintSavedWaterfallProtocol360` runs the actual generated wrapper before
browser work. Required observed replay uses `TestQuintSavedWaterfallObserved360`
with `GOO_SAVED_WATERFALL_360_REPORT` set to the genuine final summary. Without that
explicit report, the observed test skips; the required native gate passes with
zero skips. Two actual nine-fact protocols and six corruptions check stored page
authority while separating capture-store GETs from telemetry reads.

`bombadil/captured-span-waterfall360.ts` requires visible positive exact-occurrence
completion without telemetry or writes. Compare original raw records separately
from typed display text: numeric-looking strings are deliberately quoted, and
ClickHouse-backed rows expose `SpanAttributes`. The independent raw SQL helper
retains its 101-row limit; use a full COUNT and bounded page query rather than
raising that limit or counting a returned page as a population total. See
[validation](../VALIDATION.md) and the
[storyboard](../docs/journeys/360-captured-span-waterfall.md).

## Retained span-page comparison — 361

Full UI, Hegel, native/observed-model and positive actor checks pass; see the
validation record for exact timings, current frames and bounded layout claims.
`TestHegelRetainedComparison361` drives forty schedules through the actual local
comparison owner with mocked passive ports. An independent raw Go oracle checks
supplied-page timing, grouping and original-row alignment against the existing
Go/JS comparison kernel. The fixture checks frozen operands versus current
candidate, replacement/clear, exact stored side locations, retained return and
retired actions without telemetry. Mocked ports do not prove browser focus or
actual stored-page acquisition.

```sh
go -C verification test -run '^Test(HegelRetainedComparison361|QuintRetainedPageComparisonProtocol361)$' -count=1 .
```

`TestQuintRetainedPageComparisonProtocol361` runs the generated wrapper before
browser work. Required observed replay uses
`TestQuintRetainedPageComparisonObserved361` with
`GOO_RETAINED_PAGE_COMPARISON_361_REPORT` pointing to the genuine final summary.
Without that explicit report the observed test skips, rather than establishing
acceptance. Its adapter admits eighteen actual visit facts and six corrupted
reports, separating stored-page GETs from zero telemetry reads and retaining
independent receipts, raw rows, clocks, opaque cursors and capture bytes.

`bombadil/retained-page-comparison361.ts` must reach positive visible completion;
process exit alone is insufficient. The genuine journey compares a final 20-row
stored page with a separate 100-row page, reopens each exact side for 360's local
Inspect and returns to the unchanged applied pair. Current capture/page changes
cannot silently recompute it. These whole pages are not complete traces. See
[contract](../docs/RETAINED_PAGE_COMPARISON.md),
[storyboard](../docs/journeys/361-retained-page-comparison.md) and
[validation](../VALIDATION.md) for execution status and bounded claims.

## Current RPC capability parity — 362

Main Go/UI, generated, native/observed-model and positive actor checks pass. Generated checks
exercise pure planner semantics; existing mutable discovery/execution owners stay
unchanged. Independent shape/coverage and cross-surface checks remain separate
from browser source accounting. `TestHegelRPCCapability362` generates forty
independent raw shape/coverage and cross-surface planning cases, including input
and emitted-definition identity; it is not a state/swarm ownership claim.

```sh
go -C verification test -run '^TestHegelRPCCapability362$' -count=1 .
```

`measurements.TestCurrentRPCDiscoveryCapability` exercises real discovery-row
admission for seconds/milliseconds and delta/cumulative metadata. It preserves
exact bindings and missing/empty/`_OTHER`/reported method coverage, including absent
preview observations. `TestCurrentRPCShapeDoesNotGrantEligibility` proves a shape
match alone cannot grant generic execution eligibility and rejects wrong metric,
kind and unit recognition. These source tests do not establish evaluated values
or producer conformance.

The required observed checker is `TestQuintCurrentRPCCapabilityObserved362`, using
`GOO_CURRENT_RPC_CAPABILITY_362_REPORT` pointing to the genuine final summary. Its
six native facts distinguish stage, discovery, capability inspection, pure package
planning, explicit Run and retained return. Separate capture and telemetry-refused
frozen reopening check existing custody without inventing another discovery
state machine. Capture is an independent source read, not an archive of the
displayed result. Do not count a metadata-only card opening as a new measurement
or infer native population from span witnesses.

`bombadil/rpc-capability362.ts` requires positive visible exact histogram completion,
not process exit alone. The genuine
[journey](../docs/journeys/362-current-rpc-capability.md) uses separate current
delta/cumulative streams, optional method labels and wrong-shape controls;
`GOO_RPC_CAPABILITY_BOMBADIL=1` and `GOO_VERIFY_QUINT=1` enable its actor and required
observed gate with `GOO_GENERIC_BINARY` set to the reviewed binary. See
[contract](../docs/RPC_CAPABILITY_PARITY.md) and [validation](../VALIDATION.md) for
execution status, exact generated commands and bounded claims.

## Saved native interval context — 364

UI/generated, real native/recorded-fact model replay and positive actor checks
pass, including current-frame acceptance and the shared kept-context regression.
`TestHegelSavedNativeContext364` drives forty schedules through the actual mounted
saved-source owner with a passive measurement-render port, checking exact retained
stream/export admission, suspension/resume/ABA leases and caller immutability.
Independent integer interval expectations check exact submillisecond bounds and
typed scope. These owner tests do not establish real route/DOM/focus behavior.

```sh
go -C verification test -run '^Test(HegelSavedNativeContext364|QuintSavedNativeContextProtocol364)$' -count=1 .
```

`TestQuintSavedNativeContextProtocol364` exercises the actual existing
`population_drilldown` wrapper with a complete path and two rejecting controls.
The required observed checker is `TestQuintSavedNativeContextObserved364`, using
`GOO_SAVED_NATIVE_CONTEXT_364_REPORT` pointing to the genuine final summary.
Without that report the explicit observed test skips. Two ten-fact protocols
cover current-only counter and effective histogram origins: successful, refused
and cancelled record reads retain their own source effects; Stage/Return and old
callbacks acquire neither native telemetry nor stored captures. Exact questions,
raw record membership, held DOM/receipt/clocks and complete capture bytes receive
independent adapter admission rather than being inferred from the lifecycle model.

Final observed replay derives action labels and cumulative source counters from
actual recorded facts. The combined pending-stage/Run macrostep uses its recorded
before/after counters as a logical split, not an intermediate snapshot. Model
source/depth checks accept two actual case projections and reject four cloned
counter/order mutants directly; custody, questions and membership remain separate
Go/browser checks. The early smoke trace remains a declared model fixture. Final
offline replay is 9.67s, zero skips; compact actual steps/model summaries are saved.

`bombadil/saved-native-context364.ts` requires positive visible exact saved-parent
return, one contextual record read and zero native/store reads or writes.
`GOO_SAVED_NATIVE_CONTEXT_BOMBADIL=1` and `GOO_VERIFY_QUINT=1` enable the actor and
required observed gate in the genuine
[journey](../docs/journeys/364-saved-native-context.md), using the reviewed
`GOO_GENERIC_BINARY`. See [contract](../docs/SAVED_NATIVE_RECORD_CONTEXT.md) and
[validation](../VALIDATION.md) for current execution status and bounded claims.

## Captured-record review readiness — 365

Focused resolver/private-publication demonstrations and forty generated resolver
cases pass. The main Go suite also passes; this is readiness validation,
not a UI/HTTP/export feature or review lifecycle campaign.

```sh
go test ./exploration -run '^TestResolveCapturedRecordAbsoluteOccurrence365$' -count=1
go test ./workbench -run '^TestCapturedReviewPublicationReadiness365$' -count=1
go -C verification test -run '^TestHegelCapturedRecord365$' -count=1 .
```

The public resolver tests use actual bounded verified capture loading and absolute
retained occurrence selection. Independent raw rows/indexes/hashes check duplicate
payloads, second-page mapping, caller mutation isolation, exact large numeric/time
tokens, counts/limits and corrupt/missing/invalid/out-of-range refusal. No telemetry
or producer-conformance claim follows from these file fixtures.

`workbench/capture_review_gate_test.go` is a private prototype, not registered
production task/decision/manifest artifact families. It exercises real file
publication/load, verifies content-addressed winners, preserves concurrent forks,
requires explicit known-head resolution, refuses ineligible review states and
checks pinned old-manifest stability after later withdrawal. It also checks exact
JSONL-ready numeric tokens and the existing 128 KiB publication refusal bound.
The selected branch/known-head snapshot does not prove global latest consensus.

No browser screenshots or new model are needed for nonexistent review controls.
Full review UI/HTTP publication/export will require its own meaningful target,
revision and actual-journey acceptance after this gate. See
[contract, Go usage and planned storyboard](../docs/CAPTURE_RECORD_REVIEW_GATE.md)
and [validation](../VALIDATION.md) for gate status and the unimplemented boundary.

## Reusable evaluated counter displays — 389

`TestHegelNativeViewReuse389` exercises 32 generated configurations across the
implicit integer and explicit decimal domains. Exact units and normalized domains
must match; the complete destination question, source identity, environment,
namespace, exact bounds and freshness policy replace the donor. Compile identity,
closed round trips, detached nested values and physical stored bytes are checked.
The JavaScript projection agrees on all 32 applications and rejects 704 malformed
or incompatible cases. This passed in 0.59 s; the existing gauge/histogram 386
property passed its 100 examples in 1.45 s (combined package 2.065 s, zero skips).

```sh
go -C verification test -run '^(TestHegelNativeViewReuse389|TestHegelNativeViewReuse386)$' -count=1 -v .
```

The actual journey ledger is separately enabled with
`GOO_NATIVE_COUNTER_VIEW_389_REPORT=artifacts/native-counter-view389/summary.json`.
Run it from the repository root after the complete browser campaign:

```sh
GOO_NATIVE_COUNTER_VIEW_389_REPORT="$PWD/artifacts/native-counter-view389/summary.json" go -C verification test -run '^TestQuintNativeCounterViewObserved389$' -count=1 -v .
```

Its raw-source oracle derives cumulative interval states from reported epochs,
flags, values and time gaps, and uses rational arithmetic for the decimal fixture.
Full Go measurement replay is a separate integrity check. It validates immutable
configuration, exact destination ownership, source-free metadata/local changes,
painted zero versus unknown, and independently observed actor completion before
required Quint replay.

Final actual ledger passed in **3.97 s** (package **3.977 s**, zero skips):
**11 measured facts → 11 model steps**. Three UI measurement reads, one direct
HTTP decimal read and one independent actor read account for all **five physical
SQL requests**, including exact parameter and read-only checks. The raw bank
contains three donor, nine selected destination, two foreign destination and
three decimal exports. Independent epoch/flag/gap/reset-taint arithmetic admits
known zero, six unavailable destination intervals, final rate three and decimal
exact rates **1/4**. Derived unavailable table fields must say `Unavailable`;
a known integer interval's absent exact-rate field says `Not supplied`.

Configuration bytes/hash, whole-destination ownership, real prior selection zero
cleared by Apply, new-run default selection seven, and completed actor outcomes
are checked before model replay. **Ten semantic mutations** and an unintended
Apply-read model control are rejected. The model reuses the existing finite
read/history counter contract; raw membership, rates and display meanings are
independently checked in Go. This is measured trace validation, not generated
application schedules or a claim of full source completeness.

## Contextual field constraints (424)

[constraints424](constraints424/README.md) checks local clause editing and
explicit source budgets with native Quint, the observed browser ledger and
Hegel-driven properties over the production planner. Supply the completed
`GOO_CONSTRAINTS424_REPORT`; required acceptance does not skip the model or ledger.

## Counted selection comparison (425)

[countedcompare425](countedcompare425/README.md) validates explicit read budgets,
held return and exact categorical partitions through native Quint, actual browser
ledger replay and Hegel-generated production-planner properties. Supply the
completed `GOO_COUNTED_COMPARE425_REPORT` for acceptance.

## Sparse Activity recovery (432b)

The [browser journey](../journeys/sparse-data-recovery.spec.js) emits ordinary
OTLP logs/spans and writes its continuous actual-request report. Replay it with:

```sh
GOO_SPARSE432_REPORT=/absolute/path/to/report.json \
  go test -run '^TestQuintObservedSparseRecovery432$' -count=1 -v .
```

Run from this module with Quint on PATH. Required milestone acceptance supplies
the report and must pass without skips. An ordinary test discovery without the
report skips this artifact-dependent check; a supplied missing/invalid report or
unavailable model tool fails. The native model checks local stage/Return budgets,
exact scope and fixed windows, independent read clocks and rejecting mutations.
It does not infer physical arrival order or source completeness from the tail.

## Live source refusal/retry (433b)

`TestHegelTailRefusal433` generates typed HTTP/code, DNS/timeout, cancellation,
budget and malformed-source failures against the production classifier.
`TestQuintObservedTailRefusal433` requires the completed real
[journey report](../docs/journeys/tail-refusal.md):

```sh
go test -p 1 . -run '^TestHegelTailRefusal433$' -count=1 -v
GOO_TAIL433_REPORT=/absolute/path/to/report.json \
  go test -p 1 . -run '^TestQuintObservedTailRefusal433$' -count=1 -v
```

Required acceptance supplies the report and passes without skips. Ordinary test
discovery without the artifact skips that replay; malformed supplied artifacts,
unavailable Quint, invalid frame prefixes and counterexample admission fail.
The model checks actual retry/read budgets, selector/held-row preservation and
terminal-versus-transient probes. It does not infer ingestion completeness.

## Local Find to source-message search (434)

`TestHegelSourceSearch434` generates literal text and parent OR scopes against the
production Go evaluator/compiler, including parameterization and fixed bounds.
`TestQuintObservedSourceSearch434` replays the real
[journey](../docs/journeys/activity-search.md) report with case, punctuation/Unicode
and ID-only cases, actual outgoing queries, no-read stages/returns and held keys.

```sh
go test -p 1 . -run '^TestHegelSourceSearch434$' -count=1 -v
GOO_SEARCH434_REPORT=/absolute/path/to/report.json \
  go test -p 1 . -run '^TestQuintObservedSourceSearch434$' -count=1 -v
```

Required acceptance supplies a completed report and passes without skips. Ordinary
discovery without the artifact skips only this replay. Invalid supplied artifacts
or unavailable Quint fail. Counterexamples alter the recorded window, scope,
literal, read budgets, held rows and retired-owner facts. The optional Bombadil
actor follows the same user continuation independently in a real browser.

## Numeric OTel severity (435)

`TestHegelNumericSeverity435` checks actual Go classification, numeric predicates
and exact count strings. `TestHegelSeverityConservation435` generates actual
three-read aggregate responses, including equal-total per-band drift.
`TestQuintObservedNumericSeverity435` consumes the completed
[real journey](../docs/journeys/activity-severity.md) report, independently checks
source-number/time partitions, actual outgoing requests, held guides and local
read boundaries, and rejects altered observed facts.

```sh
go test -p 1 . -run '^TestHegel(NumericSeverity435|SeverityConservation435)$' -count=1 -v
GOO_SEVERITY435_REPORT=/absolute/path/to/report.json \
  go test -p 1 . -run '^TestQuintObservedNumericSeverity435$' -count=1 -v
```

Required acceptance supplies a completed report and passes without skips. Ordinary
discovery without the artifact skips only this replay; an invalid supplied report
or missing model tool fails. Counterexamples change band conservation, scope,
numeric range, window, explicit read budgets, chart scale and held-guide facts.

## CEL predicate compiler pilot

`querycel_test.go` checks the actual checked CEL runtime against Goo's predicate
interpreter, whole-parent AND/nonmutation properties and every severity code across
eight bands. The required live test compares four generated ClickHouse plans over
256 read-only inline records, including NUL-containing message data. No tables,
telemetry records or stores are created.

```sh
GOO_CEL_CLICKHOUSE_URL=http://127.0.0.1:8123 \
  go test -p 1 . -run '^(TestHegelCEL|TestCEL)' -count=1 -v
```

`GOO_TEST_CLICKHOUSE_USER` and `GOO_TEST_CLICKHOUSE_PASSWORD` configure the source
credentials (the local lab defaults are used otherwise). Ordinary discovery without
`GOO_CEL_CLICKHOUSE_URL` skips only the live parity test; required acceptance sets
it and must pass without skips. A declared unavailable source fails. This is a
stateless compiler/reference pilot, so no new Quint state model or Bombadil driver
is introduced. [Guide](../docs/CEL_PREDICATE_PILOT.md),
[CLI storyboard](../docs/journeys/cel-authoring.md).

## 436.1 — shared refinement and retired selection

`go test -run TestHegelRefinement436Conservation -count=1 -v` in this module
checks 160 generated profiles against 56 record combinations each: complete-parent
AND membership, nil identity, policy preservation and detached mutable members.
The existing activity-latency journey supplies the current retirement ledger to
`TestQuintActivityLatencyLedger`; it requires held/disabled return facts and no
new reads, comparisons or API POSTs. Existing partition replay has six rejecting
controls, including a forged source read in the final local step. No new model
or driver is introduced. See [storyboard](../docs/journeys/refinement-consolidation.md).

## 436.2 — bound record planning properties

`go test -run TestHegelCELPlanning436 -count=1 -v` exercises generated logs/spans
against an independent predicate oracle, complete-parent conservation, exact opaque
revision tokens, target parameterization, stale bindings and unsupported branches.
See [planning contract](../docs/CEL_CHECKED_PLANNING.md).

## 436.3 — representation and authoring authority

The CEL representation properties compare checked inverse lowering through the
actual JavaScript `QuestionSession.identity`, including structural negative
controls. The pure owner tests cover deferred checks, original-base replacement
and retired direct staging. See [contract](../docs/CEL_REPRESENTATION_OWNERSHIP.md)
and current validation for executed native/model checks.

Run the bounded native checks from this module with the managed toolchain:

```sh
go test -run '^(TestHegelCELRepresentation436|TestCELRepresentation436)' -count=1 -v
go test -run '^TestQuintCELAuthoring436ObservedAuthority$' -count=1 -v
```

The authoring model projects actual JavaScript owner snapshots and method results;
Go supplies actual planning receipts through the driver. Its zero-read observation
counts intercepted `fetch` calls; source review establishes the pure module has no
other IO. This is not browser interaction or a source-truth model.

## 436.4 — mounted condition checks

The real [editor journey](../journeys/cel-editor.spec.js) observes context/planning
requests separately from telemetry reads and writes. Its numeric severity/source
oracle is independent of rendered rows. The bounded `bombadil/cel-editor.ts` actor
checks actual fetch invocation counters with positive context/check witnesses,
invalid-draft primary gating, retained text and retired Check callbacks.
The existing 436.3 native owner/model semantics remain a separate contract; this
slice adds mounted browser coverage without another state framework.

## 436.5 — checked source preservation

`go test -run "^(TestHegelCELPreservation436|TestCELPreservation436)" -count=1 -v`
checks generated source/IR and immutable store/YAML round trips, formatting-only
identity and refusal before publication. The real
[editor preservation journey](../journeys/cel-preservation.spec.js) distinguishes
configuration writes from telemetry reads. `bombadil/cel-preservation.ts` explores
restored source under fresh checks and native visibility without publication or
telemetry actions. The existing observed authoring model remains the private-lease
gate; serialized metadata never restores its invocation tokens.

## 436.6 — observed Services/native context acceptance

`cel_context436_test.go` consumes `GOO_CEL_CONTEXT_4366_REPORT` from the real
[context journey](../journeys/cel-context-entry.spec.js). It independently checks
selected counter/histogram context, complete native bounds/producer/environment,
CEL planning, raw membership, page/full counts and numeric severity display.
Observed source/local/return steps reuse the existing population drilldown model;
ten rejecting controls cover semantic/origin/custody/page and hidden-read errors.
The browser requires this gate after writing a passed, cleaned-up ledger and
rejects skipped native verdicts. Standalone native runs without the report are
marked as integration skips.
This projection is not browser-focus model checking or a claim that contextual
records are causal metric members. See [acceptance](../docs/CEL_WHOLE_PRODUCT_ACCEPTANCE.md).

## 438 — bounded raw gauge observations

The raw-gauge checks preserve source occurrences rather than constructing an
evaluated `GaugeResult`. Generated exporter-shaped banks exercise the actual Go
source adapter and the JavaScript supplied-result admission boundary. Duplicates,
reported labels, units, raw scalar text and clocks remain distinct; missing
instance identity does not authorize invented producer IDs or stream continuity.

The real [raw-gauge journey](../journeys/raw-gauge-observations.spec.js) writes
`goo.rawGauge438/1` after runtime and isolated-source cleanup. Run its native gate
from this module:

```sh
GOO_RAW_GAUGE_438_REPORT=/absolute/path/report.json go test -run '^TestQuintRawGauge438Observed$' -count=1 -v
```

Use `go test -run '^(TestHegelRawGauge438Conservation|TestRawGauge438GoJavaScriptAdmission)$' -count=1 -v`
for the finite generated/source and actual JavaScript admission checks. The native
gate explicitly skips without a report; the browser requires a non-skipped verdict.
The gate checks actual OTLP/exporter, acquisition and held-row banks separately
from the reused population-drilldown model's read/history projection. This models
source/local authority, not gauge evaluation, browser geometry or completeness.
Executed results belong in `VALIDATION.md`; this guide is not a passing verdict.

## 439 — measured first-use acquisition and retained return

The [first-use journey](../journeys/first-use-acquisition.spec.js) meters actual
ClickHouse response bytes and row work separately from browser API bytes and
rendered rows. Its isolated ordinary-OTLP bank contains 240 points; local pages
remain bounded to 100 DOM rows. These are acquired/exported and rendered counts,
not ClickHouse storage bytes scanned or an ingestion completeness claim.

The completed `goo.firstUse439/1` report is checked by:

```sh
GOO_FIRST_USE_439_REPORT=/absolute/path/report.json go test -run '^TestQuintFirstUse439Observed$' -count=1 -v
```

The browser requires this native gate without a skip. A standalone invocation
without the report explicitly skips. Admission checks the fixed acquisition
question, source-read clock, local authority and source meter ledger. Retained
return conserves Find/page/detail and held occurrences; canceled or obsolete
successful responses cannot replace them or steal focus. Source cancellation
and deliberately delayed successful-response delivery remain separate checks.
Seven negative controls exercise new local source work, changed receipts/scope,
stolen late-response focus, unbounded DOM rendering and incomplete cleanup. The existing population-drilldown
Quint model replays read/history authority; it does not evaluate gauge values or
pretend schema compatibility establishes freshness. Executed measurements and
limits belong in `VALIDATION.md` and the storyboard.

## 440 — presence-safe CEL attribute conditions

Run the independent finite attribute contract checks with:

```sh
go test -run '^(TestHegelCELAttributes440Parity|TestCELAttributes440PresencePartitions)$' -count=1 -v
GOO_CEL_CLICKHOUSE_URL=http://127.0.0.1:8123 go test -run '^TestCELAttributes440ClickHouseParity$' -count=1 -v
```

The property uses 180 generated resource/record attribute cases and an independent
presence-plus-string oracle, then checks checked CEL, the ordinary predicate
interpreter, exact inverse printing and enclosing-question conservation. The
fixed bank covers 240 missing/present and empty/numeric-looking string partitions
across logs/spans and both attribute namespaces. Unsupported lookup, dynamic-key,
negated-comparison and coercion expressions must refuse.

Live parity checks 32 source counts using a read-only generated ClickHouse
relation. Only the compiler-owned table is replaced; the checked CEL predicate,
ordinary source adapter, map-presence guards and typed parameter transport remain
unchanged. These are SQL semantic checks, not SDK type recovery or ingestion
completeness claims. Without the endpoint the live test explicitly skips; a skip
is not evidence of source parity. The real OTLP editor journey complements these
checks in [the attribute storyboard](../docs/journeys/cel-attributes.md).

## 441 — reported sum observation conservation

Run the finite raw-sum properties and actual Go/JavaScript admission parity:

```sh
go test -run '^(TestHegelRawSum441Conservation|TestRawSum441GoJavaScriptAdmission)$' -count=1 -v
```

The generated property uses 150 banks spanning reported delta, cumulative,
unspecified and unknown temporalities, explicit monotonic/nonmonotonic states,
missing instance identity, scalar diagnostics and duplicate occurrences. It
checks the actual source adapter against independently supplied exporter-shaped
bytes. The fixed bank sends 12 exact instrument tuples (72 rows) through both Go
and the shared browser admission helper; eight altered results must refuse.
Malformed or mismatched temporality/monotonicity refuses atomically, and a
counter/stock identity mismatch must refuse before any source request.

These are raw-point conservation checks, not counter evaluation, interval/reset
inference or ingestion completeness. Existing raw-inspector state tests cover
its shared suspend/retire lifecycle; the [sum storyboard](../docs/journeys/raw-sum-observations.md)
complements these properties with actual OTLP and browser interaction. Executed
results belong in `VALIDATION.md`.
