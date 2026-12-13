# Character Decisions Graph (`v0.4` Core Reference — Expanded through `v0.19.5`)

> **Sync Note (`v0.19.5`):** The core lifecycle flow below traces the foundational `v0.4` loop; as of `v0.19.5`, the live engine exposes **133 registered commands** across `internal/sim/commands*.go` covering duration bonds, unions/COLA, credit & auto/commercial loans, `43` store/license/cert/plan catalog items, multi-stage fertility/IVF/surrogacy/adoption & marital-gain/prenup divorce, full `T1–T3` crime/prison/syndicate/RICO/WITSEC, civic office & campaigns, identity/heritage/transition & pronoun policy, and bilingual book memoirs.

Complete reference graph of every core decision available to a character in Worldline from Age 0 through Retirement, Death, and Dynastic Succession. All commands, age gates, implementation durations, and risk rules reflect the live simulation engine (`internal/sim` + `packs/modern-2026`).

---

## 1. Master Life-Cycle Decision Flow

```mermaid
flowchart TD
    Launch["New Life Launch Screen (Age 0)"] --> ModeRandom["Random Birth Mode (Birth-Weighted Country & City)"]
    Launch --> ModeSandbox["Sandbox Mode (Pick Birth City + Timelines + Character Switch)"]
    ModeRandom --> Childhood["Early Childhood (Age 0-5)"]
    ModeSandbox --> Childhood

    Childhood --> FocusYouth["Choose Focus: Rest & Recharge / Study & Learn / Build Relationships"]
    Childhood --> YouthEvents["Childhood Life Events (Early Curiosity)"]
    Childhood --> School["School Years (Age 6-17)"]

    School --> FocusYouth
    School --> SchoolEvents["School & Teen Events (After-School Club / Classmate Help / Side Project / Exams)"]
    School --> YouthSocial["People & Family: Spend Time Only (Age < 18)"]
    School --> YouthGrants["Occasional Free Study Grants (Age 10-17, ~1.2/yr)"]
    School --> Age18["Coming of Age (Age 18 — Career, Money, Marriage Unlocked)"]

    Age18 --> AdultLoop["Adult Core Loop (Live Auto-Tick + Planned Decision Queue)"]

    AdultLoop --> LifeTab["[1] Life: Focus, Life Events, Multi-Choice Opportunities, Planned Queue"]
    AdultLoop --> MoneyTab["[2] Career & Money: Jobs, Businesses, Investing, My Stuff & Shop"]
    AdultLoop --> WorldTab["[3] People & World: Social/Family, Cities/Relocation, Politics, Tech, Legal"]

    LifeTab --> Queue["Planned Decision Queue (1-2 Months Implementation Time)"]
    MoneyTab --> Queue
    WorldTab --> Queue
    Queue --> AdultLoop

    AdultLoop --> RetireCheck{"Age >= 55 & Voluntary Retire?"}
    RetireCheck -- Yes --> EndScreen["End of Life & Dynastic Succession Screen"]
    AdultLoop --> DeathCheck{"Health == 0 or Max Lifespan?"}
    DeathCheck -- Yes --> EndScreen

    EndScreen --> HeirCheck{"Eligible Adult Heir (Age 18+)?"}
    HeirCheck -- Yes --> PassHeir["Continue Dynasty (PassToHeir: Estate Transfer - Inheritance Tax - 5% Probate)"]
    PassHeir --> AdultLoop
    EndScreen --> NewLife["Start a New Life (Age 0)"]
    NewLife --> Launch
    EndScreen --> Dossier["Read Full Life Dossier"]
```

---

## 2. Career, Business, Investing & Stuff Decisions (`[2] Career & Money`, Age 18+)

