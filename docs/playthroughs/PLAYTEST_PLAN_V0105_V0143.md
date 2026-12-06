# Worldline Pre-`v0.15.0` Consolidated Playtest Plan (`v0.10.5`–`v0.14.3`)

## 1. Branch Status & Quick-Start Launch

- **Playtest Branch:** `playtest/v0105-v0143` (unmerged; `main` stays cleanly anchored prior to playtest sign-off)
- **Worktree Path:** `.worktrees/playtest-v0105-v0143`
- **Binary:** `./bin/worldline` (built from `cmd/worldline`, reports `worldline 0.14.3`)
- **Default Debug Run Log:** `~/.local/share/worldline/logs/latest.log` (override with `--log-file <path>`, or `--log-file off`)

### Launch Commands

Run from repo root via the wrapper script (auto-builds `./bin/worldline` if missing, or pass `--rebuild`):

```bash
# Direct run from primary repo root (auto-resolves worktree working dir)
./.worktrees/playtest-v0105-v0143/scripts/playtest.sh en --no-config
./.worktrees/playtest-v0105-v0143/scripts/playtest.sh ru --no-config

# Force rebuild and pass extra binary flags
./.worktrees/playtest-v0105-v0143/scripts/playtest.sh en --rebuild --seed 2026 --currency usd --units metric
```

Or run from inside `.worktrees/playtest-v0105-v0143`:

```bash
# Wrapper script / Makefile target
./scripts/playtest.sh en --no-config
make playtest ARGS="en --no-config"
make playtest ARGS="ru --no-config"

# Verify binary version
./bin/worldline --version

# Direct binary examples
./bin/worldline --lang en --no-config
./bin/worldline --lang ru --no-config
./bin/worldline --lang en --seed 2026 --currency usd --units metric
./bin/worldline --lang en --ascii
./bin/worldline --lang en --nerd-fonts
```

### Universal Navigation & Controls

- **Launch Screen:** `[L]` EN/RU toggle, `[V]` Icons (`Unicode`/`Nerd Fonts`/`ASCII`), `[G]` (`[П]` RU) Birth Region / 186-country Sandbox picker, `[Ctrl+B]` Sandbox Family Background.
- **Core Clock & TUI Controls:** `[Space]` Play/Pause, `[Tab]` Minimize blocking modal into Opportunities dock, `[/]` or `[Ctrl+P]` 8-category Actions Hub, `[i]` Inspector Drawer, `[F2]` Persistent Settings, `[Ctrl+A]` Whole-Character Autopilot toggle, `[?]` / `[F1]` Help.
- **Tabs & Search:** `[1] Life`, `[2] Career & Money`, `[3] People & World`, `[5] Items`, `[G]` Global 186-country / 1,116-city SimLOD search, `[J]` Life Journal Progress Graph, `[E]` Life Dossier.

---

## 2. Consolidated Scope (`v0.10.5`–`v0.14.3` + Pre-Engineering Audits)

