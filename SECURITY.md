# Security policy

## Supported versions

| Version | Security fixes |
| --- | --- |
| Latest minor release (for example 1.1.x) | Yes |
| The minor release before it (1.0.x) | Yes, for 6 months after the next minor release |
| Older releases | No; please update |

The same applies to the separately versioned modules (`charts`, `raster`,
`cmd/fish`, `fishapp`): their latest minor release, and the one before
it. Loaves (`github.com/Poseidoncode/loaves`), the toolkit Fish is built
on, gets fixes in its newest release. See [docs/support-policy.md](docs/support-policy.md).

## Reporting a vulnerability

Please do **not** open a public issue, pull request or discussion.

Report it privately through GitHub: on the repository page, open the
**Security** tab and choose **Report a vulnerability**. Only the
maintainers can read the report. Include what you can of:

- the affected module, package and version (or commit);
- what an attacker can do, and what they need first (for example a
  crafted file that the program opens);
- steps or a small program that shows it;
- any fix you have in mind.

If GitHub's private reporting isn't available to you, open an issue that
says only "Security contact requested", with no details, and a
maintainer will reach out.

## What happens next

| Step | Target |
| --- | --- |
| First reply, confirming we received it | within 7 days |
| Assessment: in scope or not, severity, affected versions | within 14 days |
| Fix released for supported versions | within 90 days of the report, sooner for severe issues |
| Public advisory, crediting you if you wish | when the fix is released |

We follow coordinated disclosure: please give us until the fix is out, or
90 days, before telling others. If a fix takes longer, we'll say why and
agree a new date with you. The steps a maintainer follows are in
[docs/security-release.md](docs/security-release.md).

## Scope

In scope: code in this repository and in Fish's Gio fork, such as a crash
or memory exhaustion from input a program reasonably takes from users
(text, files opened through `fish/files`, Markdown in `MarkdownView`,
images, layout files of `dock`), project files read by the `fish`
command, and anything that lets someone other than the publisher make a
program install an update through `fishapp/update`.

Out of scope: problems in stock Gio or other dependencies (report those
upstream; we'll help), programs built with Fish that misuse it, and
denial of service from a program deliberately drawing huge content.
