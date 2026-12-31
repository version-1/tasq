# 0010. Adopt Quint for behavioral contracts

## Decision

Require formal verification by default for changes to state transitions, concurrency and cross-operation consistency. A PR must identify the checked property and assumptions or explain the exception and alternative evidence. Reviewers assess scope. Keep [property-based tests](0009-property-based-testing.md) for implementation behavior.

Quint lets us describe typed transitions once, explore finite models with TLC and generate traces for later replay. Writing TLA+ directly would remove a translation step. We chose Quint for its typed actions and trace generation. The extra toolchain stays separate from the Web build.

## Rollout

1. **B — required by default.** Start with dispatcher claims and capacity. Check a small finite model locally and in existing CI when relevant files change. Demonstrate a counterexample by relaxing a guard. No scheduled jobs.
2. Expand to retry, cancellation, restart and dependency updates as those rules change. Specify progress assumptions before checking liveness.
3. **C — specification first.** Promote a model only after mapping each action to code, replaying generated traces against the implementation in CI and demonstrating detection of a deliberate mismatch. Then change the specification first and derive tests and implementation changes from it. Review uncovered behavior separately.

The [Symphony contract](../symphony/SPEC.md) remains authoritative. Record intentional differences in [DEVIATIONS](../symphony/DEVIATIONS.md). See the [verification guide](../../specs/README.md) for scope and commands.