| Release | Domain & Key Additions |
| :--- | :--- |
| **`v0.10.5`** | 3-surface split (`Store` across 4 aisles, `Credentials` board licenses/permits, `Subscriptions` plans & insurance), depreciation resale, functional item buffs, `[A]` aisle filters, `[L]` Credentials, `[P]` Plans & Insurance |
| **`v0.11.0`** | 4-regime/3-tier healthcare & paid sick leave across 186 sovereigns, WHO raw Gompertz-Makeham mortality from Age 0, acute/injury/chronic 3-channel morbidity, `internal/systems/health`, therapies, sabbaticals, medical leave, pets |
| **`v0.11.1`** | 3 WHO-calibrated habit/substance tracks (`smoking`, `alcohol`, `substance`), H2 hybrid relapse UX (`Stress < 80` interactive Craving Temptation vs `Stress >= 80` auto-lapse), `rehab` outpatient/inpatient, Youth Truancy & Bad Company (`"bad_influence"` peers, 3 youth storylets) |
| **`v0.11.2`** | 10 hobby disciplines (Sports/Arts/Tech), soft-capped skill & stress buffer integration, youth teams, Athletic/STEM university scholarships, 14 pro-career roles (Athlete post-30 senescence & coaching retirement), competitions & creative royalties |
| **`v0.12.0`** | Categorized Contacts, 6 organic partner discovery funnels + `[D]` Online Dating Sites/Apps (match expiry, ghosting, verification/catfishing), 6-factor compatibility, shared housing `-35%` living cost, 8-stage courtship lifecycle |
| **`v0.12.1`** | Visible `Strain` escalation, Active Disputes (`[R]` 6-action resolution + couples counseling), 4 selectable Household Finance schemes (`[U]` Modal), `CmdDraftPrenup`, 186-country Divorce Overhaul (equitable/community split, alimony contracts, `PHL`/`SAU` rules), 6 crisis storylets |
| **`v0.12.2`** | `RelFling`, steady/common-law 24m cohabitation upgrade, strict zero-bigamy/single-edge invariants, secret infidelity (`CmdStartAffair`) + discovery/scandal storylets, consensual Open/Polyamory (cap `<= 3`), Contraception (`[K]` Modal), casual-encounter pregnancy & `child_support` |
| **`v0.13.0`** | Priority Social Circles (`[O]` Modal: 5 circles `Off/Low/Norm/High`), up to 3 `[N]` VIP pins, City-Hub & University prestige coupling (`MetaInfluence`), life-stage NPC spawning (Teacher/Coach/Professor/Boss/Mentor/Protege/Rival/Investor/Client), `FavorBalance` gifts/recommendations/warm intros/VC investor pitches, Age `16–20` apprenticeships |
| **`v0.13.1`** | Personal identity (`BiologicalSex`, `GenderIdentity`, `RomanticOrientation`, `TransitionState`), 5-axis 186-country Family & Identity Law matrix, `discreet_mode`, opt-out law enforcement & asylum gating, 52 ethnic naming pools + Hamilton heritage blending, 12 canonical religions, Pew generational belief switching, statutory Church Tax (`DEU`, `AUT`, `CHE`, `FIN`, `SWE`, `DNK`) & opt-out, `[life:identity_beliefs]` Identity & Beliefs modal |
| **`v0.13.2`** | Clinical Trying-to-Conceive (ACOG/ASRM age curve, `BioSexFemale` single-pregnancy lock), 9m gestation & `PrenatalPrepTier`, age 35+ screening, hospital delivery OOP, statutory Parental Leave (`CmdEndParentalLeaveEarly`), Fertility Cryopreservation, 3m IVF/ART cycles, 12–15m Surrogacy & 4–24m Adoption via `[H]` Family Planning modal |
| **`v0.13.3`** | Contested child custody hearings & `child_support` termination on co-parent death, Formal Wills (`[B]` Estate & Wills modal: `2%` vs `5%` probate), 186-country Forced Heirship (`common_law_free`, `civil_law_forced`, `cis_dependent_reserve`, `islamic_faraid`), Family Business succession continuity, actuarial Term Life Insurance (`2x`/`5x`/`10x`), Playable Minor-Heir `< 18` Guardianship Trust |
| **`v0.14.0`** | Reason-gated global entry across 186 sovereigns (7 free-movement blocs, Skilled Work sponsorship, Investor/Golden Visas, PR & Citizenship clocks, Crisis/SOGIESC Asylum), unified relocation price quotes in `World & Cities` & `GlobalSearch` (`Ctrl+V`), rolling 183-day + OECD Art. 4(2) tax residency, irregularity/deportation/5y bans, native birth languages + courses/immersion, `[V]` (`[м]` RU) Visas, Languages & Citizenship modal |
| **`v0.14.1`** | Full Study Abroad (`[U]` Education Modal `[C]`/`[`/`]` destination bar, B2+ language gates, `VisaStudent` part-time caps, post-study work bridges), age `18–30/35` Working Holiday & SWT (`VisaWorkingHoliday` bilateral reciprocity, 6m employer caps, month `9..12` sponsorship offer), International Marriage & sham scrutiny, unified `[F]` Accompanying Family toggle across moves/visas/study |
| **`v0.14.2`** | 32 fictionalized global MNCs (`packs/modern-2026/mncs.yaml`), Intra-Company Transfers (`CmdRequestICT` via `[T: MNC Transfer]`, `$0` actor move cost, expat housing stipend), `CmdOpenForeignSubsidiary`, separation of foreign `expat_posting` vs domestic/regional `business_trip`, Digital Nomad Visas (`ESP` Beckham, `PRT` IFICI, `HRV` 0%, `THA`, `EST`, `ARE`, `JPN`, `KOR`, etc.), US Citizenship-Based Taxation (`FEIE` + `FTC`), Nomad Burnout & PE risk |
| **`v0.14.3`** | Complete 186-country 4-tier Conscription catalog (Universal Active, Selective Lottery, De Jure/Suspended + peacetime registration beats, Volunteer/Non-Militarized), `conscription_callup_notice` birthday interrupt, uni deferments, *Zivildienst*, statutory buyouts (`TUR` `bedelli`, `GRC`, `ARM`, etc.), `MEX` weekend SMN, Swiss `3%` exemption tax (`CHE`), full-time career/uni pauses + conditioning + `[Veteran]` prestige bonus, draft evasion & border arrest, Desk `Service` strip |
| **Audits** | Included via cherry-pick (`docs/design/PRE_ENGINEERING_AUDITS_V011_V018.md`): readiness audits spanning `v0.11`–`v0.18` |

