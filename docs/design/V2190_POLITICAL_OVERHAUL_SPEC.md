# Birthseed `v2.20.0` Specification: Grand Political & Statecraft Overhaul

**Status:** Approved Roadmap Specification (`2026-12-21`; Wave K = `v2.20.0`)  
**Target Release:** `v2.20.0` (Wave K)  
**Predecessor:** [`V2180_CLINICAL_DISABILITY_JUSTICE_MIGRATION_SPEC.md`](./V2180_CLINICAL_DISABILITY_JUSTICE_MIGRATION_SPEC.md)  
**Architectural Constraints:** Strict acyclic package DAG (`internal/systems/politics` imports ONLY `kernel`, `domain/modern`, `statsdb`), 128-bit SFC ledger conservation (`VerifyConservation`), two-phase `Plan == Execute` commands, `omitempty` backward snapshot compatibility with `v1.0.0`/`v2.0.0`, and full TUI + WebUI/Electron parity.

---

## 1. Strategic Goal

Transforms `internal/domain/modern/civic.go`, `internal/systems/politics/`, and `internal/sim/commands_civic.go` from a 4-rung stochastic office ladder into a deep, replayable **Political, Parliamentary & Post-Presidency Simulation** calibrated across all 186 countries and 5 regime types (`CPARM`, `CPRES`, `MDP`, `OPB`, `MJA`).

---

## 2. Political Parties, Nominations & Founding a Party (`J1`)

- **Persistent National Political Parties (`PartyState` on `CountryComponent`, `omitempty`)**:
  - Every country maintains 3–6 structured parties (or ruling bloc + permitted minor parties / banned opposition in `MDP`/`OPB`), each with `ID`, `IdeologyAxis` (economic + institutional), `SeatShareBps`, `ApprovalPct`, `TreasuryBalance`, and `LeaderID`.
- **Three Distinct Nomination Pathways (`declare_candidacy`)**:
  1. **Major Party Nomination**: Requires party membership, internal **Primary / Endorsement Contest** (`CmdContestPrimary`), and caucus loyalty; grants strong party machinery, fundraising match, and ballot-access lift.
  2. **Minor / Third-Party Nomination**: Lower primary barrier, niche ideological base, high media-attention volatility, kingmaker potential in proportional parliamentary systems.
  3. **Independent Candidacy**: Signature-petition threshold, self-funded / grassroots escrow, zero party whip discipline, high-upside reformer identity.
- **Founding & Leading a Party (`CmdFoundPoliticalParty`, `CmdSetPartyPlatform`)**:
  - Experienced politicians or high-reputation civic/business figures can launch a new party, recruit NPC candidates, contest national seat share across election cycles, and serve as **Party Leader**.

---

## 3. Expanded Constitutional Office Ladder (`J2`)

Splits merged rungs and introduces authentic executive/legislative/ministerial roles:
- **Local & Regional Executive**:
  - `R1`: **Local / City Councilor**
  - `R2`: **Mayor**
  - `R3-Exec`: **Governor / Regional Premier** (distinct from national legislators; controls regional infrastructure, policing, housing zoning, and disaster response)
- **National Legislative & Party Leadership**:
  - `R3-Leg`: **Member of Parliament (MP) / Senator**
  - `R3-Lead`: **Parliamentary Speaker / Whip / Party Leader** (controls floor agenda, committee bills, and coalition discipline)
- **National Executive & Cabinet**:
  - `R4-Cab`: **Named Cabinet Minister** (*Finance*, *Foreign Affairs*, *Health*, *Education*, *Defense*, *Justice*) — appointable via coalition deal or PM/President selection, unlocking portfolio-specific macro/legal/diplomatic levers.
  - `R4-VP`: **Vice President / Deputy Prime Minister** (succession line + tie-breaking vote).
  - `R5`: **President / Prime Minister** (full national budget, veto, foreign-policy treaties/sanctions, and cabinet appointment authority).

---

## 4. Coalitions, Legislation, Budget Statecraft & Constitutional Impeachment (`J3`)

