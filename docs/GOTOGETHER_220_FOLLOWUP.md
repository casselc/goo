# Gotogether issue #220: consumer migration

The verification module and vendored Playwright request driver now pin
`40b7a6c69adea43fd3ed1f5986e4cc7ce7dd14ee`, following the
[maintainer's reply](https://github.com/chucklehead-dev/gotogether/issues/220#issuecomment-7224737267).
The reported checks on that commit were successful when inspected. This changes
verification, not Goo's application query or storage APIs.

## Adopted changes

- Compiled models use the upstream `.model.json.gz` convention. Recompile older
  artifacts: the model-claims evaluation module is part of their freshness basis.
- The live Playwright adapter calls upstream `settled(ref)` after the caller's
  source and DOM collectors drain. It no longer appends a private `drained` step.
  EOF and browser close remain insufficient; later records invalidate settlement.
- The frozen CW1 log/model/manifest remain unchanged. Its old marker translation
  remains solely so this historical capture can still be replayed honestly.
- The matrix test uses `simulate -matrix -graph -check-matrix` instead of a local
  Markdown table parser and a duplicated matrix calculation. Cross-lane-edit and
  unreadable-design controls remain independent.
- Two bounded acquisition claims cite the actual model properties. Test
  annotations identify the checks without claiming the JavaScript UI is a Go
  function that enforces the model.

## Compile and inspect

From `verification/gotogether`, with the pinned Go tool and Quint available:

```sh
go tool gotogether tangle -check model/acquisition.md design/paired-filters.md
go tool gotogether compile -binding acquisition.binding.yaml
go tool gotogether compile -binding design/paired-filters.binding.yaml
go tool gotogether doctor
go tool gotogether simulate -binding design/paired-filters.binding.yaml \
  -matrix -graph -check-matrix design/paired-filters.md
go tool gotogether invariants -binding acquisition.binding.yaml \
  -claims model/acquisition.md .
```

Freshness checking precedes every model load. The generated `.qnt` is checked in;
gzip compiled models are ignored, regenerable build artifacts. A clean checkout's
doctor should therefore say **none** for the two live bindings until compiled,
then **current**. It excludes `testdata`, correctly omitting the frozen CW1
binding. We do not need another checked-in copy of the compiled data: CI has the
compiler, and replay tests build artifacts in owned temporary directories before
removing Node/Quint from `PATH`.

With those artifacts present, doctor and matrix checking can also run with Node
and Quint absent. `GOTOGETHER_COMPILED=1` selects the Go evaluator. A decided
model claim is distinct from independent Quint witness replay; the latter is
reported **not done** without Quint, never counted as a passed replay.

## Consumer checks

From the repository root:

```sh
npm run test:gotogether-controls
GOO_GENERIC_BINARY=/absolute/path/to/goo npm run test:gotogether-shadow
```

The strict gate covers source/compiled verdict parity, malformed/partial inputs,
missing settlement and observations after settlement, frozen capture hashes,
source-map/freshness controls, model possibilities/refutation, gzip byte
reproducibility, and doctor's current/stale/missing states. A misspelled property
citation must fail with a document-line diagnostic. The live journey additionally
runs the existing source/SQL and DOM oracle before the toolkit shadow.

The native evaluator's no-tool subtest does not make the entire suite tool-free:
compilation and the independent source-evaluator checks still require Quint.
Static replay does not rerun ClickHouse or establish ingestion completeness.

## Claim-lint assessment

The `Claim:` marker works well for a few explicit model assertions and is quiet
about ordinary explanatory prose. The linter catches a missing or misspelled
citation and recognizes the checking tests. It does **not** establish that prose
is true, nor prove that the application implements the model.

It notes that these claims lack `//quint:enforces` sites. That is useful disclosure,
but `-require cited` would be inappropriate here: runtime behavior lives in
JavaScript and the Go model checker is upstream. We leave the notes visible
instead of adding a dummy Go wrapper to satisfy static attribution. A model-only
claim scope, distinct from an implementation claim, could make this distinction
more natural for external-driver consumers. No application code needed reshaping.

Executed results are recorded in [VALIDATION.md](../VALIDATION.md).
