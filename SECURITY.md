# Security policy

## Reporting a vulnerability

Report suspected vulnerabilities to [security@runpod.io](mailto:security@runpod.io). Please do not
open a public issue, a pull request or a discussion for a security report.

Include whatever you have: the affected version, the steps to reproduce, and what an attacker could
do with it. We confirm receipt and keep you updated while we work on a fix. Please give us time to
ship one before disclosing the issue publicly.

Do not include API keys, tokens or other credentials in your report. If you believe a key of yours
has been exposed, revoke it in the [Runpod console](https://console.runpod.io/user/settings) first.

## Supported versions

Security fixes go into the latest release of the `github.com/runpod/go-sdk/v2` module. The `legacy`
package and older major versions get no backports. `pkg/sdk`, the earlier SDK, is a separate module
that is no longer changed, so it gets none either.
