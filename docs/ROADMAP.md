# Ten-stage roadmap

**End goal:** an active social currency used for real transactions on an independently operated public network, in the broad category of public native cryptocurrencies such as Bitcoin and Ether. The comparison is an aspiration, not a claim of equivalent technology, adoption, value, or safety. This roadmap is a plan, not a launch promise or schedule. Stages 1 and 2 are in progress in parallel: user validation is pending; governance rules are owner-approved and the project owner is initial maintainer; GitHub settings remain pending. An independent reviewer is required before Stage 3 architecture is approved, but is not a blocker for early research. A local Python JSON ledger with OS-locked cooperating writers and a disposable three-process Go local devnet exist for testing; there is no independently operated public testnet or mainnet.

GitHub will coordinate the work, specifications, reviews, tests, and releases. The live network must eventually run on infrastructure controlled by multiple independent operators. A testnet is a required safety stage on the way to mainnet, not the final product.

A stage is complete only when its exit gate is reviewed and recorded. If a security or operational gate fails, pause and fix it; do not skip ahead to launch.

## Stage 1 — Define and validate ORBIT's user need (in progress)

**Proposed purpose:** transparent, low-cost digital payments and reward distribution for independent online creators and contributors.

- Talk to intended users and validate the problem using `docs/USER_RESEARCH_PLAN.md`; this statement is a hypothesis, not proof of demand.
- Compare existing payment and cryptocurrency options and identify a concrete, evidence-backed difference.
- Decide whether the first version supports basic payments, group reward distributions, or both; avoid adding complex features without a demonstrated need.
- Define measurable fee and settlement goals, including what costs outside the network are excluded.
- Record the product requirement: individual payment details private by default, with public verification of accounting. Define which fields and metadata must remain private and what the public verifier must prove.
- Treat peace and cooperation as aspirations, not outcomes a currency can guarantee.

**Exit gate:** a documented user problem, evidence from intended users, v1 scope, measurable success criteria, and a clear non-goals list. No price or adoption claims.

## Stage 2 — Establish project governance and safety (in progress)

- Owner-approved interim rules are recorded in `GOVERNANCE.md`; review `CONTRIBUTING.md` and `SECURITY.md` alongside them before inviting external contributors.
- Confirm the final project name (ORBIT remains a working title); Apache-2.0 has been selected and added in `LICENSE`.
- The project owner is the initial maintainer. Appoint additional maintainers as needed.
- Configure default-branch protection, review requirements, secret scanning, and private vulnerability reporting in GitHub using `docs/REPOSITORY_SETTINGS.md`.
- Record important technical decisions using `docs/decisions/TEMPLATE.md` and disclose relevant conflicts of interest.
- Keep private keys, seed phrases, credentials, and funds out of GitHub and CI.
- Recruit an independent technical/security reviewer before the Stage 3 architecture is approved. This is not a blocker for Stage 1 user research or early comparison of options.

**Exit gate:** approved governance/security policies, a published license, an initial maintainer, and verified GitHub protection/reporting settings. Independent review remains a hard gate before the Stage 3 protocol/privacy architecture is approved; no production code or release is implied by completing this stage.

## Stage 3 — Choose the technical architecture and threat model

- Evaluate the owner-approved BFT proof-of-stake candidate first, compare concrete frameworks with alternatives, and assess expected operators, security assumptions, and resource limits using `docs/CONSENSUS_AND_THREAT_MODEL.md`.
- Specify how nodes discover each other, validate transactions, handle forks or outages, and recover from upgrades.
- Identify attacks the system must resist, including spam, Sybil behavior, censorship, and concentration of block production.
- Specify the privacy threat model and compare established ways to prove accounting correctness without exposing individual payment details; include metadata leakage and proof-verification costs.
- Prefer well-studied cryptographic libraries and consensus components; do not invent cryptographic primitives.

**Exit gate:** a reviewed architecture and threat model with explicit trade-offs, examined by an independent person with relevant security/cryptography expertise. Do not approve the protocol/privacy architecture until that reviewer is identified and has reviewed it; this is an early design review, not the full Stage 8 audit.

## Stage 4 — Design monetary policy and genesis transparently

- Specify issuance, transaction fees, supply rules, and any validator or miner incentives using `docs/MONETARY_POLICY_DRAFT.md` as the open-questions list.
- Model how the network starts securely and how power or rewards could become concentrated.
- Document any proposed genesis allocation, including recipients and rationale; do not hide allocations or imply guaranteed value.
- Review the design for abuse, sustainability, and user risks before implementation locks it in.

