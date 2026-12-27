/* 5-Group Domain Hydration, Bundle Refresh, Seq Resync & Life Album Export */

import {
  state,
  showToast,
  resetTimelineCaches,
  markTabsDirty,
  recordTrajectoryPoint,
  mergeHistoryPts,
} from '../state.js';
import {
  safeBigInt,
  classifyTickDeltaPush,
  formatRPCError,
} from '../format.js';
import { rpc } from '../rpc.js';
import { buildPrintableLifeAlbumHTML } from '../render_viz.js';
import {
  isPanelUnlocked,
  markPanelsSeen,
  refreshAutopilotStatus,
} from './visibility_playback.js';
import { actionsBus, registerActions } from './bus.js';
import type {
  MarketRowDTO,
  TickDeltaDTO,
  WorkstationBundle,
  WorldCountriesPayload,
  WorldCountryRowDTO,
} from '../types/app.js';
import type {
  BiographyExportResponse,
  CountryListInput,
  DomainViewStore,
  ErrorLikeInput,
  JournalTrajectoryResponse,
} from '../types/actions.js';
import type { PropQuoteDraft } from '../types/app.js';
import type { ResyncBundleDTO } from '../../../../sdk/ts/birthseed-wire.d.ts';
import type { PanelViewData } from '../types/panels.js';
import type { LifeAlbumData } from '../types/renderers.js';

export function buildPropertyQuoteParams(
  pq: Partial<PropQuoteDraft> | null | undefined,
  lang: string,
): Record<string, unknown> {
  const draft: Partial<PropQuoteDraft> = pq || {};
  return {
    lang,
    city_id: draft.cityId || '',
    city_def_id: draft.cityDefId || '',
    property_class: draft.propClass || 'residential',
    property_tier: draft.propTier || 'apartment_1br',
    rate_type: draft.rateType || 'fixed',
    term_months: Number(draft.termMonths || 360),
    use_mode: draft.useMode || 'primary',
    joint_with_spouse: Boolean(draft.jointSpouse),
    distressed: Boolean(draft.distressed),
  };
}

export function normalizeCountryList(
  raw: CountryListInput,
  fallback?: readonly WorldCountryRowDTO[] | null,
): readonly WorldCountryRowDTO[] {
  if (Array.isArray(raw)) return raw;
  if (raw && Array.isArray(raw.items)) return raw.items;
  return Array.isArray(fallback) ? fallback : [];
}

const domainViews = (): DomainViewStore => state.domainViews as DomainViewStore;

export async function safeRPC<T = PanelViewData>(
  method: string,
  params?: Record<string, unknown>,
): Promise<T | null> {
  try {
    return await rpc<T>(method, params);
  } catch {
    return null;
  }
}

export async function refreshBook(): Promise<void> {
  const res = await safeRPC<BiographyExportResponse>('export.biography', {
    lang: state.lang,
    format: 'json',
    scope: state.memoirScope || 'actor',
    voice: state.memoirVoice || 'auto',
  });
  state.book = (res && res.book) || null;
  state.dirty.book = false;
  if (state.book && state.book.chapters && state.book.chapters.length > 0) {
    if (state.chapterIdx >= state.book.chapters.length) state.chapterIdx = state.book.chapters.length - 1;
  } else {
    state.chapterIdx = 0;
  }
}

export async function hydrateStorySub(sub: string = state.storySub): Promise<void> {
  state.storySub = sub;
  const views = domainViews();
  if (sub === 'book') await refreshBook();
  else if (sub === 'chronicle') {
    const [otd, traj] = await Promise.all([
      safeRPC('query.on_this_day', { lang: state.lang }),
      safeRPC<JournalTrajectoryResponse>('query.journal_trajectory', { lang: state.lang }),
    ]);
    views.on_this_day = otd;
    (state.domainViews as Record<string, unknown>).player_notes = (traj && traj.meta && Array.isArray(traj.meta.player_notes))
      ? traj.meta.player_notes
      : [];
  } else if (sub === 'news') views.world_news = await safeRPC('query.world_news', { lang: state.lang });
}

