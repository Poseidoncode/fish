# Security releases: the maintainers' playbook

What a maintainer does from a private report to a published fix. The
policy for reporters is in [SECURITY.md](../SECURITY.md). A full drill of
these steps was run on 2026-12-28; its record is in
[security-drills/2026-12-28.md](security-drills/2026-12-28.md).

## 1. Receive (day 0 to 7)

- The report arrives as a draft security advisory (Security tab → Advisories).
- Reply to the reporter within 7 days: received, who handles it, when
  they'll hear next.
- Reproduce it. Note the affected modules, packages, versions and
  platforms in the advisory.

## 2. Assess (by day 14)

- In scope? If not, say why and close it, or move it to a public issue
  with the reporter's agreement.
- Severity with CVSS 4.0 in the advisory form. Request a CVE from GitHub
  in the advisory if it's at least Moderate.
- Which supported releases are affected (docs/support-policy.md).

## 3. Fix in private

- Create a temporary private fork from the advisory ("Start a temporary
  private fork"). Never push the fix to a public branch before release.
- Write the fix and a test that fails without it. Run the whole suite on
  stock Gio and the fork.
- If the problem is in Gio, coordinate with Gio's maintainers and, if
  needed, release the fix in Fish's fork first.

## 4. Prepare the releases

For each supported minor release, make a patch release. tools/patch-release.sh
does the mechanics locally:

```sh
tools/patch-release.sh v1.1.0 v1.1.1 <fix-commit>...
```

It makes the branch `release-1.1` from the tag if needed, cherry-picks
the fixes, adds a CHANGELOG entry, runs the tests and `govulncheck`, and
tags `v1.1.1` locally. It pushes nothing; it prints the push commands.
For a separately versioned module (`charts`, `raster`, `cmd/fish`), pass
the module's tags, such as `charts/v0.2.0 charts/v0.2.1`.

## 5. Publish (same hour)

1. Merge the private fork's pull request (the advisory does this) or push
   the release branches and tags.
2. Publish the GitHub release notes, with the advisory linked.
3. Publish the advisory. GitHub notifies Dependabot users; the Go
   vulnerability database picks up reviewed GitHub advisories for Go
   modules.
4. Tell the reporter, credit them if they wish.

## 6. Afterwards

- Note in the CHANGELOG of the next minor release.
- If the cause was a pattern, look for it elsewhere and add a test or a
  check (vet, staticcheck, depcheck) that would have caught it.
