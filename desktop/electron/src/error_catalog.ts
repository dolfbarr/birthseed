import {
  DomainErrorCode,
  isDomainErrorCode,
  isRPCErrorCode,
  RPC_ERROR_CODES,
  RPCErrorCode,
} from './birthseed_errors_gen';
import { ElectronStrings, getStrings, SupportedLang } from './i18n';

type ErrorRecoveryAction =
  | 'retry'
  | 'resync'
  | 'resolve_interrupt'
  | 'check_packs'
  | 'open_saves'
  | 'restart_sidecar'
  | 'none';

type ErrorSeverity = 'info' | 'warning' | 'error';

interface ErrorCatalogEntry {
  readonly messageKey: keyof ElectronStrings;
  readonly recovery: ErrorRecoveryAction;
  readonly severity: ErrorSeverity;
}

export interface ResolvedErrorMessage {
  readonly message: string;
  readonly messageKey: keyof ElectronStrings;
  readonly recovery: ErrorRecoveryAction;
  readonly severity: ErrorSeverity;
}

/**
 * Compile-time exhaustiveness helper. Any unhandled Go DomainErrorCode or RPCErrorCode
 * fails `tsc --noEmit` immediately (ADR-0005 / v4.3.0).
 * @testExport
 */
export function assertNever(x: never): never {
  throw new Error(`Unhandled error catalog code: ${String(x)}`);
}

/**
 * Exhaustively maps every Go DomainErrorCode to a localized ElectronStrings key,
 * recovery action, and severity with ZERO fallback defaults.
 * @testExport
 */