export async function saveAspirationProfile(choices: unknown): Promise<void> {
  try {
    const res = await rpc('sim.save_aspiration_profile', { lang: state.lang, choices });
    const views = domainViews();
    const typ = views.typology;
    if (typ && typeof typ === 'object') {
      (typ as Record<string, unknown>).aspiration = res;
    } else {
      views.typology = await safeRPC('query.typology', { lang: state.lang });
    }
    actionsBus.renderAll({ forceCenter: true });
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
}

export async function exportPrintableLifeAlbum(): Promise<void> {
  try {
    const album = await rpc<LifeAlbumData>('query.life_album', { lang: state.lang });
    const html = buildPrintableLifeAlbumHTML(album, state.lang);
    const fn = `birthseed_life_album_${state.timelineId || 'life'}.pdf`;
    if (typeof globalThis.birthseedDesktop !== 'undefined' && typeof globalThis.birthseedDesktop.exportPDF === 'function') {
      const res = await globalThis.birthseedDesktop.exportPDF(fn, html);
      if (res && res.saved === true) {
        showToast(state.lang === 'ru' ? 'PDF-альбом сохранён' : 'PDF Life Album saved');
      } else if (res && res.error) {
        showToast(formatRPCError(res.error, state.lang), true);
      }
      return;
    }
    const iframe = document.createElement('iframe');
    iframe.style.position = 'fixed';
    iframe.style.right = '0';
    iframe.style.bottom = '0';
    iframe.style.width = '0';
    iframe.style.height = '0';
    iframe.style.border = '0';
    document.body.appendChild(iframe);
    const doc = iframe.contentWindow && iframe.contentWindow.document;
    if (doc && iframe.contentWindow) {
      doc.open();
      doc.write(html);
      doc.close();
      iframe.contentWindow.focus();
      iframe.contentWindow.print();
    }
    setTimeout(() => iframe.remove(), 1500);
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
}

export async function hydrateLifeSub(sub: string = state.lifeSub): Promise<void> {
  if ((sub === 'career' && !isPanelUnlocked('life.career')) || (sub === 'housing' && !isPanelUnlocked('life.housing'))) {
    sub = 'profile';
  }
  state.lifeSub = sub;
  const views = domainViews();
  const p = { lang: state.lang };
  if (sub === 'career') markPanelsSeen(['life.career']);
  else if (sub === 'education') markPanelsSeen(['life.education.university']);
  else if (sub === 'health') markPanelsSeen(['life.health.adult']);
  else if (sub === 'housing') markPanelsSeen(['life.housing', 'life.housing.homestead']);
  if (sub === 'profile') {
    const [id, typ, pairs] = await Promise.all([
      safeRPC('query.identity', p),
      safeRPC('query.typology', p),
      safeRPC('query.aspiration_pairs', p),
    ]);
    views.identity = id;
    views.typology = typ;
    views.aspiration_pairs = pairs;
  } else if (sub === 'career') {
    const [car, cs, inv, sp] = await Promise.all([
      safeRPC('query.character', p),
      safeRPC('query.creative_studio', p),
      safeRPC('query.inventor_lab', p),
      safeRPC('query.sports_career', p),
    ]);
    views.career = car;
    views.creative_studio = cs;
    views.inventor_lab = inv;
    views.sports_career = sp;
  } else if (sub === 'education') {
    const eduParams = {
      lang: state.lang,
      target_country_iso3: (state.eduDraft && state.eduDraft.targetISO3) || '',
      degree_tier: (state.eduDraft && state.eduDraft.degreeTier) || '',
      major_id: (state.eduDraft && state.eduDraft.majorId) || '',
    };
    const [edu, cred] = await Promise.all([safeRPC('query.education', eduParams), safeRPC('query.credentials', p)]);
    views.education = edu;
    views.credentials = cred;
  } else if (sub === 'health' || sub === 'lifestyle') {
    const [id, life, subs, ar, sanc] = await Promise.all([
      safeRPC('query.identity', p),
      safeRPC('query.lifestyle', p),
      safeRPC('query.subscriptions', p),
      safeRPC('query.agency_rhythm', p),
      safeRPC('query.sanctuary', p),
    ]);
    views.identity = id;
    views.lifestyle = life;
    views.subscriptions = subs;
    views.agency_rhythm = ar;
    views.sanctuary = sanc;
  } else if (sub === 'housing') {
    const pq = state.propQuoteDraft || {};
    const [hs, sanc, quote] = await Promise.all([
      safeRPC('query.housing', p),
      safeRPC('query.sanctuary', p),
      safeRPC<Record<string, unknown>>('query.property_quote', buildPropertyQuoteParams(pq, state.lang)),
    ]);
    views.housing = hs;
    views.sanctuary = sanc;
    state.propQuoteData = quote;
  } else if (sub === 'benchmarks') {
    const [bm, sc] = await Promise.all([safeRPC('query.benchmarks', p), safeRPC('query.survival_curve', p)]);
    views.benchmarks = bm;
    views.survival_curve = sc;
  }
  state.dirty.life = false;
}

export async function hydrateMoneySub(sub: string = state.moneySub): Promise<void> {
  if (!isPanelUnlocked('money')) return;
  if (!isPanelUnlocked(`money.${sub}`)) {
    const fallback = ['cashflow', 'balance', 'markets', 'businesses', 'items', 'fo', 'planners', 'ledger'].find((s) => isPanelUnlocked(`money.${s}`));
    if (!fallback) return;
    sub = fallback;
  }
  state.moneySub = sub;
  const views = domainViews();
  if (sub === 'items') markPanelsSeen(['money', 'money.items', 'people.items']);
  else markPanelsSeen(['money', `money.${sub}`]);
  const p = { lang: state.lang };
  if (sub === 'cashflow') {
    const [cf, tx] = await Promise.all([safeRPC('query.cashflow', p), safeRPC('query.tax_breakdown', p)]);
    views.cashflow = cf;
    views.tax = tx;
  } else if (sub === 'balance') {
    const [bal, ln, traj, hs] = await Promise.all([
      safeRPC('query.balance_sheet', p),
      safeRPC('query.loans', p),
      safeRPC<JournalTrajectoryResponse>('query.journal_trajectory', p),
      views.housing ? Promise.resolve(views.housing) : safeRPC('query.housing', p),
    ]);
    views.balance = bal;
    views.loans = ln;
    views.trajectory_meta = (traj && traj.meta) || {};
    if (hs) views.housing = hs;
    if (traj && Array.isArray(traj.items) && traj.items.length) {
      mergeHistoryPts(traj.items.slice(-240).map((pt) => ({
        tick: pt.tick,
        date: pt.date || '',
        nw: Number(pt.net_worth_usd || 0),
        hp: Number(pt.health || 0),
        st: Number(pt.stress || 0),
        income: Number(pt.income_usd || 0),
        expenses: Number(pt.expenses_usd || 0),
        passive: Number(pt.passive_income_usd || 0),
        debt: Number(pt.debt_usd || 0),
      })));
    }
  } else if (sub === 'markets') {
    const [mk, ext] = await Promise.all([
      safeRPC<MarketRowDTO[]>('query.markets', { lang: state.lang, offset: 0, limit: 60 }),
      safeRPC('query.markets_extended', p),
    ]);
    state.fullMarkets = mk;
    views.markets_ext = ext;
    state.dirty.markets = false;
  } else if (sub === 'businesses') views.businesses = await safeRPC('query.businesses', p);
  else if (sub === 'items') {
    const [it, gar] = await Promise.all([
      safeRPC('query.items', p),
      safeRPC('query.garage', p),
    ]);
    views.items = it;
    views.garage = gar;
  } else if (sub === 'fo') views.fo = await safeRPC('query.family_office', p);
  else if (sub === 'ledger') views.ledger = await safeRPC('query.sfc_ledger', p);
  else if (sub === 'planners') {
    const pSub = state.plannerSub || 'visa';
    const map: Record<string, string> = {
      visa: 'query.planner_visa',
      city: 'query.planner_city_compare',
      fire: 'query.planner_tax_fire',
    };
    views[`planner_${pSub}`] = await safeRPC(map[pSub] || map.visa, p);
  }
  state.dirty.money = false;
}

export async function hydrateWorldSub(sub: string = state.worldSub, isoOverride = ''): Promise<void> {
  if (sub === 'planners' || sub === 'mobility' || sub === 'macro') {
    sub = 'map';
  }
  if (sub === 'remit' && !isPanelUnlocked('world.remit')) {
    sub = 'map';
  }
  state.worldSub = sub;
  const views = domainViews();
  if (sub === 'remit') markPanelsSeen(['world.remit']);
  const p = { lang: state.lang };
  if (sub === 'map') {
    const worldDirty = Boolean(state.dirty.world);
    const reqs: Promise<void>[] = [];
    if (!state.worldCountries || worldDirty) {
      reqs.push(
        safeRPC<WorldCountryRowDTO[] | WorldCountriesPayload>('query.world_map', p).then((wm) => {
          state.worldCountries = wm;
        }),
      );
    }
    if (!views.migration_arcs || worldDirty) {
      reqs.push(safeRPC('query.migration_arcs', p).then((ma) => { views.migration_arcs = ma; }));
    }
    if (!views.geo) {
      reqs.push(safeRPC('query.geopolitics', p).then((g) => { views.geo = g; }));
    }
    if (!views.mobility || worldDirty) {
      reqs.push(
        safeRPC('query.mobility', { lang: state.lang, target_iso3: isoOverride || state.mapSelectedIso || '' }).then((mb) => {
          views.mobility = mb;
        }),
      );
    }
    if (reqs.length) await Promise.all(reqs);
    state.dirty.world = false;
  } else if (sub === 'news') {
    const [wn, geo] = await Promise.all([safeRPC('query.world_news', p), safeRPC('query.geopolitics', p)]);
    views.world_news = wn;
    views.geo = geo;
  } else if (sub === 'geo') views.geo = await safeRPC('query.geopolitics', p);
  else if (sub === 'remit') views.remit = await safeRPC('query.remittances', p);
}

export async function hydratePeopleSub(sub: string = state.peopleSub): Promise<void> {
  if (['secrets', 'crime', 'civic', 'items'].includes(sub) && !isPanelUnlocked(`people.${sub}`)) {
    sub = 'social';
  }
  state.peopleSub = sub;
  const views = domainViews();
  if (sub === 'social') markPanelsSeen(['people.social.dating', 'people.social.joint_budget']);
  else if (sub === 'kinship') markPanelsSeen(['people.kinship.parenting', 'people.kinship.elder_care']);
  else if (['secrets', 'crime', 'civic', 'items'].includes(sub)) markPanelsSeen([`people.${sub}`]);
  else if (sub === 'legacy') {
    if (state.legacySub === 'estate' && !isPanelUnlocked('people.legacy.estate')) state.legacySub = 'hof';
    if (state.legacySub === 'retirement' && !isPanelUnlocked('people.legacy.retirement')) state.legacySub = 'hof';
    if (state.legacySub === 'estate') markPanelsSeen(['people.legacy.estate']);
    if (state.legacySub === 'retirement') markPanelsSeen(['people.legacy.retirement']);
  }
  const p = { lang: state.lang };
  if (sub === 'social') {
    views.social_hub = await safeRPC('query.social_hub', p);
  } else if (sub === 'kinship') {
    const [ft, par, eld, fp] = await Promise.all([
      safeRPC('query.family_tree', p),
      safeRPC('query.parenting', p),
      safeRPC('query.elder_care', p),
      safeRPC('query.family_plan', p),
    ]);
    views.family_tree = ft;
    views.parenting = par;
    views.elder_care = eld;
    views.family_plan = fp;
  } else if (sub === 'secrets') views.secrets = await safeRPC('query.secrets', p);
  else if (sub === 'crime') {
    const [cr, gar, gam] = await Promise.all([
      safeRPC('query.crime_legal', p),
      safeRPC('query.garage', p),
      safeRPC('query.gambling', p),
    ]);
    views.crime = cr;
    views.garage = gar;
    views.gambling = gam;
  } else if (sub === 'civic') {
    const [cv, cl] = await Promise.all([safeRPC('query.civic', p), safeRPC('query.civil_legal', p)]);
    views.civic = cv;
    views.civil_legal = cl;
  } else if (sub === 'items') {
    const [it, gar] = await Promise.all([
      safeRPC('query.items', p),
      safeRPC('query.garage', p),
    ]);
    views.items = it;
    views.garage = gar;
  } else if (sub === 'legacy') {
    const lSub = state.legacySub || 'estate';
    if (lSub === 'estate') views.estate = await safeRPC('query.estate', p);
    else if (lSub === 'hof') {
      const vOff = Number(state.villagePage || 0) * 36;
      const [hof, hofSum, grain, tw] = await Promise.all([
        safeRPC('query.hall_of_fame', { limit: 30 }),
        safeRPC('query.hall_of_fame_summary', { limit: 50 }),
        safeRPC('query.my_grain', { lang: state.lang, offset: vOff, limit: 36 }),
        safeRPC('query.trophy_wall', p),
      ]);
      views.legacy_hof = hof;
      views.hof_summary = hofSum;
      views.my_grain = grain;
      views.trophy_wall = tw;
    } else if (lSub === 'bucket') views.legacy_bucket = await safeRPC('query.bucket_list', p);
    else {
      const [ret, mp] = await Promise.all([safeRPC('query.retirement', p), safeRPC('query.multi_country_pensions', p)]);
      views.legacy_retirement = ret;
      views.multi_country_pensions = mp;
    }
  }
  state.dirty.people = false;
}

export async function hydrateActiveTab(): Promise<void> {
  const tasks: Promise<unknown>[] = [];
  if (state.activeTab === 'story') tasks.push(hydrateStorySub(state.storySub));
  else if (state.activeTab === 'life') tasks.push(hydrateLifeSub(state.lifeSub));
  else if (state.activeTab === 'money') tasks.push(hydrateMoneySub(state.moneySub));
  else if (state.activeTab === 'world') tasks.push(hydrateWorldSub(state.worldSub));
  else if (state.activeTab === 'people') tasks.push(hydratePeopleSub(state.peopleSub));
  // SA-45/SA-47: Keep backend Plan() action availability synced on interactive action tabs
  if (!state.playing && state.activeTab !== 'story') {
    tasks.push(Promise.resolve(actionsBus.refreshActionsHubIfStale(false)));
  }
  await Promise.all(tasks);
}

export async function refreshBundle(): Promise<void> {
  if (state.refreshPromise) {
    await state.refreshPromise;
    return;
  }
  state.refreshPromise = (async () => {
    const needCountries = state.activeTab === 'world';
    const b = await rpc<WorkstationBundle>('query.workstation_bundle', {
      lang: state.lang,
      include_countries: needCountries,
      markets_limit: state.activeTab === 'money' && state.moneySub === 'markets' ? 60 : 5,
    });
    state.bundle = b;
    state.chronExhausted = false;
    if (needCountries && Array.isArray(b.countries)) {
      state.worldCountries = b.countries;
      state.dirty.world = false;
    }
    if (b && b.overview) {
      const ov = b.overview;
      recordTrajectoryPoint(ov.tick, ov.date, safeBigInt(ov.net_worth_reserve), ov.health, ov.stress);
    }
    await hydrateActiveTab();
    actionsBus.renderAll();
  })();
  try {
    await state.refreshPromise;
  } finally {
    state.refreshPromise = null;
  }
}

export async function resync(): Promise<void> {
  const prevTimelineId = state.timelineId;
  const res = await rpc<ResyncBundleDTO>('sim.resync', { lang: state.lang });
  state.headSeq = res.head_seq || 0;
  state.timelineId = res.timeline_id || state.timelineId;
  if (prevTimelineId && state.timelineId && state.timelineId !== prevTimelineId) {
    resetTimelineCaches();
  }
  state.bundle = res.workstation ?? null;
  state.chronExhausted = false;
  if (res.workstation && Array.isArray(res.workstation.markets)) state.fullMarkets = res.workstation.markets;
  if (res.workstation && Array.isArray(res.workstation.countries)) state.worldCountries = res.workstation.countries;
  markTabsDirty();
  if (res.workstation && res.workstation.overview) {
    const ov = res.workstation.overview;
    recordTrajectoryPoint(ov.tick, ov.date, safeBigInt(ov.net_worth_reserve), ov.health, ov.stress);
  }
  await Promise.all([hydrateActiveTab(), refreshAutopilotStatus()]);
  actionsBus.renderAll();
}

export function handleTickDeltaPush(delta: TickDeltaDTO): void {
  const action = classifyTickDeltaPush(delta, state.headSeq, state.advanceInFlight);
  if (action === 'skip') return;
  if (action === 'resync') { resync().catch(() => {}); return; }
  state.headSeq = delta.to_seq || state.headSeq;
  recordTrajectoryPoint(delta.tick, delta.date, safeBigInt(delta.net_worth_usd), delta.health, delta.stress);
  markTabsDirty();
  refreshBundle().catch(() => {});
}

registerActions({
  refreshBundle: () => refreshBundle(),
  resync: () => resync(),
});
