# Testing policy

Property-based testing (PBT) checks a rule across generated inputs. Keep examples for boundary values and regressions, integration tests for component contracts, and end-to-end tests for user journeys.

## When changing behavior

Changes to state transitions, concurrency or consistency across operations also require [Quint model checking](../specs/README.md) by default. Check the model and test the implementation separately. Explain any exception and its alternative verification in the PR.

- **Required by default** for domain rules, normalization, conversion, parsing, graphs, scheduling and state transitions in Go and TypeScript.
- **Recommended** for persistence, transactions and frontend state. For HTTP handlers, cover meaningful invariants in the layer that owns them. Presentation-only changes and generated files are exempt.
- In the PR, name the property and the new or existing test covering it. For an exception, state why PBT would add little value and what verifies the behavior instead. Reviewers check the reasoning. See [ADR 0009](adr/0009-property-based-testing.md).

## Writing a property

1. State the rule independently of the implementation. For example, rejecting a cycle must leave the stored dependencies intact. For state transitions, compare each step with a small reference model.
2. Generate bounded inputs directly, including invalid cases. Control clocks and external services. Reset state before each case so shrinking can replay it. Share generators only after reuse.
3. Keep tests beside the implementation. In Go use `*_property_test.go`, `TestProperty…` and `rapid.Check`. In Vitest use `*.property.test.ts` and import `fc` from [the shared test module](../cmd/web/frontend/test/property.ts). See the [Go claim model](../internal/orchestrator/coordinator/dispatcher_property_test.go) and [Web graph test](../cmd/web/frontend/apps/issue-tracker/src/features/dashboard/components/dependencies/graph.property.test.ts).

## Running and replaying

The existing Go and Web CI jobs run 100 cases per property through normal tests. There is no scheduled run. Use `make dev-test` for the regular suite. For a longer host run, install the [supported tools](development.md) and run from the repository root.

```sh
(cd cmd/web/frontend && npm ci && npm run build:apps)
make test-properties               # 10,000 cases per property
make test-properties PBT_RUNS=500
```

Copy the failing test name and seed from the log. For fast-check also copy the path and select just that test with `-t`. Replace the sample values below. Keep the same revision and dependencies during replay.

```sh
go test ./internal/issue/domain/entity -count=1 -run '^TestPropertyIssueTitle$' -rapid.seed=123
cd cmd/web/frontend
PBT_SEED=123 PBT_PATH=0 npm test -w @tasq/agent -- schedule.property.test.ts -t 'round-trips recurring'
```

Turn the minimized counterexample into a regression test. Keep the property and rerun with fresh inputs after the fix.