export function resolveDomainError(code: DomainErrorCode): ErrorCatalogEntry {
  switch (code) {
    case 'modern.err.already_married':
      return { messageKey: 'errDomainAlreadyMarried', recovery: 'none', severity: 'info' };
    case 'modern.err.cmd.actor_not_alive':
      return { messageKey: 'errDomainActorNotAlive', recovery: 'none', severity: 'info' };
    case 'modern.err.cmd.age_18':
      return { messageKey: 'errDomainAge18', recovery: 'none', severity: 'info' };
    case 'modern.err.cmd.incarcerated':
      return { messageKey: 'errDomainIncarcerated', recovery: 'none', severity: 'warning' };
    case 'modern.err.cmd.insufficient_bandwidth':
      return { messageKey: 'errDomainInsufficientBandwidth', recovery: 'none', severity: 'warning' };
    case 'modern.err.cmd.not_employed':
      return { messageKey: 'errDomainNotEmployed', recovery: 'none', severity: 'info' };
    case 'modern.err.cmd.resolve_interrupt_first':
      return { messageKey: 'errDomainResolveInterruptFirst', recovery: 'resolve_interrupt', severity: 'warning' };
    case 'modern.err.cmd.sanctions_asset_frozen':
      return { messageKey: 'errDomainSanctionsAssetFrozen', recovery: 'none', severity: 'warning' };
    case 'modern.err.cmd.sandbox_only':
      return { messageKey: 'errDomainSandboxOnly', recovery: 'none', severity: 'info' };
    case 'modern.err.no_cash.generic':
      return { messageKey: 'errDomainInsufficientFunds', recovery: 'none', severity: 'warning' };
    case 'modern.err.v400_classroom_blocked':
      return { messageKey: 'errDomainClassroomBlocked', recovery: 'none', severity: 'info' };
    case 'modern.err.v400_interactive_gambling_disabled':
      return { messageKey: 'errDomainInteractiveGamblingDisabled', recovery: 'none', severity: 'info' };
    case 'modern.err.server.archive_not_configured':
      return { messageKey: 'errServerArchiveNotConfigured', recovery: 'open_saves', severity: 'error' };
    case 'modern.err.server.cannot_delete_active_timeline':
      return { messageKey: 'errServerCannotDeleteActiveTimeline', recovery: 'none', severity: 'warning' };
    case 'modern.err.server.challenge_code_invalid':
      return { messageKey: 'errServerChallengeCodeInvalid', recovery: 'retry', severity: 'warning' };
    case 'modern.err.server.challenge_code_too_long':
      return { messageKey: 'errServerChallengeCodeTooLong', recovery: 'retry', severity: 'warning' };
    case 'modern.err.server.challenge_pack_hash_mismatch':
      return { messageKey: 'errServerChallengePackHashMismatch', recovery: 'check_packs', severity: 'warning' };
    case 'modern.err.server.challenge_unknown_scenario':
      return { messageKey: 'errServerChallengeUnknownScenario', recovery: 'check_packs', severity: 'warning' };
    case 'modern.err.server.code_required':
      return { messageKey: 'errServerCodeRequired', recovery: 'retry', severity: 'warning' };
    case 'modern.err.server.command_envelope_required':
      return { messageKey: 'errServerCommandEnvelopeRequired', recovery: 'retry', severity: 'error' };
    case 'modern.err.server.command_type_required':
      return { messageKey: 'errServerCommandTypeRequired', recovery: 'retry', severity: 'warning' };
    case 'modern.err.server.diff_branches_required':
      return { messageKey: 'errServerDiffBranchesRequired', recovery: 'retry', severity: 'warning' };
    case 'modern.err.server.engine_not_initialized':
      return { messageKey: 'errServerEngineNotInitialized', recovery: 'restart_sidecar', severity: 'error' };
    case 'modern.err.server.fork_parent_mismatch':
      return { messageKey: 'errServerForkParentMismatch', recovery: 'resync', severity: 'warning' };
    case 'modern.err.server.internal':
      return { messageKey: 'errServerInternal', recovery: 'retry', severity: 'error' };
    case 'modern.err.server.interrupt_pending':
      return { messageKey: 'errServerInterruptPending', recovery: 'resolve_interrupt', severity: 'warning' };
    case 'modern.err.server.invalid_params':
      return { messageKey: 'errServerInvalidParams', recovery: 'retry', severity: 'warning' };
    case 'modern.err.server.invalid_request':
      return { messageKey: 'errServerInvalidRequest', recovery: 'retry', severity: 'error' };
    case 'modern.err.server.ironman_fork_forbidden':
      return { messageKey: 'errServerIronmanForkForbidden', recovery: 'none', severity: 'warning' };
    case 'modern.err.server.method_not_found':
      return { messageKey: 'errServerMethodNotFound', recovery: 'none', severity: 'error' };
    case 'modern.err.server.not_authenticated':
      return { messageKey: 'errServerNotAuthenticated', recovery: 'restart_sidecar', severity: 'error' };
    case 'modern.err.server.pack_hash_mismatch':
      return { messageKey: 'errServerPackHashMismatch', recovery: 'check_packs', severity: 'error' };
    case 'modern.err.server.parse_error':
      return { messageKey: 'errServerParseError', recovery: 'retry', severity: 'error' };
    case 'modern.err.server.persistence_failed':
      return { messageKey: 'errServerPersistenceFailed', recovery: 'open_saves', severity: 'error' };
    case 'modern.err.server.planned_action_id_required':
      return { messageKey: 'errServerPlannedActionIdRequired', recovery: 'retry', severity: 'warning' };
    case 'modern.err.server.preset_id_required':
      return { messageKey: 'errServerPresetIdRequired', recovery: 'retry', severity: 'warning' };
    case 'modern.err.server.preset_name_required':
      return { messageKey: 'errServerPresetNameRequired', recovery: 'retry', severity: 'warning' };
    case 'modern.err.server.replay_command_cap':
      return { messageKey: 'errServerReplayCommandCap', recovery: 'none', severity: 'warning' };
    case 'modern.err.server.replay_tick_cap':
      return { messageKey: 'errServerReplayTickCap', recovery: 'none', severity: 'warning' };
    case 'modern.err.server.seq_mismatch':
      return { messageKey: 'errServerSeqMismatch', recovery: 'resync', severity: 'warning' };
    case 'modern.err.server.server_closed':
      return { messageKey: 'errServerClosed', recovery: 'restart_sidecar', severity: 'error' };
    case 'modern.err.server.timeline_id_required':
      return { messageKey: 'errServerTimelineIdRequired', recovery: 'retry', severity: 'warning' };
    case 'modern.err.server.timeline_mismatch':
      return { messageKey: 'errServerTimelineMismatch', recovery: 'resync', severity: 'warning' };
    case 'modern.err.server.timeline_name_required':
      return { messageKey: 'errServerTimelineNameRequired', recovery: 'retry', severity: 'warning' };
    case 'modern.err.server.timeline_not_found':
      return { messageKey: 'errServerTimelineNotFound', recovery: 'open_saves', severity: 'warning' };
    case 'modern.err.server.unsupported_language':
      return { messageKey: 'errServerUnsupportedLanguage', recovery: 'none', severity: 'warning' };
    default:
      return assertNever(code);
  }
}