- **2D Spatial Voting (`Downs / Enelow–Hinich`), Seat Allocation & `Laver–Sergenti` Coalition Stability (`~0.04 ms/tick`)**:
  - Replace the 4-line election argmax (`politics/system.go:167`) with a 2D policy space (`x_econ`, `x_inst` $\in [-1,+1]^2$) evaluated over **7 live socio-economic voter blocs** (`Working`, `Middle`, `Affluent`, `Rural`, `Urban`, `Youth`, `Retiree`) whose weights and ideal points shift endogenously with country demographics, Gini, inflation, and unemployment (`softmax` utility + incumbency valence).
  - Allocate seats via exact **D'Hondt PR** (`CPARM`, 3–5% threshold) or empirical **Cube Law (`v^2.6`, `CPRES`/FPTP)**; form **Minimal-Winning-Connected Coalitions (`MWCC`)** minimizing ideological diameter $D(C)$ where monthly no-confidence collapse hazard scales quadratically with $D(C)^2$.
  - Make `CountryComponent.RuleOfLaw` and `CorruptionIndex` live endogenous state variables updated quarterly from coalition institutional axis, exposed `EventSecretExposed` scandals, prosecution resilience, and `Debt/GDP` stress (feeding tax leakage, sovereign spreads, and business permitting delays).
- **Multi-Stage Legislative Process (`CmdDraftLegislation`, `CmdNegotiateAmendment`)**:
  - Replaces the single stochastic bill roll (`commands_civic.go:765-777`) with a 3-stage loop: **Committee Draft -> Floor Amendment Compromise** (trade concessions for swing votes, lobbyist/union backing, or party-whip enforcement) **-> Final Passage & Executive Veto / Supermajority Override**.
- **Annual National Budget Allocation (`CmdSetNationalBudget`)**:
  - Heads of government and Finance Ministers balance Tax Rates, Healthcare/Education Funding, Welfare/Pensions, Defense, and Infrastructure against Sovereign Debt/GDP, Bond Yields, and Voter Approval (wiring directly into `internal/systems/macro` and `markets`!).
- **Formal Constitutional Impeachment, Censure, Recall & Citizen Voting**:
  - Decouples constitutional removal from criminal embezzlement (`commands_civic.go:1280`): low approval + high `ScandalHeat` or constitutional overreach triggers a formal **Legislative Impeachment / Censure / Voter Recall** proceeding (requiring supermajority vote in legislature or recall election) with distinct political vs criminal outcomes.
  - Allow non-politician adult citizens to **cast a vote in national elections** (`CmdCastElectionVote`) influencing local turnout/civic engagement & Chronicle beats.

---

## 5. Post-Presidency & Elder Statesperson Loop (`J4`)

Unlocks automatically upon completing a term as Head of State/Government (President, PM, or senior Cabinet/Governor statesperson):
- **Ex-Leader Pension & Protective Detail**: Statutory SFC-conserved lifetime former-leader pension and optional protective security.
- **Political Memoir Advance (`CmdPublishPoliticalMemoir`)**: High-advance publishing deal integrated with `internal/chronicle` & `CompCreative` (royalties + legacy reputation boost).
- **Presidential Library & Policy Foundation (`CmdEstablishPresidentialFoundation`)**: Dedicated prestige & endowment loop funding scholarships, public-health initiatives, or diplomatic summits (`MemoryAnchors` + legacy score).
- **Special Diplomatic Envoy & International Mediation (`CmdAcceptEnvoyMission`)**: Post-office missions mediating bilateral `RelHistoricalScar` conflicts (`v2.15.0`), negotiating trade pacts, or advising international summits.

---

## 6. Verification & Acceptance Gate (`v2.20.0`)
1. `make check` (`depguard` strictly enforcing zero sibling imports in `internal/systems/politics`), `TestDeterminism -count=5`, `v1.0.0`/`v2.0.0` golden save compatibility.
2. Dedicated tests covering all 5 regime families (`CPARM`/`CPRES`/`MDP`/`OPB`/`MJA`), coalition seat math, veto/override, no-confidence, constitutional impeachment vs criminal indictment, and SFC conservation across campaign escrow, budgets, and post-presidency pensions.
3. `tools/balance -mc -seeds 200 -strict` (`ArchOptimizerBot`) + Playwright Chromium E2E + `axe-core` + visual TUI/WebUI PNG inspection.