```mermaid
flowchart TD
    MoneyRoot["[2] Career & Money (Age 18+)"] --> SubJobs["Jobs & Lifestyle"]
    MoneyRoot --> SubBiz["My Businesses"]
    MoneyRoot --> SubMkts["Markets & Bonds"]
    MoneyRoot --> SubItems["My Stuff & Shop"]

    %% Jobs & Lifestyle
    SubJobs --> ApplyJob["Apply for Role (1m · Stochastic Odds 5%-95% · +3 Stress)"]
    ApplyJob --> JobSuccess["Hired: Monthly Salary - Income Tax + Annual +8% Merit Raise"]
    ApplyJob --> JobFail["Rejected: Life Story Log + Interview Stress"]
    SubJobs --> SetLifestyle["Change Lifestyle (1m · Frugal / Modest / Comfortable / Luxury)"]
    SubJobs --> Retire["Voluntary Retirement (Age >= 55 · Instant · Opens End Screen)"]

    %% Businesses
    SubBiz --> StartSelf["Start Self-Managed Business (2m · Max 2 Self-Managed · Risk 25%-92%)"]
    SubBiz --> StartGM["Start Business w/ Manager (2m · 0 Mgmt Stress · Unlimited · Risk 25%-92%)"]
    StartSelf --> BizWin["Founded: Seed Capital Invested -> Monthly Revenue & EBITDA"]
    StartGM --> BizWin
    StartSelf --> BizFail["Failed Launch: 35% Sunk Cost Lost + +4 Education"]
    StartGM --> BizFail
    BizWin --> BizLevers["Adjust 4 Levers & Manager (1m · Staff 1-250 / Pricing / Marketing / Reinvest / Hire GM)"]
    BizWin --> BizDebt["Take Corporate Credit Line (1m · Debt Covenant Underwriting)"]
    BizWin --> BizExit["Sell Business (2m · 4x Capped TTM EBITDA + Cash - Debt - Cap Gains Tax)"]

    %% Markets & Bonds
    SubMkts --> EasyMode["Easy Investing Mode (Default)"]
    SubMkts --> ProMode["Pro Manual Mode ([M] Toggle: 36 Indices + Sovereign Duration Bonds)"]
    EasyMode --> EasyBond["1. Safe Savings: Home Government Bonds (1m)"]
    EasyMode --> EasyIndex["2. Balanced Local Index Fund (1m)"]
    EasyMode --> EasyTech["3. Global Technology Growth Fund (1m)"]
    EasyMode --> AutoInvest["Toggle Monthly Auto-Invest ([A]: Off / Safe / Index / Tech)"]
    EasyMode --> EasySell["Cash Out / Sell Holding (1m)"]
    ProMode --> BuyEq["Buy Equity Shares (1m · Auto-FX + Dividends)"]
    ProMode --> SellEq["Sell Equity Shares (1m · Cap Gains Tax)"]
    ProMode --> BuyBond["Buy Sovereign Bond (1m · Policy Rate Coupon)"]
    ProMode --> SellBond["Redeem Sovereign Bond (1m)"]

    %% Items & Homes
    SubItems --> BuyItem["Buy Shop Item (1m · 43 Catalog Items across 5 Store Aisles, Licenses, Certs & Plans)"]
    SubItems --> SellItem["Sell Owned Item (1m · Liquidity-Adjusted Resale)"]
    SubItems --> Mortgage["Buy Home w/ Mortgage (2m · 45% DTI Underwriting · 12m Occupancy Lock)"]
    SubItems --> ToggleRent["Toggle Primary Home vs Rented Investment (1m · After 12m Lock)"]
```

---

## 3. People, World, Politics, Biotech & Legal Decisions (`[3] People & World`)

```mermaid
flowchart TD
    WorldRoot["[3] People & World"] --> SubPeople["People & Family"]
    WorldRoot --> SubWorld["World & Cities"]
    WorldRoot --> DeepWorld["Policy, Longevity & Legal (via [/] Actions Palette)"]

    %% Social & Family
    SubPeople --> SpendTime["Spend Time (1m · Any Age · +Trust, -Stress)"]
    SubPeople --> SendGift["Financial Support (1m · Age 18+ · +Trust)"]
    SubPeople --> MentorIntro["Mentor Introduction (1m · Age 18+ · +Reputation)"]
    SubPeople --> Marry["Marry (1m · Age 18+ Both Parties · Shared Household)"]
    Marry --> Divorce["Divorce (1m · Marital-Gain / Prenup Split & Annulment)"]
    SubPeople --> HaveChild["Welcome Child (1m · Multi-Month TTC, Gestation, IVF, Surrogacy & Adoption)"]
    SubPeople --> PassToHeir["Pass Dynasty to Heir (Age >= 55 or Death · Heir Age 18+)"]
    SubPeople --> SwitchSandbox["Switch Active Character (Instant · Sandbox Mode Only)"]

    %% World & Cities
    SubWorld --> Relocate["Move to Active City (2m · Relocation Cost + Exit Tax if Applicable)"]
    SubWorld --> GlobalSearch["Global City Search ([G]: 186 Countries / 1,116 Cities)"]
    GlobalSearch --> PromoteMove["Promote Country & Relocate (2m · Upgrades Cohort to Full SFC Economy)"]
    SubWorld --> SandboxTL["Sandbox Timelines (Sandbox Mode Only)"]
    SandboxTL --> ForkTL["Fork Timeline ([K] · O(1) Snapshot Branch)"]
    SandboxTL --> SwitchTL["Switch Branch ([B])"]
    SandboxTL --> DiffTL["2-Branch Visual Timeline Diff ([D] · Common-Tick USD / Latest Heads)"]

    %% Deep World
    DeepWorld --> Lobby["Lobby Policy Campaign (1m · Stochastic · Tax Relief / Controls / Pro-Market)"]
    DeepWorld --> Biotech["Biotech Longevity Therapy (1m · +4y Bio Lifespan Offset, Max +20y)"]
    DeepWorld --> OffshoreDep["Offshore Custody Deposit (1m · CHE / SGP / CYM · +Compliance Risk)"]
    DeepWorld --> OffshoreRep["Offshore Repatriation (1m · Disclosure Levy)"]
    DeepWorld --> LegalDef["Retain Legal Defense Counsel (1m · Level 1 or Level 2)"]
```

