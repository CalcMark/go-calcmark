---
title: "A check that judges a pull request must run from main and must actually run"
date: 2026-12-25
problem_type: infrastructure
module: .github/workflows
tags:
  - github-actions
  - workflow_run
  - pull_request_target
  - concurrency
---

## Two faults that looked like a green setup

**The check never ran.** The `andon` workflow used `pull_request_target`, so
that a pull request couldn't edit the check judging it. GitHub has
[blocked that trigger by default in public repositories](https://github.blog/changelog/2026-11-02-pull_request_target-blocked-by-default-december-2)
since 2026-12-02. Every run ended in `startup_failure`, and nobody
noticed until the workflow's own run list was read.

**A comment cancelled it.** `concurrency` with `cancel-in-progress` was set for
the whole workflow. Any comment on the pull request started a run whose jobs
were all skipped, and that empty run cancelled the real one.

## Solution

- Start from `workflow_run` on the pre-submit workflow. It also uses `main`'s
  copy of the file. The job reads only what GitHub records and never checks out
  the pull request's code, because it holds a token that can write.
- Put `concurrency` on the job. A skipped job never joins the group.

## Prevention

- After adding a gate, open a pull request that should fail it and watch it
  fail. A gate that has never been red is unproven.
- Look at the workflow's own run list for `startup_failure`, not only at the
  pull request page.
