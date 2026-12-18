# GitHub repository safety settings

This is a setup checklist for the confirmed repository owner. The checklist itself does **not** change GitHub repository settings; no settings have been applied yet.

## Recommended before accepting code contributions

- [ ] Protect the default branch: require pull requests, block force-pushes and branch deletion, and prevent direct pushes where practical.
- [ ] Require at least one human review for ordinary changes. Require independent technical/security review for protocol, consensus, wallet, cryptographic, and monetary-policy changes.
- [ ] Dismiss stale approvals after new commits and require review conversations to be resolved.
- [ ] Once CI exists, require relevant tests and security checks to pass before merge; do not require status checks that have not been created.
- [ ] Limit who can create releases and publish protected tags; publish source revisions and verification instructions for every release.
- [ ] Enable GitHub secret scanning and push protection if available for this repository.
- [ ] Enable private vulnerability reporting if available, and verify that a maintainer can receive reports.
- [ ] Review organization/repository access periodically and remove access that is no longer needed.

## Not yet configured

No branch-protection or repository-level security settings have been applied by these files. The repository owner must configure them in GitHub and record who has administrator, maintainer, and release permissions. Until then, policies in this repository are guidance, not enforced controls.
