# Review triage: proposed changes vs. inherited findings

This policy applies to Rusty Gopher pull requests. It does not change required
checks, reviewer permissions, branch protection, or the `github-pr-mergeable`
gates. A finding is not inherited just because a bot reports it late or its
line is outside the diff.

1. **Pin the comparison.** Record the full SHA of the current destination
   branch (normally `main`) and the exact PR head SHA reviewed. Review the actual
   candidate delta from its merge base and the relevant code on current
   `main`. When the head is behind, inspect the composed result against
   current `main` as well; a merge-base-only comparison is insufficient. If
   the destination or head advances, refresh the affected attribution and
   qualification before merging.
2. **Classify by causality.** A PR finding must be fixed here if the candidate
   introduces, worsens, newly reaches, or relies on the behavior. Assess
   relevant callers, flags and selected paths, not just whether the reported
   lines changed. Treat uncertain attribution as blocking. Classify as
   inherited only if static evidence on current `main` establishes the same
   behavior, and the delta and composed result show that the candidate
   neither makes it worse nor depends on it. Cite immutable file/line links
   and explain the causal argument. A source-only check suffices for this
   attribution when conclusive; don't add an intrusive reproducer just to
   label a finding.
3. **Track and respond.** Link a real GitHub issue for each distinct inherited
   problem; reuse an existing issue only when it matches the behavior. In the
   original review thread, record the issue, both SHAs, the specific evidence
   on current `main`, and why the candidate does not change exposure or rely
   on the behavior. Add the disposition and issue link to the PR description.
   An authorized reviewer or coordinator may resolve the thread through the
   normal review process only after verifying the disposition and following
   any required reviewer acknowledgment. A disagreement or any unresolved
   thread blocks merge. Do not auto-resolve threads based on classification.
4. **Qualify normally.** Re-run the unchanged mergeable gates on the exact
   head after any push. Required checks must be green and the ordinary review
   process must have no unresolved threads. An inherited finding does not
   excuse a red check, a dirty review, a conflict, stale evidence, or a
   blocked dependency. Do not use admin override, change required checks,
   or weaken tests to get the PR through.

Suggested thread reply:

> Inherited (tracked in [#ISSUE](ISSUE_URL)). On main `BASE_SHA`, [the
> relevant code](BASE_PINNED_URL) already does ____. Comparing exact PR head
> `HEAD_SHA` and its proposed result against that base: ____ changes, while
> ____ remains reachable in the same way and the PR does not rely on it.
> Qualification: CHECK_OR_RUN_URL.

Examples:
- **PR-owned:** A pre-existing check handles one caller, and a new translator
  route reaches the same code without that check. Fix the route in this PR.
- **Inherited:** The same pre-existing diagnostics path and admission remain
  unchanged at both pinned revisions, have no call path from the new feature,
  and aren't used as evidence for its behavior. Track independently and
  retain the normal review and qualification requirements.
