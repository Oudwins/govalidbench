---
name: optimize
description: Optimize a local Zog or other supported Go validator checkout with GoValidBench. Use for iterative performance work, allocation reduction, profiling and regression checks against Git revisions or saved candidates.
---

# Optimize a validator

Work from the target module root with `govalidbench` on PATH. Build the CLI once from the GoValidBench checkout with `go build -o /path/to/govalidbench ./cmd/bench` if needed. Keep the same binary, Go toolchain, source path and unique `--session` throughout. Run comparisons one at a time on a quiet machine.

1. Record the requested metric, workloads, constraints and time or iteration budget. Without an explicit budget, try up to three focused changes. Inspect Git status and preserve pre-existing edits. Keep a source checkpoint of the original and each accepted change outside the checkout. A binary ID preserves performance comparisons only and cannot restore source.
2. Before editing, run `govalidbench compare --profile quick --session "$session" --label original --json`. Store the **candidate** ID as both original and best, even if the initial worktree is dirty. The **baseline** ID here represents HEAD. Resolve failures before optimizing.
3. Pick one bottleneck. Run `govalidbench profile --workload serial/parse/valid --cpu` or `--memory` with the relevant key. Read the printed pprof command's output by running that command. Inspect the hot path before changing it.
4. Make one change to the library. Keep behavior, API and benchmark definitions fixed. Label the hypothesis and run `govalidbench compare --base "$best" --profile quick --session "$session" --label "$idea" --json`. Use `--workload parse,complex` to replace the default selection for a focused experiment. Check individual results for the target metric. A negative delta is better. A null delta means the baseline was zero.
5. Reject failed or regressed attempts. For an inconclusive result with a promising target delta, repeat at most once with longer measurements. Confirm every promising change with an unfiltered standard comparison against best. Require passing tests, a confirmed improvement in the target metric, and no regression verdict or newly allocated objects on previously zero-allocation cases. Check the user's other constraints. Keep the source and advance best to the confirmed candidate ID only if it passes. Otherwise undo only your own attempt. Never reset the user's tree.
6. Stop when the budget runs out or further experiments no longer have a credible hypothesis. Reserve time for `govalidbench compare --base "$original" --profile full --session "$session" --label final --json`. Check that its candidate matches the retained best. If a regression appears, restore the last safe source checkpoint and recheck within budget. Report any unconfirmed result clearly.
7. Run `govalidbench history --session "$session" --out /path/outside/checkout/history.html`. Summarize retained changes, failed ideas, baseline and candidate IDs, affected workloads, deltas and regressions. Keep logs private unless the user requests sharing. Commit or open a PR only when requested.