---

## 4. Life Events & Multi-Choice Opportunities Decision Tree

```mermaid
flowchart TD
    Triggers["Simulation Event & Opportunity Triggers"] --> LifeEvents["Blocking Life Events (Auto-Pause -> Auto-Resume)"]
    Triggers --> Opps["Multi-Choice Opportunities (Auto-Modal at Age 18+ -> Auto-Resume)"]

    %% Life Events by Stage / Condition
    LifeEvents --> EvChild["Age 2-6: Early Curiosity (Picture Books vs Outdoor Play)"]
    LifeEvents --> EvSchool["Age 6-14: After-School Club / Classmate Needs Help"]
    LifeEvents --> EvTeen["Age 13-17: Teen Side Project / Graduation Exams"]
    LifeEvents --> EvAdult["Age 19-56: Early Career Crossroads / Meaningful Connection / Midlife Turning Point"]
    LifeEvents --> EvElder["Age 62-98: Sharing a Lifetime (Quiet Retreat vs Write Memoirs)"]
    LifeEvents --> EvStress["Stress Alerts: Sleepless Nights (65+) / Burnout (82+) / Executive Exhaustion (88+)"]
    LifeEvents --> EvCrisis["Crisis Events: Medical Warning (HP <= 38) / Tax Audit ($2M+) / Bankruptcy / Compliance Hearing"]

    %% Multi-Choice Opportunities
    Opps --> OppTypes["6 Opportunity Types (~1.4/yr normal · ~3.0/yr when scouting)"]
    OppTypes --> OppFull["[1] Full Commitment (Full Cost & Maximum Reward/Growth)"]
    OppTypes --> OppLight["[2] Smaller / Low-Risk Approach (Half Cost or Light Effort)"]
    OppTypes --> OppPass["[3] Pass & Recharge (Free · 0 Stress)"]
    OppTypes --> OppPin["[P] Pin Opportunity (Keep Visible Until Decided)"]
```

---

## 5. Core Command Matrix (Representative 32 of 133 Registered Commands)

> *(Extended modules add commands in `internal/sim/commands_{business,civic,conflicts_v121,credit,crime,education,estate_v133,expanded_v122,habits,health,hobbies,housing,identity_v131,legal,migration,networking_v130,politics,reproduction_v132,research,retirement,romance,social,survival,syndicate,techwaves}.go`.)*

