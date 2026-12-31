# 0009. Require property-based tests by default

## Decision

For changes to domain rules, normalization, conversion, parsing, graphs, scheduling or state transitions, add or extend a property or identify one that already covers the change. Explain exceptions in the PR and describe the alternative verification. Reviewers assess the property and the exception. CI runs the tests without enforcing file counts.

Use rapid in Go and fast-check with Vitest in TypeScript. Both generate structured inputs and shrink failures. This adds test dependencies but avoids building separate shrinking and replay tools.

## Rollout

1. Publish the [testing policy](../testing.md) and link it from the contributor instructions.
2. Add both libraries. Run 100 cases per property through existing Go and Web jobs. Keep longer runs local and opt-in. No scheduled workflow or extra job is needed.
3. Cover issue validation, dependency persistence, Web graph construction, schedule conversion and an orchestrator state transition. Verify discovery, replay and extended runs.
4. Apply the rule to subsequent changes. Extend coverage in untouched areas as their behavior changes. Track CI duration before increasing the default.
