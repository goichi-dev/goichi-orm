# Security Policy

## Supported versions

goichi-orm is on `v0.x`. Only the most recent release receives fixes.

## Reporting a vulnerability

**Please do not open a public issue for a security problem.**

Report it privately through GitHub's
[private vulnerability reporting](https://github.com/goichi-dev/goichi-orm/security/advisories/new)
on this repository. Include the affected version or commit, the database and
driver, a description of the impact, and the smallest program that reproduces
it.

You can expect an acknowledgement within seven days, and an assessment with a
planned fix or an explanation within thirty days.

## Scope

goichi-orm builds SQL and sends it through `database/sql`. In scope:

- SQL injection: a value that ends up in the SQL text instead of being sent as
  a parameter, or a placeholder read in the wrong place so that a value binds
  to a different position than the one written.
- A statement that writes or deletes more than it says, such as an update or
  delete running without its condition.
- Values (personal data) appearing in error messages or in what `OnQuery`
  receives.
- A panic or unbounded memory use reachable from any exported function.

Out of scope: SQL text that the application builds itself from user input
(goichi-orm sends what it is given), and vulnerabilities in drivers or
databases, which belong to their projects.