| Command | View / Access | Age Gate | Mode Gate | Duration | Risk Model | Primary Effect |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `set_focus` | `[1] Life` | Any | All | Instant | Deterministic | Sets monthly focus (`Rest`, `Study`, `Work`, `Relationships`, `Opportunities`) |
| `set_cadence` | `[C]` | Any | All | Instant | Deterministic | Cycles step cadence (`1m` / `3m` / `12m`) |
| `resolve_interrupt` | Life Event Modal | Any | All | Instant | Deterministic* | Resolves active storylet (*Compliance Trial option is stochastic) |
| `accept_opportunity` | Opportunity Modal | 10+ (18+ modals) | All | Instant | Mixed | Executes `full` / `light` / `pass` branch (`micro_venture` full is stochastic) |
| `pin_opportunity` | Opportunity Modal | 10+ | All | Instant | Deterministic | Pins opportunity card on desk |
| `apply_job` | `[2] Jobs` | 18+ | All | 1 month | Stochastic (`5%–95%`) | Applies to career role (`onsite`/`domestic`/`regional`/`global`) |
| `set_lifestyle` | `[1]` / `[2] Jobs` | 18+ | All | 1 month | Deterministic | Changes monthly housing/living tier (`frugal`..`luxury`) |
| `retire` | `[2] Jobs` | 55+ | All | Instant | Deterministic | Voluntary retirement -> opens End-of-Life & Succession screen |
| `start_business` | `[2] Businesses` | 18+ | All | 2 months | Stochastic (`25%–92%`) | Launches venture (max 2 self-managed; unlimited with `HireManager`) |
| `set_business_levers` | `[2] Businesses` | 18+ | All | 1 month | Deterministic | Updates Headcount (1–250), Pricing, Marketing, Reinvest, Manager |
| `take_business_debt` | `[2] Businesses` | 18+ | All | 1 month | Deterministic | Draws corporate credit within covenant limit |
| `exit_business` | `[2] Businesses` | 18+ | All | 2 months | Deterministic | Sells business at `4x` capped TTM EBITDA + Cash - Debt (minus CGT) |
| `buy_asset` | `[2] Markets` | 18+ | All | 1 month | Deterministic | Buys equity shares (Easy Fund or Pro 36-Market) |
| `sell_asset` | `[2] Markets` | 18+ | All | 1 month | Deterministic | Sells equity shares (with capital gains tax) |
| `buy_bond` | `[2] Markets` | 18+ | All | 1 month | Deterministic | Buys sovereign bond paying central bank policy coupon |
| `sell_bond` | `[2] Markets` | 18+ | All | 1 month | Deterministic | Redeems sovereign bond principal |
| `buy_item` | `[2] My Stuff` | 18+ | All | 1 month | Deterministic | Purchases catalog item granting stat modifiers/tags |
| `sell_item` | `[2] My Stuff` | 18+ | All | 1 month | Deterministic | Liquidates owned item at resale value |
| `take_mortgage` | `[2]` / Palette | 18+ | All | 2 months | Deterministic | Finances home purchase (45% DTI limit, 12-month occupancy lock) |
| `toggle_property_rental` | `[2] My Stuff` | 18+ | All | 1 month | Deterministic | Switches home between Primary Residence and Rental Investment |
| `social_action` | `[3] People` | Any (`gift` 18+) | All | 1 month | Deterministic | `deepen_bond`, `gift_support`, or `mentor_intro` |
| `marry` | `[3] People` | 18+ (both) | All | 1 month | Deterministic | Forms spouse relation with shared household |
| `divorce` | `[3] People` | 18+ | All | 1 month | Deterministic | Ends marriage with marital-gain or prenup split (`annulment` when illegal) |
| `have_child` | `[3] People` | 18–58 | All | 1 month | Deterministic | Initiates multi-month TTC/gestation (or IVF/surrogacy/adoption via family modal) |
| `pass_to_heir` | End Screen / `[3]` | 55+ or Dead | All | Instant | Deterministic | Transfers estate (minus inheritance tax & 5% probate) to adult heir |
| `switch_actor` | `[3] People` | 18+ target | **Sandbox only** | Instant | Deterministic | Switches active perspective to another adult character |
| `relocate` | `[3] World` | 18+ | All | 2 months | Deterministic | Moves to active city (triggers exit tax if over threshold) |
| `promote_and_relocate` | `[G]` Global Search | 18+ | All | 2 months | Deterministic | Promotes any of 186 countries / 1,116 cities to full economy & moves |
| `lobby_policy` | `[/]` Palette | 18+ | All | 1 month | Stochastic | Funds policy campaign for tax relief, capital controls, or reform |
| `biotech_therapy` | `[/]` Palette | 18+ | All | 1 month | Deterministic | Adds +4y biological lifespan offset (cap +20y) |
| `offshore_transfer` | `[/]` Palette | 18+ | All | 1 month | Deterministic | Deposits/repatriates USD in CHE/SGP/CYM (changes compliance risk) |
| `legal_defense` | `[/]` Palette | 18+ | All | 1 month | Deterministic | Retains Level 1 or Level 2 compliance & trial defense counsel |