/**
 * Exhaustively maps every Go JSON-RPC wire error code to a localized ElectronStrings key,
 * recovery action, and severity with ZERO fallback defaults.
 * @testExport
 */
export function resolveRPCError(code: RPCErrorCode): ErrorCatalogEntry {
  switch (code) {
    case RPC_ERROR_CODES.CodeParseError:
      return { messageKey: 'errServerParseError', recovery: 'retry', severity: 'error' };
    case RPC_ERROR_CODES.CodeInvalidRequest:
      return { messageKey: 'errServerInvalidRequest', recovery: 'retry', severity: 'error' };
    case RPC_ERROR_CODES.CodeMethodNotFound:
      return { messageKey: 'errServerMethodNotFound', recovery: 'none', severity: 'error' };
    case RPC_ERROR_CODES.CodeInvalidParams:
      return { messageKey: 'errServerInvalidParams', recovery: 'retry', severity: 'warning' };
    case RPC_ERROR_CODES.CodeInternalError:
      return { messageKey: 'errServerInternal', recovery: 'retry', severity: 'error' };
    case RPC_ERROR_CODES.CodeSimBlocked:
      return { messageKey: 'errRpcSimBlocked', recovery: 'none', severity: 'warning' };
    case RPC_ERROR_CODES.CodeSeqMismatch:
      return { messageKey: 'errServerSeqMismatch', recovery: 'resync', severity: 'warning' };
    case RPC_ERROR_CODES.CodeIronmanForbidden:
      return { messageKey: 'errServerIronmanForkForbidden', recovery: 'none', severity: 'warning' };
    case RPC_ERROR_CODES.CodePackHashMismatch:
      return { messageKey: 'errServerPackHashMismatch', recovery: 'check_packs', severity: 'error' };
    case RPC_ERROR_CODES.CodeInterruptPending:
      return { messageKey: 'errServerInterruptPending', recovery: 'resolve_interrupt', severity: 'warning' };
    case RPC_ERROR_CODES.CodeTimelineNotFound:
      return { messageKey: 'errServerTimelineNotFound', recovery: 'open_saves', severity: 'warning' };
    case RPC_ERROR_CODES.CodeNotAuthenticated:
      return { messageKey: 'errServerNotAuthenticated', recovery: 'restart_sidecar', severity: 'error' };
    case RPC_ERROR_CODES.CodeInvalidInput:
      return { messageKey: 'errRpcInvalidInput', recovery: 'retry', severity: 'warning' };
    case RPC_ERROR_CODES.CodeConflict:
      return { messageKey: 'errRpcConflict', recovery: 'resync', severity: 'warning' };
    case RPC_ERROR_CODES.CodePersistenceFailed:
      return { messageKey: 'errServerPersistenceFailed', recovery: 'open_saves', severity: 'error' };
    default:
      return assertNever(code);
  }
}

/**
 * Resolves a structured RPC error payload (preferring `errorKey` over numeric `code`)
 * into a localized message, recovery action, and severity.
 */
export function formatCatalogError(
  input: { code?: number; errorKey?: string } | null | undefined,
  lang: SupportedLang,
): ResolvedErrorMessage | null {
  if (!input || typeof input !== 'object') return null;
  let entry: ErrorCatalogEntry | null = null;
  if (typeof input.errorKey === 'string' && isDomainErrorCode(input.errorKey)) {
    entry = resolveDomainError(input.errorKey);
  } else if (typeof input.code === 'number' && isRPCErrorCode(input.code)) {
    entry = resolveRPCError(input.code);
  }
  if (!entry) return null;
  const strings = getStrings(lang);
  return {
    message: strings[entry.messageKey],
    messageKey: entry.messageKey,
    recovery: entry.recovery,
    severity: entry.severity,
  };
}