---

## 3. Interactive Playtest Sessions

### Session 1: Shop, Health, Habits, Truancy & Hobbies (`v0.10.5`, `v0.11.0–v0.11.2`)
- **Setup:** Sandbox start at Age `10–14` (e.g. `USA` or `DEU`), plus a secondary adult Age `20+` run for Credentials & Pro Sports testing.
- **Steps to Exercise:**
  1. In `[5] Items`, test `[A]` aisle filters (`tech_office`, `mobility`, `home_appliances`, `personal_luxury`), purchase a gear item, and verify `[P]` **Plans & Insurance** modal vs `[L]` **Credentials** modal in Career / Actions Hub (`/`).
  2. From age `10–17`, observe youth truancy events (`youth_skip_class`, `youth_peer_smoke_drink`, `youth_shoplift_dare`), `"bad_influence"` peer links in `[3] People`, and try `[Distance Peer]`.
  3. Enroll in 1–2 concurrent hobbies (e.g. Athletics + Tech/Arts via Wellness Actions Hub), advance into age `17+` to test Athletic/STEM scholarships, `CmdPublishWork`, `CmdEnterCompetition`, and entering a `sports` / `creative` / `strategy` pro track.
  4. Accumulate stress (`>= 55` / `>= 80`) or initiate a habit (`smoking` / `alcohol`), verify H2 hybrid relapse (`Stress < 80` Craving Temptation modal vs `Stress >= 80` auto-lapse to Chronicle), and test Preventive Screening, Therapy, Sabbatical, Medical Leave, and Pet adoption.
