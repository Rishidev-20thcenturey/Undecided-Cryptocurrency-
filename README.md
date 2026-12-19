# ORBIT (working title)

ORBIT aims to become a GitHub-managed, open-source project whose intended destination is an independently operated cryptocurrency network for transparent, low-cost digital payments and reward distribution for independent online creators and contributors.

> **Current status: experimental development only.** The Python package is a local JSON-ledger demo with signed test transfers, batch payouts, and OS-locked writes from cooperating local processes. It has no distributed consensus, and its faucet is unauthenticated. The separate Go/Cosmos SDK scaffold passes CI's disposable three-validator smoke test, including committed-height bank queries and a small ordinary transfer. Neither implementation is a public or independently operated network. There are no privacy proofs or mainnet, and all test units have no value. This is not an investment offer.

## The goal

Build carefully and in public toward a real, independently operated network. The long-term final goal is an active social currency used for real transactions on that network, in the broad category of public native cryptocurrencies such as Bitcoin and Ether. That comparison describes the destination only; it does not promise equivalent technology, adoption, value, or safety. A testnet and independent review are required steps on the way—not the final goal. A core design goal is private individual payment details with publicly verifiable accounting; the technical approach is not selected or proven yet. Peace is an aspiration behind the project, not something a cryptocurrency can promise to deliver.

## What “managed through GitHub” means

GitHub can be our home for source code, specifications, proposals, code review, automated tests, and releases. It must **not** be the consensus engine or the only place live blockchain data exists. GitHub is a centralized service, and GitHub Actions are not always-on, independently operated validator nodes.

A genuinely independent live network would eventually need node operators running the software on systems they control. If we use GitHub alone with no outside node operators, we can build and test a prototype, but we cannot honestly call it an independently operated live cryptocurrency.

## Safety rules for the early project

- Start with software and testnet coins that have no real-world value.
- Never put wallet seeds, private keys, or funds in this repository, an issue, or a GitHub Actions secret.
- No presale, paid listing, or claims of profit or guaranteed social impact.
- Do not launch a mainnet until the protocol, threat model, operations, and independent security review are ready.

## Run the local Python ledger

See [Local ledger quick start](docs/LOCAL_LEDGER.md) for setup and commands to create test wallets, faucet valueless units, send transfers, distribute batch rewards, and verify the local ledger. Do not use real funds or real user data.

## Run the local Go devnet smoke test

See [Local multi-node Go devnet](docs/MULTI_NODE_DEVNET.md) for the experimental Cosmos SDK scaffold and the disposable three-validator smoke test. It requires Go 1.26.11; it is not a public testnet or an independent-operator test.

## Start here

- [Local ledger quick start](docs/LOCAL_LEDGER.md): run the valueless local transfer/payout demo.
- [Local multi-node Go devnet](docs/MULTI_NODE_DEVNET.md): build and smoke-test three disposable local validators.
- [Project charter](docs/PROJECT_CHARTER.md): principles and decisions still to make.
- [10-stage roadmap](docs/ROADMAP.md): path from defining the user need to ongoing mainnet operations.
- [User-research plan](docs/USER_RESEARCH_PLAN.md): validate the creator/contributor use case.
- [Consensus options and threat model](docs/CONSENSUS_AND_THREAT_MODEL.md): compare options without locking a protocol prematurely.
- [Architecture recommendation](docs/ARCHITECTURE_RECOMMENDATION.md): a provisional BFT proof-of-stake candidate, with gates and trade-offs.
- [ORBIT v0.1 build baseline](docs/ORBIT_BASELINE.md): a concrete development target, with mainnet decisions still gated.
- [Framework evaluation](docs/FRAMEWORK_EVALUATION.md): first-pass review of Cosmos SDK + CometBFT as a candidate stack.
- [Monetary-policy draft](docs/MONETARY_POLICY_DRAFT.md): supply, fees, rewards, and genesis questions.
- [ORBIT-L1 Testnet Protocol Specification v0.1](docs/ORBIT_L1_TESTNET_SPEC_V0.1.md): decision draft for testnet identity, rules, interfaces, recovery, and acceptance criteria; open decisions are explicitly marked.
- [Earlier protocol requirements outline](docs/PROTOCOL_SPEC_DRAFT.md): superseded for V0.1 testnet planning; retained as background.
- [Privacy and public auditability](docs/PRIVACY_AND_AUDITABILITY.md): the privacy requirement and verification gates.
- [Governance](GOVERNANCE.md), [contributing](CONTRIBUTING.md), and [security reporting](SECURITY.md): project policies.
- [GitHub settings checklist](docs/REPOSITORY_SETTINGS.md): manual repository protection tasks.

Protocol, consensus, supply, programming language, final project name, ticker, and launch model remain undecided. Project materials are licensed under Apache-2.0; see [LICENSE](LICENSE). No real asset exists or should be presented as live.
