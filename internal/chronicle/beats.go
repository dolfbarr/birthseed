package chronicle

import (
	"strings"

	"birthseed/internal/kernel"
)

type beatRule struct {
	tier     BeatTier
	slug     string
	aggGroup string
	arch     ChapterArchetype
	tone     string
}

var beatRules = map[string]beatRule{
	// Tier 0: ambient maintenance / financial micro-ticks / noisy UI toggles excluded from personal literary prose.
	"modern.chron.day_labor_paid":           {tier: Tier0Noise},
	"modern.chron.property_repair":          {tier: Tier0Noise},
	"modern.chron.hobby_robotics_paused":    {tier: Tier0Noise},
	"modern.chron.cola_adjustment":          {tier: Tier0Noise},
	"modern.chron.retirement_contrib":       {tier: Tier0Noise},
	"modern.chron.election":                 {tier: Tier0Noise},
	"modern.chron.capital_controls":         {tier: Tier0Noise},
	"modern.chron.opportunity_passed":       {tier: Tier0Noise},
	"modern.chron.job_search_on":            {tier: Tier0Noise},
	"modern.chron.job_search_off":           {tier: Tier0Noise},
	"modern.chron.job_search_opt_out":       {tier: Tier0Noise},
	"modern.chron.dating_profile_on":        {tier: Tier0Noise},
	"modern.chron.dating_profile_off":       {tier: Tier0Noise},
	"modern.chron.dating_profile_paused":    {tier: Tier0Noise},
	"modern.chron.dating_boost_on":          {tier: Tier0Noise},
	"modern.chron.dating_boost_off":         {tier: Tier0Noise},
	"modern.chron.dating_msg":               {tier: Tier0Noise},
	"modern.chron.social_circles_updated":   {tier: Tier0Noise},
	"modern.chron.contact_pinned":           {tier: Tier0Noise},
	"modern.chron.discreet_toggled":         {tier: Tier0Noise},
	"modern.chron.contraception_set":        {tier: Tier0Noise},
	"modern.chron.child_care_changed":       {tier: Tier0Noise},
	"modern.chron.finance_mode_set":         {tier: Tier0Noise},
	"modern.chron.lifestyle":                {tier: Tier0Noise},
	"modern.chron.property_rental":          {tier: Tier0Noise},
	"modern.chron.premises_updated":         {tier: Tier0Noise},
	"modern.chron.racket_toggled":           {tier: Tier0Noise},
	"modern.chron.syndicate_racket_updated": {tier: Tier0Noise},
	"modern.chron.campaign_launched":        {tier: Tier0Noise},
	"modern.chron.cd_opened":                {tier: Tier0Noise},
	"modern.chron.offshore_yield":           {tier: Tier0Noise},
	"modern.chron.foundation_grant_annual":  {tier: Tier0Noise},
	"modern.chron.world_disaster":           {tier: Tier0Noise},

	// Tier 3: pivotal life turning points capable of anchoring chapters.
	"modern.chron.born":                         {tier: Tier3TurningPoint, slug: "born", arch: ArchChildhood, tone: "good"},
	"modern.chron.came_of_age":                  {tier: Tier3TurningPoint, slug: "came_of_age", arch: ArchYouthEducation, tone: "good"},
	"modern.chron.degree_graduated":             {tier: Tier3TurningPoint, slug: "degree_graduated", arch: ArchYouthEducation, tone: "good"},
	"modern.chron.relocated":                    {tier: Tier3TurningPoint, slug: "relocated", arch: ArchMigration, tone: "good"},
	"modern.chron.ict_transferred":              {tier: Tier3TurningPoint, slug: "ict_transferred", arch: ArchMigration},
	"modern.chron.expat_posting_relocated":      {tier: Tier3TurningPoint, slug: "expat_posting_relocated", arch: ArchMigration},
	"modern.chron.naturalized":                  {tier: Tier3TurningPoint, slug: "naturalized", arch: ArchMigration, tone: "good"},
	"modern.chron.asylum_granted":               {tier: Tier3TurningPoint, slug: "asylum_granted", arch: ArchMigration, tone: "good"},
	"modern.chron.visa_deported":                {tier: Tier3TurningPoint, slug: "visa_deported", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.witness_protection_active":    {tier: Tier3TurningPoint, slug: "witness_protection_active", arch: ArchMigration},
	"modern.chron.witsec_protocol_breach":       {tier: Tier3TurningPoint, slug: "witsec_protocol_breach", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.married":                      {tier: Tier3TurningPoint, slug: "married", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.civil_union_registered":       {tier: Tier3TurningPoint, slug: "civil_union_registered", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.divorced":                     {tier: Tier3TurningPoint, slug: "divorced", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.divorced_settlement":          {tier: Tier3TurningPoint, slug: "divorced_settlement", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.child_born":                   {tier: Tier3TurningPoint, slug: "child_born", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.child_born_solo":              {tier: Tier3TurningPoint, slug: "child_born_solo", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.child_born_marital":           {tier: Tier3TurningPoint, slug: "child_born_marital", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.child_born_v122":              {tier: Tier3TurningPoint, slug: "child_born_v122", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.surrogacy_completed":          {tier: Tier3TurningPoint, slug: "surrogacy_completed", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.adoption_completed":           {tier: Tier3TurningPoint, slug: "adoption_completed", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.business_started":             {tier: Tier3TurningPoint, slug: "business_started", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.business_exit":                {tier: Tier3TurningPoint, slug: "business_exit", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.business_failed":              {tier: Tier3TurningPoint, slug: "business_failed", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.franchise_network_launched":   {tier: Tier2Milestone, slug: "franchise_network_launched", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.side_hustle_incorporated":     {tier: Tier2Milestone, slug: "side_hustle_incorporated", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.cofounder_recruited":          {tier: Tier2Milestone, slug: "cofounder_recruited", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.cofounder_dispute_compromise": {tier: Tier2Milestone, slug: "cofounder_dispute_compromise", arch: ArchVentureWealth},
	"modern.chron.cofounder_dispute_buyout":     {tier: Tier2Milestone, slug: "cofounder_dispute_buyout", arch: ArchVentureWealth},
	"modern.chron.cofounder_dispute_departed":   {tier: Tier2Milestone, slug: "cofounder_dispute_departed", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.funding_round_closed":         {tier: Tier2Milestone, slug: "funding_round_closed", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.board_pressure_resolved":      {tier: Tier2Milestone, slug: "board_pressure_resolved", arch: ArchVentureWealth},
	"modern.chron.firm_acquired":                {tier: Tier3TurningPoint, slug: "firm_acquired", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.strategic_buyout_accepted":    {tier: Tier3TurningPoint, slug: "strategic_buyout_accepted", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.company_ipo":                  {tier: Tier3TurningPoint, slug: "company_ipo", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.ipo_quarterly_earnings":       {tier: Tier2Milestone, slug: "ipo_quarterly_earnings", arch: ArchVentureWealth},
	"modern.chron.practice_malpractice_claim":   {tier: Tier2Milestone, slug: "practice_malpractice_claim", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.firm_bankrupt":                {tier: Tier3TurningPoint, slug: "firm_bankrupt", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.bankruptcy_filed":             {tier: Tier3TurningPoint, slug: "bankruptcy_filed", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.entered_emergency_housing":    {tier: Tier3TurningPoint, slug: "entered_emergency_housing", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.incarcerated":                 {tier: Tier3TurningPoint, slug: "incarcerated", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.plea_accepted":                {tier: Tier3TurningPoint, slug: "plea_accepted", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.trial_convicted_case":         {tier: Tier3TurningPoint, slug: "trial_convicted_case", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.rico_convicted":               {tier: Tier3TurningPoint, slug: "rico_convicted", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.rico_cooperated":              {tier: Tier3TurningPoint, slug: "rico_cooperated", arch: ArchCrisisTrial},
	"modern.chron.prison_escape_success":        {tier: Tier3TurningPoint, slug: "prison_escape_success", arch: ArchCrisisTrial},
	"modern.chron.released_prison":              {tier: Tier3TurningPoint, slug: "released_prison", arch: ArchCrisisTrial, tone: "good"},
	"modern.chron.civic_elected":                {tier: Tier3TurningPoint, slug: "civic_elected", arch: ArchCivicPower, tone: "good"},
	"modern.chron.civic_appointed":              {tier: Tier3TurningPoint, slug: "civic_appointed", arch: ArchCivicPower, tone: "good"},
	"modern.chron.civic_scandal_impeached":      {tier: Tier3TurningPoint, slug: "civic_scandal_impeached", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.relative_died":                {tier: Tier3TurningPoint, slug: "relative_died", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.retired":                      {tier: Tier3TurningPoint, slug: "retired", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.passed_to_heir":               {tier: Tier3TurningPoint, slug: "passed_to_heir", arch: ArchEpilogue},
	"modern.chron.death":                        {tier: Tier3TurningPoint, slug: "death", arch: ArchEpilogue, tone: "bad"},

	// Tier 2: significant personal milestones.
	"modern.chron.started_school":              {tier: Tier2Milestone, slug: "started_school", arch: ArchChildhood, tone: "good"},
	"modern.chron.started_secondary":           {tier: Tier2Milestone, slug: "started_secondary", arch: ArchYouthEducation},
	"modern.chron.graduated_secondary":         {tier: Tier2Milestone, slug: "graduated_secondary", arch: ArchYouthEducation, tone: "good"},
	"modern.chron.enrolled_university":         {tier: Tier2Milestone, slug: "enrolled_university", arch: ArchYouthEducation, tone: "good"},
	"modern.chron.enrolled_university_basic":   {tier: Tier2Milestone, slug: "enrolled_university_basic", arch: ArchYouthEducation, tone: "good"},
	"modern.chron.conscription_started":        {tier: Tier2Milestone, slug: "conscription_started", arch: ArchEarlyCareer},
	"modern.chron.conscription_completed":      {tier: Tier2Milestone, slug: "conscription_completed", arch: ArchEarlyCareer, tone: "good"},
	"modern.chron.hired":                       {tier: Tier2Milestone, slug: "hired", arch: ArchEarlyCareer, tone: "good"},
	"modern.chron.promoted":                    {tier: Tier2Milestone, slug: "promoted", arch: ArchCareerAscent, tone: "good"},
	"modern.chron.rung_promoted":               {tier: Tier2Milestone, slug: "rung_promoted", arch: ArchCareerAscent, tone: "good"},
	"modern.chron.job_lost":                    {tier: Tier2Milestone, slug: "job_lost", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.resigned_job":                {tier: Tier2Milestone, slug: "resigned_job", arch: ArchEarlyCareer},
	"modern.chron.union_joined":                {tier: Tier2Milestone, slug: "union_joined", arch: ArchEarlyCareer},
	"modern.chron.cola_raise_won":              {tier: Tier2Milestone, slug: "cola_raise_won", arch: ArchCareerAscent, tone: "good"},
	"modern.chron.spinout_launched":            {tier: Tier2Milestone, slug: "spinout_launched", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.foreign_subsidiary_opened":   {tier: Tier2Milestone, slug: "foreign_subsidiary_opened", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.layoff_severance":            {tier: Tier2Milestone, slug: "layoff_severance", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.layoff_lump_sum":             {tier: Tier2Milestone, slug: "layoff_lump_sum", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.layoff_recovery":             {tier: Tier2Milestone, slug: "layoff_recovery", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.pr_granted":                  {tier: Tier2Milestone, slug: "pr_granted", arch: ArchMigration, tone: "good"},
	"modern.chron.mortgage":                    {tier: Tier2Milestone, slug: "mortgage", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.property_sold":               {tier: Tier2Milestone, slug: "property_sold", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.property_renovated":          {tier: Tier2Milestone, slug: "property_renovated", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.golden_visa_property":        {tier: Tier2Milestone, slug: "golden_visa_property", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.property_rezoned":            {tier: Tier2Milestone, slug: "property_rezoned", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.property_eviction":           {tier: Tier2Milestone, slug: "property_eviction", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.divorce_property_split":      {tier: Tier2Milestone, slug: "divorce_property_split", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.loan_paid_off":               {tier: Tier2Milestone, slug: "loan_paid_off", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.contract_default":            {tier: Tier2Milestone, slug: "contract_default", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.debt_paid_off":               {tier: Tier2Milestone, slug: "debt_paid_off", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.bond_matured":                {tier: Tier2Milestone, slug: "bond_matured", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.cd_matured":                  {tier: Tier2Milestone, slug: "cd_matured", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.cd_redeemed_early":           {tier: Tier2Milestone, slug: "cd_redeemed_early", arch: ArchVentureWealth},
	"modern.chron.charity_donated":             {tier: Tier1Routine, slug: "charity_donated", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.philanthropist_earned":       {tier: Tier3TurningPoint, slug: "philanthropist_earned", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.foundation_established":      {tier: Tier3TurningPoint, slug: "foundation_established", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.foundation_endowed":          {tier: Tier2Milestone, slug: "foundation_endowed", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.child_trust_created":         {tier: Tier2Milestone, slug: "child_trust_created", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.child_trust_clawback":        {tier: Tier2Milestone, slug: "child_trust_clawback", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.charity_legacy_bequest":      {tier: Tier3TurningPoint, slug: "charity_legacy_bequest", arch: ArchEpilogue, tone: "good"},
	"modern.chron.angel_invested":              {tier: Tier1Routine, slug: "angel_invested", arch: ArchVentureWealth},
	"modern.chron.angel_exit_win":              {tier: Tier3TurningPoint, slug: "angel_exit_win", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.angel_writeoff":              {tier: Tier1Routine, slug: "angel_writeoff", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.lp_committed":                {tier: Tier2Milestone, slug: "lp_committed", arch: ArchVentureWealth},
	"modern.chron.lp_call_paid":                {tier: Tier1Routine, slug: "lp_call_paid", arch: ArchVentureWealth},
	"modern.chron.lp_call_shortfall":           {tier: Tier2Milestone, slug: "lp_call_shortfall", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.lp_matured":                  {tier: Tier2Milestone, slug: "lp_matured", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.sbloc_drawn":                 {tier: Tier1Routine, slug: "sbloc_drawn", arch: ArchVentureWealth},
	"modern.chron.sbloc_repaid":                {tier: Tier1Routine, slug: "sbloc_repaid", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.sbloc_margin_call":           {tier: Tier2Milestone, slug: "sbloc_margin_call", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.world_inflation_hit":         {tier: Tier2Milestone, slug: "world_inflation_hit", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.world_boom_hit":              {tier: Tier2Milestone, slug: "world_boom_hit", arch: ArchCareerAscent, tone: "good"},
	"modern.chron.world_recession_hit":         {tier: Tier2Milestone, slug: "world_recession_hit", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.world_tech_tailwind":         {tier: Tier2Milestone, slug: "world_tech_tailwind", arch: ArchCareerAscent, tone: "good"},
	"modern.chron.world_tech_disrupt":          {tier: Tier2Milestone, slug: "world_tech_disrupt", arch: ArchCareerAscent},
	"modern.chron.exited_emergency_housing":    {tier: Tier2Milestone, slug: "exited_emergency_housing", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.nw_crash_shock":              {tier: Tier2Milestone, slug: "nw_crash_shock", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.state_pension_started":       {tier: Tier2Milestone, slug: "state_pension_started", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.business_handover_completed": {tier: Tier2Milestone, slug: "business_handover_completed", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.parent_estate_settled":       {tier: Tier2Milestone, slug: "parent_estate_settled", arch: ArchVentureWealth},
	"modern.chron.will_updated":                {tier: Tier2Milestone, slug: "will_updated", arch: ArchAutumnWisdom},
	"modern.chron.romance_engaged":             {tier: Tier2Milestone, slug: "romance_engaged", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.transition_updated":          {tier: Tier2Milestone, slug: "transition_updated", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.name_changed":                {tier: Tier2Milestone, slug: "name_changed", arch: ArchLoveFamily},
	"modern.chron.crime_arrested":              {tier: Tier2Milestone, slug: "crime_arrested", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.trial_acquitted_case":        {tier: Tier2Milestone, slug: "trial_acquitted_case", arch: ArchCrisisTrial, tone: "good"},
	"modern.chron.parole_granted":              {tier: Tier2Milestone, slug: "parole_granted", arch: ArchCrisisTrial, tone: "good"},
	"modern.chron.parole_completed":            {tier: Tier2Milestone, slug: "parole_completed", arch: ArchCrisisTrial, tone: "good"},
	"modern.chron.expunged":                    {tier: Tier2Milestone, slug: "expunged", arch: ArchCrisisTrial, tone: "good"},
	"modern.chron.syndicate_joined":            {tier: Tier2Milestone, slug: "syndicate_joined", arch: ArchCrisisTrial},
	"modern.chron.syndicate_crew_founded":      {tier: Tier2Milestone, slug: "syndicate_crew_founded", arch: ArchCrisisTrial},
	"modern.chron.syndicate_promoted":          {tier: Tier2Milestone, slug: "syndicate_promoted", arch: ArchCrisisTrial},
	"modern.chron.rico_acquitted":              {tier: Tier2Milestone, slug: "rico_acquitted", arch: ArchCrisisTrial, tone: "good"},
	"modern.chron.syndicate_buyout_done":       {tier: Tier2Milestone, slug: "syndicate_buyout_done", arch: ArchAutumnWisdom},
	"modern.chron.syndicate_retired":           {tier: Tier2Milestone, slug: "syndicate_retired", arch: ArchAutumnWisdom},
	"modern.chron.civic_campaign_declared":     {tier: Tier2Milestone, slug: "civic_campaign_declared", arch: ArchCivicPower},
	"modern.chron.civic_election_lost":         {tier: Tier2Milestone, slug: "civic_election_lost", arch: ArchCivicPower, tone: "bad"},
	"modern.chron.civic_policy_enacted":        {tier: Tier2Milestone, slug: "civic_policy_enacted", arch: ArchCivicPower, tone: "good"},
	"modern.chron.civic_term_limited":          {tier: Tier2Milestone, slug: "civic_term_limited", arch: ArchCivicPower, tone: "good"},
	"modern.chron.civic_term_ended":            {tier: Tier2Milestone, slug: "civic_term_ended", arch: ArchCivicPower},
	"modern.chron.civic_resigned":              {tier: Tier2Milestone, slug: "civic_resigned", arch: ArchCivicPower},
	"modern.chron.civic_scandal_resigned":      {tier: Tier2Milestone, slug: "civic_scandal_resigned", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.civic_scandal_survived":      {tier: Tier2Milestone, slug: "civic_scandal_survived", arch: ArchCivicPower, tone: "good"},
	"modern.chron.biotech_therapy":             {tier: Tier2Milestone, slug: "biotech_therapy", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.burnout":                     {tier: Tier2Milestone, slug: "burnout", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.chronic_onset":               {tier: Tier2Milestone, slug: "chronic_onset", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.pet_adopted":                 {tier: Tier2Milestone, slug: "pet_adopted", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.pet_died":                    {tier: Tier2Milestone, slug: "pet_died", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.habit_rehab_done":            {tier: Tier2Milestone, slug: "habit_rehab_done", arch: ArchCrisisTrial, tone: "good"},
	"modern.chron.habit_overdose_survived":     {tier: Tier2Milestone, slug: "habit_overdose_survived", arch: ArchCrisisTrial},
	"modern.chron.hobby_publish_bestseller":    {tier: Tier2Milestone, slug: "hobby_publish_bestseller", arch: ArchCareerAscent, tone: "good"},
	"modern.chron.hobby_comp_win":              {tier: Tier2Milestone, slug: "hobby_comp_win", arch: ArchCareerAscent, tone: "good"},
	"modern.chron.esports_aging_cut":           {tier: Tier2Milestone, slug: "esports_aging_cut", arch: ArchCrisisTrial, tone: "bad"},

	// Tier 1: routine beats collapsible into literary streak aggregators when clustered.
	"modern.chron.uni_exam_passed":           {tier: Tier1Routine, slug: "uni_exam_passed", aggGroup: "study", arch: ArchYouthEducation},
	"modern.chron.exam_passed":               {tier: Tier1Routine, slug: "exam_passed", aggGroup: "study", arch: ArchYouthEducation},
	"modern.chron.exam_honors":               {tier: Tier1Routine, slug: "exam_honors", aggGroup: "study", arch: ArchYouthEducation, tone: "good"},
	"modern.chron.night_school_enrolled":     {tier: Tier1Routine, slug: "night_school_enrolled", aggGroup: "study", arch: ArchYouthEducation},
	"modern.chron.business_levers":           {tier: Tier1Routine, slug: "business_levers", aggGroup: "career", arch: ArchVentureWealth},
	"modern.chron.business_trip_completed":   {tier: Tier1Routine, slug: "business_trip_completed", aggGroup: "career", arch: ArchCareerAscent},
	"modern.chron.license_passed":            {tier: Tier1Routine, slug: "license_passed", aggGroup: "career", arch: ArchEarlyCareer, tone: "good"},
	"modern.chron.paper_published":           {tier: Tier1Routine, slug: "paper_published", aggGroup: "career", arch: ArchCareerAscent, tone: "good"},
	"modern.chron.patent_granted":            {tier: Tier1Routine, slug: "patent_granted", aggGroup: "career", arch: ArchCareerAscent, tone: "good"},
	"modern.chron.equity_trade":              {tier: Tier1Routine, slug: "equity_trade", aggGroup: "finance", arch: ArchVentureWealth},
	"modern.chron.bond_bought":               {tier: Tier1Routine, slug: "bond_bought", aggGroup: "finance", arch: ArchVentureWealth},
	"modern.chron.bond_sold":                 {tier: Tier1Routine, slug: "bond_sold", aggGroup: "finance", arch: ArchVentureWealth},
	"modern.chron.loan_refinanced":           {tier: Tier1Routine, slug: "loan_refinanced", aggGroup: "finance", arch: ArchVentureWealth},
	"modern.chron.credit_line_drawn":         {tier: Tier1Routine, slug: "credit_line_drawn", aggGroup: "finance", arch: ArchVentureWealth},
	"modern.chron.retirement_withdraw":       {tier: Tier1Routine, slug: "retirement_withdraw", aggGroup: "finance", arch: ArchAutumnWisdom},
	"modern.chron.welfare_enrolled":          {tier: Tier1Routine, slug: "welfare_enrolled", aggGroup: "finance", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.welfare_ended":             {tier: Tier1Routine, slug: "welfare_ended", aggGroup: "finance", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.ttc_started":               {tier: Tier1Routine, slug: "ttc_started", aggGroup: "social", arch: ArchLoveFamily},
	"modern.chron.ttc_paused":                {tier: Tier1Routine, slug: "ttc_paused", aggGroup: "social", arch: ArchLoveFamily},
	"modern.chron.prenatal_prep":             {tier: Tier1Routine, slug: "prenatal_prep", aggGroup: "social", arch: ArchLoveFamily},
	"modern.chron.adoption_prep":             {tier: Tier1Routine, slug: "adoption_prep", aggGroup: "social", arch: ArchLoveFamily},
	"modern.chron.parental_leave_started":    {tier: Tier1Routine, slug: "parental_leave_started", aggGroup: "social", arch: ArchLoveFamily},
	"modern.chron.parental_leave_ended":      {tier: Tier1Routine, slug: "parental_leave_ended", aggGroup: "social", arch: ArchLoveFamily},
	"modern.chron.disaster_moderate":         {tier: Tier2Milestone, slug: "disaster_moderate", aggGroup: "crisis", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.disaster_major":            {tier: Tier3TurningPoint, slug: "disaster_major", aggGroup: "crisis", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.disaster_tsunami":          {tier: Tier3TurningPoint, slug: "disaster_tsunami", aggGroup: "crisis", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.disaster_insurance_payout": {tier: Tier2Milestone, slug: "disaster_insurance_payout", aggGroup: "finance", arch: ArchCrisisTrial, tone: "good"},
	"modern.chron.climate_tps_granted":       {tier: Tier3TurningPoint, slug: "climate_tps_granted", aggGroup: "migration", arch: ArchCrisisTrial, tone: "good"},
	"modern.chron.milestone_birthday":        {tier: Tier2Milestone, slug: "milestone_birthday", aggGroup: "social", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.wedding_ceremony":          {tier: Tier3TurningPoint, slug: "wedding_ceremony", aggGroup: "social", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.honeymoon":                 {tier: Tier2Milestone, slug: "honeymoon", aggGroup: "social", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.parent_care_changed":       {tier: Tier2Milestone, slug: "parent_care_changed", aggGroup: "social", arch: ArchLoveFamily},
	"modern.chron.funeral_rites":             {tier: Tier3TurningPoint, slug: "funeral_rites", aggGroup: "social", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.estate_dispute_resolved":   {tier: Tier2Milestone, slug: "estate_dispute_resolved", aggGroup: "finance", arch: ArchVentureWealth},
	"modern.chron.hobby_club_attended":       {tier: Tier1Routine, slug: "hobby_club_attended", aggGroup: "social", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.pet_trained":               {tier: Tier1Routine, slug: "pet_trained", aggGroup: "social", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.pet_therapy_certified":     {tier: Tier2Milestone, slug: "pet_therapy_certified", aggGroup: "social", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.pet_show_win":              {tier: Tier2Milestone, slug: "pet_show_win", aggGroup: "social", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.vacation_dest":             {tier: Tier1Routine, slug: "vacation_dest", aggGroup: "lifestyle", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.gap_year_started":          {tier: Tier2Milestone, slug: "gap_year_started", aggGroup: "study", arch: ArchYouthEducation, tone: "good"},
	"modern.chron.npc_married":               {tier: Tier2Milestone, slug: "npc_married", aggGroup: "social", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.npc_child_born":            {tier: Tier2Milestone, slug: "npc_child_born", aggGroup: "social", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.npc_relocated":             {tier: Tier1Routine, slug: "npc_relocated", aggGroup: "migration", arch: ArchVentureWealth},
	"modern.chron.heirloom_designated":       {tier: Tier2Milestone, slug: "heirloom_designated", aggGroup: "legacy", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.heirloom_unmarked":         {tier: Tier1Routine, slug: "heirloom_unmarked", aggGroup: "legacy", arch: ArchVentureWealth},
	"modern.chron.dynasty_succeeded":         {tier: Tier3TurningPoint, slug: "dynasty_succeeded", aggGroup: "legacy", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.bucket_goal_completed":     {tier: Tier2Milestone, slug: "bucket_goal_completed", aggGroup: "legacy", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.bucket_list_all_completed": {tier: Tier3TurningPoint, slug: "bucket_list_all_completed", aggGroup: "legacy", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.civil_lawsuit_filed":       {tier: Tier2Milestone, slug: "civil_lawsuit_filed", aggGroup: "legal", arch: ArchCrisisTrial},
	"modern.chron.civil_lawsuit_settled":     {tier: Tier2Milestone, slug: "civil_lawsuit_settled", aggGroup: "legal", arch: ArchCrisisTrial},
	"modern.chron.civil_lawsuit_won":         {tier: Tier3TurningPoint, slug: "civil_lawsuit_won", aggGroup: "legal", arch: ArchCareerAscent, tone: "good"},
	"modern.chron.civil_lawsuit_lost":        {tier: Tier3TurningPoint, slug: "civil_lawsuit_lost", aggGroup: "legal", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.mh_condition_onset":        {tier: Tier2Milestone, slug: "mh_condition_onset", aggGroup: "health", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.mh_condition_remitted":     {tier: Tier2Milestone, slug: "mh_condition_remitted", aggGroup: "health", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.psych_med_started":         {tier: Tier2Milestone, slug: "psych_med_started", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.psych_med_paused":          {tier: Tier1Routine, slug: "psych_med_paused", aggGroup: "health", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.child_focus_changed":       {tier: Tier1Routine, slug: "child_focus_changed", aggGroup: "parenting", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.child_extra_enrolled":      {tier: Tier1Routine, slug: "child_extra_enrolled", aggGroup: "parenting", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.child_extra_dropped":       {tier: Tier1Routine, slug: "child_extra_dropped", aggGroup: "parenting", arch: ArchLoveFamily},
	"modern.chron.child_mentored":            {tier: Tier1Routine, slug: "child_mentored", aggGroup: "parenting", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.child_trait_revealed":      {tier: Tier2Milestone, slug: "child_trait_revealed", aggGroup: "parenting", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.child_crossroads_chosen":   {tier: Tier2Milestone, slug: "child_crossroads_chosen", aggGroup: "parenting", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.child_uni_cofunded":        {tier: Tier2Milestone, slug: "child_uni_cofunded", aggGroup: "parenting", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.parent_care_shortfall":     {tier: Tier2Milestone, slug: "parent_care_shortfall", aggGroup: "elder", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.self_elder_care_changed":   {tier: Tier2Milestone, slug: "self_elder_care_changed", aggGroup: "elder", arch: ArchAutumnWisdom},
	"modern.chron.elder_autonomy_shift":      {tier: Tier2Milestone, slug: "elder_autonomy_shift", aggGroup: "elder", arch: ArchAutumnWisdom},
	"modern.chron.elder_reciprocal_care":     {tier: Tier2Milestone, slug: "elder_reciprocal_care", aggGroup: "elder", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.pet_inherited":             {tier: Tier2Milestone, slug: "pet_inherited", aggGroup: "legacy", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.pet_estate_rehomed":        {tier: Tier2Milestone, slug: "pet_estate_rehomed", aggGroup: "legacy", arch: ArchAutumnWisdom},
	// v2.0–v2.23 key milestone beats (AUD-12)
	"modern.chron.ipo_launched":            {tier: Tier3TurningPoint, slug: "ipo_launched", aggGroup: "business", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.take_private_lbo":        {tier: Tier3TurningPoint, slug: "take_private_lbo", aggGroup: "business", arch: ArchVentureWealth},
	"modern.chron.fo_founded":              {tier: Tier3TurningPoint, slug: "fo_founded", aggGroup: "finance", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.party_founded":           {tier: Tier3TurningPoint, slug: "party_founded", aggGroup: "politics", arch: ArchCivicPower, tone: "good"},
	"modern.chron.legislation_passed":      {tier: Tier2Milestone, slug: "legislation_passed", aggGroup: "politics", arch: ArchCivicPower, tone: "good"},
	"modern.chron.idol_debut":              {tier: Tier3TurningPoint, slug: "idol_debut", aggGroup: "career", arch: ArchCareerAscent, tone: "good"},
	"modern.chron.symphony_audition_won":   {tier: Tier3TurningPoint, slug: "symphony_audition_won", aggGroup: "career", arch: ArchCareerAscent, tone: "good"},
	"modern.chron.sports_contract_signed":  {tier: Tier3TurningPoint, slug: "sports_contract_signed", aggGroup: "career", arch: ArchCareerAscent, tone: "good"},
	"modern.chron.olympic_medal":           {tier: Tier3TurningPoint, slug: "olympic_medal", aggGroup: "career", arch: ArchCareerAscent, tone: "good"},
	"modern.chron.cohort_peers_checkin":    {tier: Tier1Routine, slug: "cohort_peers_checkin", aggGroup: "social", arch: ArchLoveFamily},
	"modern.chron.childhood_activity_set":  {tier: Tier1Routine, slug: "childhood_activity_set", aggGroup: "study", arch: ArchChildhood, tone: "good"},
	"modern.chron.retirement_pursuit_set":  {tier: Tier2Milestone, slug: "retirement_pursuit_set", aggGroup: "legacy", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.v2230_whim_fulfilled":    {tier: Tier1Routine, slug: "v2230_whim_fulfilled", aggGroup: "lifestyle", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.v2230_vow_taken":         {tier: Tier2Milestone, slug: "v2230_vow_taken", aggGroup: "lifestyle", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.v2230_vow_sustained":     {tier: Tier2Milestone, slug: "v2230_vow_sustained", aggGroup: "lifestyle", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.v2230_homestead_harvest": {tier: Tier2Milestone, slug: "v2230_homestead_harvest", aggGroup: "lifestyle", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.v2230_passion_completed": {tier: Tier3TurningPoint, slug: "v2230_passion_completed", aggGroup: "legacy", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.moneylender_borrowed":    {tier: Tier2Milestone, slug: "moneylender_borrowed", aggGroup: "finance", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.self_build_completed":    {tier: Tier3TurningPoint, slug: "self_build_completed", aggGroup: "housing", arch: ArchLoveFamily, tone: "good"},
}

type classifiedBeat struct {
	entry    kernel.ChronicleEntry
	tier     BeatTier
	slug     string
	aggGroup string
	arch     ChapterArchetype
	tone     string
	age      int
}

// ClassifyBeatTier returns narrative tier, normalized slug, and aggregator group for a chronicle entry.
func ClassifyBeatTier(entry kernel.ChronicleEntry) (BeatTier, string, string) {
	b := classifyBeat(entry, 0)
	return b.tier, b.slug, b.aggGroup
}

func classifyBeat(entry kernel.ChronicleEntry, age int) classifiedBeat {
	if entry.Text.Key == "" || entry.Category == "autopilot" || kernel.IsWorldNewsEntry(entry) {
		return classifiedBeat{entry: entry, tier: Tier0Noise, age: age}
	}
	cls := ClassifyChronicleEntry(entry)
	tone := cls.LegacyTone()
	if rule, ok := beatRules[entry.Text.Key]; ok {
		return classifiedBeat{
			entry:    entry,
			tier:     rule.tier,
			slug:     rule.slug,
			aggGroup: rule.aggGroup,
			arch:     rule.arch,
			tone:     tone,
			age:      age,
		}
	}
	slug := strings.TrimPrefix(entry.Text.Key, "modern.chron.")
	arch := inferArchetypeByCategory(entry.Category, age)
	return classifiedBeat{
		entry: entry,
		tier:  Tier2Milestone,
		slug:  slug,
		arch:  arch,
		tone:  tone,
		age:   age,
	}
}

func inferArchetypeByCategory(cat string, age int) ChapterArchetype {
	switch cat {
	case "career":
		return ArchCareerAscent
	case "business":
		return ArchVentureWealth
	case "social":
		return ArchLoveFamily
	case "legal":
		return ArchCrisisTrial
	case "politics":
		return ArchCivicPower
	default:
		if age < 15 {
			return ArchChildhood
		}
		if age <= 22 {
			return ArchYouthEducation
		}
		if age >= 60 {
			return ArchAutumnWisdom
		}
		return ArchEarlyCareer
	}
}
