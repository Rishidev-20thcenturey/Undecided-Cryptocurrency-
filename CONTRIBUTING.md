# Contributing to ORBIT

ORBIT is currently in planning; Apache-2.0 is the project license, while the maintainer roster is still to be confirmed. This guide is a draft pending repository-owner approval. See [LICENSE](LICENSE).

## Before contributing

- For product or protocol changes, open a proposal issue first and explain the user need, alternatives, and risks.
- Do not submit wallet seeds, private keys, credentials, personal financial information, or real funds.
- Do not advertise testnet or proposed assets as investments or promise returns, guaranteed privacy, security, or social impact.
- Only submit work you have authority to license under Apache-2.0. Contributions intentionally submitted for inclusion are handled under the terms in Section 5 of `LICENSE`; no separate contributor license agreement has been adopted.

## Pull requests

- Keep changes focused and explain what user problem they solve.
- Add tests with code changes. Protocol, accounting, and privacy changes need tests for both valid and invalid cases.
- Update the specification and decision record for changes to consensus, transaction validity, monetary policy, privacy guarantees, or upgrades.
- Describe security, privacy, compatibility, and operational trade-offs in the pull request.
- Never put secrets into files, examples, logs, issues, test fixtures, or GitHub Actions.
- A human maintainer must review and approve a change; the author should not be the sole reviewer of their own protocol change.

See [project governance](GOVERNANCE.md), [security policy](SECURITY.md), and the [privacy and public auditability requirements](docs/PRIVACY_AND_AUDITABILITY.md).
