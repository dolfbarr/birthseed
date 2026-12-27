// SPDX-License-Identifier: MIT
// Static compile-time contract tests for Go -> TypeScript generated wire types (v4.1.0).
// Verified by: tsc -p sdk/ts/tsconfig.json --noEmit

import type {
  ActionPreviewDTO,
  AutopilotMilestonesDTO,
  CommandCatalogDTO,
  CommandReceiptDTO,
  HoldingRowDTO,
  MoneyDTO,
  NamePoolRequestDTO,
  OverviewDTO,
  PlannedActionDTO,
  RPCError,
  SeedStr,
  SessionPrefsDTO,
  VitalStatusDTO,
  WildcardRollResponseDTO,
  WorkstationBundle,
  WorkstationBundleDTO,
  WorldCountryRowDTO,
} from './birthseed-wire.js';
import {
  ALL_DOMAIN_ERROR_CODES,
  ALL_RPC_ERROR_CODES,
  isDomainErrorCode,
  isRPCErrorCode,
  RPC_ERROR_CODES,
  type DomainErrorCode,
  type RPCErrorCode,
} from './birthseed-errors.js';

type AssertEqual<A, B> =
  (<T>() => T extends A ? 1 : 2) extends (<T>() => T extends B ? 1 : 2) ? true : never;

type AssertTrue<T extends true> = T;

// 1. Seed & 64-bit numeric fields MUST serialize as JS-safe base-10 strings (ADR-0004).
export type _CheckSeedIsString = AssertTrue<AssertEqual<SeedStr, string>>;
export type _CheckNamePoolSeed = AssertTrue<AssertEqual<NamePoolRequestDTO['seed'], string | undefined>>;
export type _CheckWildcardSeed = AssertTrue<AssertEqual<WildcardRollResponseDTO['seed'], string>>;
export type _CheckHoldingShares = AssertTrue<AssertEqual<HoldingRowDTO['shares'], string>>;
export type _CheckMultipleBirthGroupID = AssertTrue<
  AssertEqual<OverviewDTO['multiple_birth_group_id'], string | undefined>
>;

// 2. WorkstationBundleDTO alias matches WorkstationBundle exactly.
export type _CheckBundleAlias = AssertTrue<AssertEqual<WorkstationBundleDTO, WorkstationBundle>>;

// 3. Structural contract fixtures validating required & nested DTO shapes.
export const sampleMoney: MoneyDTO = {
  minor_units: '125000',
  resource: 'USD',
  symbol: '$',
  formatted: '$1,250.00',
  display: null,
};

export const samplePreview: ActionPreviewDTO = {
  command_type: 'take_mortgage',
  valid: true,
  status: 'ready',
  required_money: sampleMoney,
  duration_months: 1,
  guaranteed_deltas: [
    {
      label: { key: 'ui.cash', text: 'Cash' },
      before: '$1,250.00',
      after: '$1,000.00',
      delta: '-$250.00',
    },
  ],
  odds: {
    base_rate: 0.85,
    final_odds: 0.9,
    deterministic: false,
    factors: [{ source: { key: 'ui.credit', text: 'Credit score' }, delta: 0.05 }],
  },
};

export const sampleCatalog: CommandCatalogDTO = {
  wire_version: 1,
  commands: [
    {
      type: 'toggle_autopilot',
      category: 'control',
      available: true,
      fields: [
        {
          name: 'milestones',
          type: 'object',
          properties: [{ name: 'major_life_events', type: 'bool' }],
        },
      ],
    },
  ],
};

export const sampleNamePoolReq: NamePoolRequestDTO = {
  iso3: 'USA',
  seed: '9007199254740993',
  lang: 'en',
};

export const sampleWildcardRes: WildcardRollResponseDTO = {
  seed: '18446744073709551615',
  premise_en: 'Born in Osaka.',
  premise_ru: 'Рождён в Осаке.',
  full_name_en: 'Ren Sato',
  full_name_ru: 'Рэн Сато',
  launch: { mode: 'custom_birth', country_iso3: 'JPN', starting_age: 0 },
};

export const samplePrefs: SessionPrefsDTO = {
  lang: 'en',
  display_currency: 'local',
  units: 'metric',
  autopilot_milestones: {
    marriage_or_proposal: true,
    child_birth_or_adoption: true,
    university_graduation: true,
    layoff_or_termination: true,
    arrest_indictment_audit: true,
    international_relocation: true,
    chronic_illness_or_crisis: true,
    death_or_heir_selection: true,
  } satisfies AutopilotMilestonesDTO,
};

export const samplePlanned: PlannedActionDTO = {
  id: 'plan-1',
  command_type: 'buy_item',
  title: 'Buy Laptop',
  queued_at_tick: 12,
  execute_at_tick: 13,
  lead_months: 1,
  months_elapsed: 0,
  months_remaining: 1,
  cancellable: true,
};

export const sampleReceipt: CommandReceiptDTO = {
  timeline_id: 'main',
  applied: true,
  new_seq: 42,
  tick: 12,
  date: '2027-01',
  command_type: 'set_focus',
};

export function assertBundleFields(bundle: WorkstationBundleDTO): {
  vitals: VitalStatusDTO;
  countries: WorldCountryRowDTO[] | undefined;
  planned: PlannedActionDTO[] | undefined;
} {
  return {
    vitals: bundle.vital_status,
    countries: bundle.countries,
    planned: bundle.planned_actions,
  };
}

// 4. Exhaustive Go -> TS Error Catalog contract checks (ADR-0005 / v4.3.0).
export type _CheckRPCErrorKeyOptional = AssertTrue<AssertEqual<RPCError['error_key'], string | undefined>>;
export type _CheckPackHashCode = AssertTrue<AssertEqual<typeof RPC_ERROR_CODES.CodePackHashMismatch, -32004>>;

export const sampleRPCError: RPCError = {
  code: RPC_ERROR_CODES.CodePackHashMismatch,
  message: 'Pack mismatch',
  error_key: 'modern.err.server.pack_hash_mismatch',
};

export function checkGeneratedErrorGuards(code: number, key: string): {
  rpc: RPCErrorCode | null;
  domain: DomainErrorCode | null;
  counts: [number, number];
} {
  return {
    rpc: isRPCErrorCode(code) ? code : null,
    domain: isDomainErrorCode(key) ? key : null,
    counts: [ALL_RPC_ERROR_CODES.length, ALL_DOMAIN_ERROR_CODES.length],
  };
}