- **Checkpoints:**
  - Verify Shop vs Credentials vs Subscriptions never leak items across surfaces or show unowned `[Locked]` career licenses in Store.
  - Note morbidity lethality, therapy/rehab affordability, Pro Athlete peak salary feel, and hobby stress-relief balance (for Balance Checkpoint #2 below).

### Session 2: Dating, Finances, Disputes, Affairs & Polyamory (`v0.12.0–v0.12.2`)
- **Setup:** Sandbox Adult Age `22–28` with steady income (e.g. `SWE` or `USA` to inspect cohabitation/property rules, or `PHL` to inspect annulment vs divorce).
- **Steps to Exercise:**
  1. Open `[3] People`, toggle `[T]` Peers/Contact Detail, open `[D]` **Online Dating**, manage profile/messages/Boost subscription, and inspect 6-factor compatibility & catfishing/ghosting verification beats.
  2. Progress a partner step-by-step through `dating -> exclusive -> cohabiting -> engaged -> married` (note `-35%` shared housing savings when cohabiting).
  3. Open `[U]` **Household Finances** modal to switch between `separate`, `proportional_split`, `joint_pool`, and `partner_supported`; test drafting a Prenup before marriage.
  4. Trigger or escalate a Dispute, open `[R]` **Active Dispute & Reconciliation** modal (counseling / trial separation / compromise / divorce), verify `RelExSpouse` & alimony contract behavior.
  5. Test `[K]` **Contraception** modal (`none`, `barrier_pill`, `larc`), test either secret infidelity (`CmdStartAffair`) or proposing an Open/Polyamorous relationship (`max <= 3` cap), and check casual-encounter pregnancy & `child_support` rules.
- **Checkpoints:**
  - Verify you cannot directly marry an `acquaintance` or `app_match`, and bigamy is cleanly blocked.
  - Check dispute recovery vs breakup cadence feels fair and legible in `[3] People` and `[i]` Drawer.

### Session 3: Social Circles, Identity Law, Heritage & Religion (`v0.13.0–v0.13.1`)
- **Setup:** Compare a liberal EU/high-church-tax nation (`DEU`) against a restrictive jurisdiction (e.g. `nga_kano` or conservative region) via Sandbox Age `18–25`.
- **Steps to Exercise:**
  1. Open `[O]` **Social Circles** modal in `[3] People`, adjust circle priorities (`Off/Low/Norm/High`), inspect total monthly bandwidth cost & high-circle wage upkeep, and toggle `[N]` VIP pins (cap `3`).
  2. Use reciprocal networking actions: request a `RecommendationLetter`, request a 2nd-degree warm intro, pitch an angel/VC investor (verify SFC term sheet if owning a startup), and watch Teacher/Boss/Mentor/Rival contacts spawn by life stage.
  3. Open `Identity & Beliefs` via `[/]` Actions Hub (`life:identity_beliefs`): inspect 5-axis local law badges, toggle `discreet_mode`, test `CmdChangeName`, `CmdTransitionStep`, `CmdEnterCivilUnion` (where eligible), and `CmdChangeBelief` (watch devout parent dialogue if religious parents exist).
  4. In `DEU` (or `AUT`/`CHE`/`FIN`/`SWE`/`DNK`), verify statutory Church Tax on earned income and test `CmdChurchTaxOptOut`.
- **Checkpoints:**
  - Verify `[N]` VIP pins stop non-family contact pruning at `<= 28` and cooling floor holds.
  - Confirm `discreet_mode` protects against passive criminalization and zero innate stat bias exists across identity attributes.

### Session 4: Fertility, Pregnancy, Wills, Custody & Minor Heirs (`v0.13.2–v0.13.3`)
- **Setup:** Sandbox Married Couple Age `30–37`, optionally owning a business with an adult or minor family member.
- **Steps to Exercise:**
  1. Open `[H]` **Family Planning & Reproduction** in `[3] People`: test Trying to Conceive vs Cryopreservation vs IVF (`3m` cycles) / Surrogacy / Adoption.
  2. Upon conception, track 9-month pregnancy through `T1 -> T2 -> T3`, select `PrenatalPrepTier`, handle Age `35+` prenatal screening if applicable, and verify automatic **Parental Leave** + `[End Parental Leave Early]`.
  3. Open `[B]` **Estate & Wills** modal: inspect country-specific Forced Heirship regime (e.g., German *Pflichtteil* vs `USA` common-law vs `ARE`/`SAU` *Faraid* + civil opt-out), switch Will presets (`2%` vs `5%` probate), and configure `2x`/`5x`/`10x` Term Life Insurance (`<65`).
  4. Test assigning a Family Business Heir and executing `Handover` (`family_business_handover`), OR trigger End-of-Life (`PassToHeir`) onto a `< 18` minor child to verify playable `TrustKindMinorGuardianship` continuation with `RelGuardian`.
- **Checkpoints:**
  - Verify solo `Have Child` without a living spouse is cleanly blocked on non-assisted paths.
  - Confirm minor heir continuation is playable without soft-locking living expenses.

### Session 5: Global Mobility, Study Abroad, WHV, MNCs & Digital Nomads (`v0.14.0–v0.14.2`)
- **Setup:** Mid-career specialist in an MNC-tagged employer (`MNC Hub`), plus a young adult Age `18–24` for Study Abroad & WHV.
- **Steps to Exercise:**
  1. Open `[3] People & World -> World & Cities` and `[G]` Global Search (`[Ctrl+V]` handoff): verify upfront Move Cost, Visa Fee, Estimated Exit Tax, COL delta, and Host Language display cleanly.
  2. Open `[V]` (`[м]` RU) **Visas, Languages & Citizenship** modal: track PR/Citizenship stay clocks, B1/B2 language levels, study paid language courses, and test naturalization (including Exit Tax warning on single-citizenship renunciation).
  3. Open `[U]` **University Enrollment**: press `[C]` / `[` / `]` to switch Study Abroad country, inspect B2 language gate & international tuition multiplier, toggle `[F]` **Accompanying Family** in Action Preview, and verify automatic post-graduation `VisaPostStudyWork` conversion.
  4. Test Age `18–30/35` **Working Holiday / SWT** (`VisaWorkingHoliday`) and check month `9..12` `whv_sponsorship_offer`, or marry across borders with `<3m` vs `>6m` relationship age to inspect spousal visa scrutiny.
  5. From a major MNC city (`[MNC Hub]`), use `[T: MNC Transfer]` (`CmdRequestICT` + `[F]` Accompanying Family), confirm `$0` move cost & expat stipend, or try a Digital Nomad Visa (`ESP`, `PRT`, `HRV`, `THA`, etc.) across `>= 3` moves in `24m` to verify **Nomad Burnout**, `183d` Tax Residency transitions, and **US Citizenship-Based Taxation** (`FEIE` + `FTC`) if playing a `USA` citizen.
- **Checkpoints:**
  - Verify `expat_posting` relocates across borders while `business_trip` grants per-diem/perf/rep without changing residency.
  - Capture feel feedback on visa friction, Digital Nomad tax advantages, and MNC transfer pacing (for Balance Checkpoint #3 below).

### Session 6: Compulsory Military Service, Deferments, EN/RU & `80x24` Parity (`v0.14.3` + UI)
- **Setup:** Sandbox runs starting at Age `16–17` in: (A) Universal Conscription (`KOR`, `TUR`, or `ISR`), (B) Swiss exemption path (`CHE`), (C) Selective/Weekend (`MEX` or `RUS`), and (D) Non-conscription + registration (`USA` or `DEU`).
- **Steps to Exercise:**
  1. Advance past age `18`: verify `conscription_callup_notice` appears with localized service term, civilian alternative, buyout (`TUR` `bedelli` 1m vs `0m` exemption countries), or university deferment.
  2. If enrolled in University first (`[U]`), verify call-up is automatically deferred while enrolled and re-triggers cleanly upon graduation or dropout.
  3. Serve an active conscription term: verify Desk Character Profile shows active `Service` duration, `career` freezes civilian salary (`$0`) and protects job tenure against layoffs, `DegreeMonthsLeft` pauses without penalty, `+0.5 Health/mo` & stress apply cleanly, and completion awards `[Veteran]` badge (`+4 Rep` + prestige interview bonus where applicable).
  4. Test `evade_draft` in one run: confirm domestic catch risk, border arrest on return to `EvaderISO3`, and warrant clearance upon renouncing that nationality when naturalizing elsewhere (`dual_disallowed`).
  5. Switch live between `--lang en` and `--lang ru` (and press Cyrillic ЙЦУКЕН keys on RU), resize terminal to `80x24`, and verify zero text clipping, broken box borders, or `[missing:` / `modern.` raw keys.

---

## 4. Balance Checkpoints #2 & #3 Tuning Worksheet

Use this checklist during and immediately after your sessions so we can tune numbers before starting `v0.15.0`:

### Checkpoint #2 (`v0.11.0–v0.11.2`: Health, Habits & Hobbies)
- [ ] **Morbidity Lethality:** Do acute illnesses / injuries / chronic diagnoses feel fair and readable, or too lethal/trivial?
- [ ] **Therapy & Rehab Cost:** Is outpatient/inpatient rehab vs therapy cost calibrated well across low- vs high-income cities?
- [ ] **Hobby Stress Buffer vs Cap:** Do 2 active hobbies provide meaningful stress relief without trivializing high-pressure careers?
- [ ] **Pro Athlete Income Curve:** Does peak Pro Athlete / Strategy / Creative income feel grounded (`1.4x–7.0x`, `$10M–$35M` legends) relative to entrepreneurship?

### Checkpoint #3 (`v0.12.0–v0.14.3`: Romance, Social, Mobility & Conscription)
- [ ] **Social Bandwidth Budget:** With 5 priority circles (`0/2/5/10 BW`), 3 VIP pins, Dating (`4 BW`), Language study (`+6 BW`), and Hobbies, is monthly Bandwidth (`BW`) too tight, balanced, or too loose?
- [ ] **Divorce & Alimony:** Do marital-gain asset splits, prenups, and time-limited alimony hurt appropriately without creating unrecoverable soft-locks?
- [ ] **Visa & Study Abroad Friction:** Are Skilled Work (`VisaSkilledWork`), Study Abroad (`B2+`), and Spousal visa approval odds intuitive and transparently explained in Action Preview?
- [ ] **Nomad Geo-Arbitrage vs Domestic Peers:** Does Digital Nomad living (`+18%` short-stay rent, Nomad Burnout after `3+` moves/24m, Beckham `24%` / `HRV` `0%` + FEIE/FTC for US citizens) create an interesting trade-off rather than an unbeatable exploit?
- [ ] **Conscription Opportunity Cost:** Does universal military service (`6m–36m`) create realistic early-career / university timing tension without ruining long-term runs?

---

## 5. Bug & Balance Feedback Capture Template

Copy and paste completed entries into chat after playtesting (attach relevant lines from `~/.local/share/worldline/logs/latest.log` if reporting a bug):

```markdown
### Issue / Observation #<N>
- **Version / Branch:** playtest/v0105-v0143 (worldline 0.14.3)
- **Session & Feature:** e.g. Session 5 — Digital Nomad Visa in PRT / Session 6 — TUR Bedelli
- **Config / Environment:** lang=en|ru, seed=<N>, terminal=<WxH> (e.g. 120x36 or 80x24), mode=Normal|Sandbox
- **Observed Behavior:**
- **Expected / Desired Feel:**
- **RunLog Excerpt (`latest.log`):**
```
