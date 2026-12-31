# Formal verification with Quint

**Phase B.** Changes to state transitions, concurrency and consistency across operations require model checking by default. In the PR, identify the model, changed rule, assumptions, checked properties and result. When a model does not cover the change, extend it or explain the exception and alternative evidence. Reviewers decide whether the scope is sufficient.

Keep implementation tests. A passing model only establishes properties of the modeled transitions within the stated bounds. [ADR 0010](../docs/adr/0010-quint.md) defines the conditions for moving to specification-first development.

## Run

Use [a supported Node.js version](../docs/development.md) and JDK 21 on the host. Run the following command from the repository root.

```sh
make verify-specs
```

This installs locked dependencies under `specs/`, runs scenarios for capacity, retry and budget refresh, and checks the finite state graph with TLC. Quint downloads Apalache on first verification to translate the model and provide TLC. Leave local port 8822 available. Run `npm --prefix specs run verify` to repeat just the model check.

The existing Documentation job runs these steps for changes under `specs/` or `internal/orchestrator/coordinator/`, to `Makefile` or to the CI workflow itself. If the base is unavailable it runs the check conservatively. There is no schedule. When adding a model, include its scenarios and invariants in [the scripts](package.json) and extend the [CI paths](../.github/workflows/ci.yml) to cover the implementation.

## Dispatcher

The [model](orchestrator/dispatcher.qnt) represents one [Dispatcher](../internal/orchestrator/coordinator/dispatcher.go), three Run IDs and a fixed limit of two. Dispatch calls are serial. Workers may finish during preparation. The running-row count ranges from zero to two independently at each poll. It may overlap local claims, so a nonpositive budget stops new claims until another poll.

| Action | Implementation | Effect |
|---|---|---|
| `poll` | `Dispatch` | Snapshot the budget after subtracting running rows and local claims. |
| `claim` | `Dispatch` and `claim` | Reserve an unclaimed Run ID when a slot is available. |
| `reject` | Early `release` | Drop the reservation without consuming a slot. |
| `launch` | Worker handoff in `Dispatch` | Keep the claim and consume a slot. |
| `finish` | Deferred `release` in `startRun` | Drop the claim. The current poll does not regain a slot. |

TLC checks three invariants in every reachable state.

- `exclusive` permits at most one preparation or worker per Run ID.
- `ownership` requires the claims to match exactly the preparing and executing runs.
- `capacity` bounds local claims, including preparation, by the fixed limit.

Read the sequence of states in the TLC log on failure. For example, removing the duplicate guard permits `claim(1) → launch → claim(1)`. Reproduce the sequence in a scenario and add an implementation regression test if applicable.

This model does not check [issue-level exclusion](../docs/symphony/DEVIATIONS.md), cross-process scheduling, per-project limits, recovery or eventual progress. The [claim property](../internal/orchestrator/coordinator/dispatcher_property_test.go) and [capacity test](../internal/orchestrator/coordinator/dispatcher_test.go) exercise Go independently. Trace replay against Go is a future step.