**Exit gate:** a public, testable monetary-policy proposal with assumptions and alternatives. No sale, fundraising, or real-value token at this stage.

## Stage 5 — Publish the protocol specification and local prototype

**Current status:** the Python package is a local JSON-ledger demo with OS-locked cooperating writes, and the Go/Cosmos scaffold passes a disposable three-validator CI smoke test. The Go testnet profile is still local and valueless; the V0.1 specification at `docs/ORBIT_L1_TESTNET_SPEC_V0.1.md` is a decision draft with blockers. Neither implementation is a public/independently operated network, and neither implements ORBIT's privacy aspiration. Stage 5's exit gate has not passed.

- Resolve the blockers in [`docs/ORBIT_L1_TESTNET_SPEC_V0.1.md`](ORBIT_L1_TESTNET_SPEC_V0.1.md), then approve that testnet-only specification before implementing its parameters. The draft does not approve mainnet, token economics, or privacy architecture.
- Build a small reference implementation and deterministic tests from the specification.
- Test invalid transactions, replay attempts, malformed inputs, restarts, and network partitions.
- Test accounting invariants and privacy-proof failures, including double spends and unauthorized issuance; verify public data does not expose details the specification says must remain private.
- Use only valueless test coins and throwaway test keys.

**Exit gate:** independent reviewers can run the tests and verify that the implementation follows the specification. This is engineering work toward mainnet, not the delivered currency.

## Stage 6 — Build the node and essential user tools

- Implement the node, command-line tools, wallet, and stable developer interfaces needed for basic use.
- Keep wallet keys locally controlled; document backup and recovery without collecting users' secrets.
- Add integration, compatibility, load, and failure-recovery tests.
- Produce reproducible builds and document how users verify releases.

**Exit gate:** multiple nodes and wallets can complete the intended basic workflow in a controlled devnet, with no real funds involved.

## Stage 7 — Run a public, independently operated testnet

- Recruit operators who control their own machines and are not all part of one organization.
- Publish setup, upgrade, monitoring, and incident-reporting instructions.
- Exercise outages, malicious peers, spam, chain splits, software upgrades, and recovery.
- Clearly label all testnet coins as valueless and non-redeemable.

**Exit gate:** the testnet continues without GitHub Actions or one maintainer's machine, and operators can independently verify node behavior. Record and fix failures before proceeding.

## Stage 8 — Independent security, economic, operational, and legal review

- Arrange external security review of consensus, implementation, wallet/key handling, and release process.
- Obtain independent cryptographic review of privacy proofs and public accounting guarantees; resolve critical findings.
- Run fuzzing, adversarial simulations, load tests, and incident-response drills.
- Review monetary incentives and decentralization risks independently.
- Review applicable legal and operational obligations with qualified people before public launch.
- Publish findings and remediation status; an audit is not a guarantee of safety.

**Exit gate:** no unresolved critical issues, fixes are verified, and independent reviewers and operators agree the launch risks are understood.

## Stage 9 — Mainnet readiness and launch preparation

- Confirm diverse, independent node operators and documented minimum operating requirements.
- Freeze and review the mainnet protocol, genesis parameters, software versions, and launch procedure.
- Verify release artifacts, signatures, backups, monitoring, incident response, and upgrade governance.
- Publish clear user documentation, risks, fees, supply rules, and known limitations before anyone relies on the network.
- Stop the launch if any critical security or operational condition is unmet.

**Exit gate:** a public go/no-go review with signed approvals from the responsible maintainers and independent reviewers. No deadline overrides this gate.

## Stage 10 — Launch, operate, and maintain the mainnet

- Launch only after Stage 9 passes; monitor independent node diversity, network health, and user-impacting incidents.
- Publish release notes and security advisories, respond to vulnerabilities, and support safe upgrades.
- Keep governance, monetary policy, and any changes to consensus transparent and reviewable.
- Continue independent security reviews and improve documentation and user support.
- Communicate accurately: never promise returns, guaranteed security, or guaranteed social impact.

**Ongoing gate:** if the network cannot be operated safely or independently, communicate the issue and use a documented pause or recovery process rather than concealing it. Stage 10 is ongoing; a mainnet launch is not the end of the work.
