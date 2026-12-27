/* 5-Group Domain Hydration, Bundle Refresh, Seq Resync & Life Album Export */

import {
  state,
  showToast,
  resetTimelineCaches,
  pushNotification,
  markTabsDirty,
  recordTrajectoryPoint,
  mergeHistoryPts,
} from '../state.js';
import {
  safeBigInt,
  mergeChronicleUnique,
  classifyTickDeltaPush,
  formatRPCError,
} from '../format.js';
import { rpc } from '../rpc.js';
import { buildPrintableLifeAlbumHTML } from '../render_viz.js';
import {
  renderBook,
  renderDeathModal,
} from '../render_center.js';
import {
  applyUIVisibility,
  isPanelUnlocked,
  markPanelsSeen,
  trackCompletedActiveProcesses,
  refreshAutopilotStatus,
  stopAutoPlay,
} from './visibility_playback.js';
import {
  renderAll,
  openDeathDialog,
  refreshActionsHubIfStale,
} from './hub_render.js';
import { openBusinessLeversModal } from './modals_business.js';

export async function safeRPC(method, params) {
  try { return await rpc(method, params); } catch { return null; }
}

export async function refreshBook() {
  const res = await safeRPC('export.biography', {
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

export async function hydrateStorySub(sub = state.storySub) {
  state.storySub = sub;
  if (sub === 'book') await refreshBook();
  else if (sub === 'chronicle') {
    const [otd, traj] = await Promise.all([
      safeRPC('query.on_this_day', { lang: state.lang }),
      safeRPC('query.journal_trajectory', { lang: state.lang }),
    ]);
    state.domainViews.on_this_day = otd;
    state.domainViews.player_notes = (traj && traj.meta && Array.isArray(traj.meta.player_notes))
      ? traj.meta.player_notes
      : [];
  } else if (sub === 'news') state.domainViews.world_news = await safeRPC('query.world_news', { lang: state.lang });
}

export async function saveAspirationProfile(choices) {
  try {
    const res = await rpc('sim.save_aspiration_profile', { lang: state.lang, choices });
    if (state.domainViews.typology) {
      state.domainViews.typology.aspiration = res;
    } else {
      state.domainViews.typology = await safeRPC('query.typology', { lang: state.lang });
    }
    renderAll({ forceCenter: true });
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function exportPrintableLifeAlbum() {
  try {
    const album = await rpc('query.life_album', { lang: state.lang });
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
    if (doc) {
      doc.open();
      doc.write(html);
      doc.close();
      iframe.contentWindow.focus();
      iframe.contentWindow.print();
    }
    setTimeout(() => iframe.remove(), 1500);
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function hydrateLifeSub(sub = state.lifeSub) {
  if ((sub === 'career' && !isPanelUnlocked('life.career')) || (sub === 'housing' && !isPanelUnlocked('life.housing'))) {
    sub = 'profile';
  }
  state.lifeSub = sub;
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
    state.domainViews.identity = id;
    state.domainViews.typology = typ;
    state.domainViews.aspiration_pairs = pairs;
  } else if (sub === 'career') {
    const [car, cs, inv, sp] = await Promise.all([
      safeRPC('query.character', p),
      safeRPC('query.creative_studio', p),
      safeRPC('query.inventor_lab', p),
      safeRPC('query.sports_career', p),
    ]);
    state.domainViews.career = car;
    state.domainViews.creative_studio = cs;
    state.domainViews.inventor_lab = inv;
    state.domainViews.sports_career = sp;
  } else if (sub === 'education') {
    const eduParams = {
      lang: state.lang,
      target_country_iso3: (state.eduDraft && state.eduDraft.targetISO3) || '',
      degree_tier: (state.eduDraft && state.eduDraft.degreeTier) || '',
      major_id: (state.eduDraft && state.eduDraft.majorId) || '',
    };
    const [edu, cred] = await Promise.all([safeRPC('query.education', eduParams), safeRPC('query.credentials', p)]);
    state.domainViews.education = edu;
    state.domainViews.credentials = cred;
  } else if (sub === 'health' || sub === 'lifestyle') {
    const [id, life, subs, ar, sanc] = await Promise.all([
      safeRPC('query.identity', p),
      safeRPC('query.lifestyle', p),
      safeRPC('query.subscriptions', p),
      safeRPC('query.agency_rhythm', p),
      safeRPC('query.sanctuary', p),
    ]);
    state.domainViews.identity = id;
    state.domainViews.lifestyle = life;
    state.domainViews.subscriptions = subs;
    state.domainViews.agency_rhythm = ar;
    state.domainViews.sanctuary = sanc;
  } else if (sub === 'housing') {
    const pq = state.propQuoteDraft || {};
    const [hs, sanc, quote] = await Promise.all([
      safeRPC('query.housing', p),
      safeRPC('query.sanctuary', p),
      safeRPC('query.property_quote', {
        lang: state.lang,
        city_id: pq.cityId || '',
        city_def_id: pq.cityDefId || '',
        property_class: pq.propClass || 'residential',
        property_tier: pq.propTier || 'apartment_1br',
        rate_type: pq.rateType || 'fixed',
        term_months: Number(pq.termMonths || 360),
        use_mode: pq.useMode || 'primary',
        joint_with_spouse: Boolean(pq.jointSpouse),
        distressed: Boolean(pq.distressed),
      }),
    ]);
    state.domainViews.housing = hs;
    state.domainViews.sanctuary = sanc;
    state.propQuoteData = quote;
  } else if (sub === 'benchmarks') {
    const [bm, sc] = await Promise.all([safeRPC('query.benchmarks', p), safeRPC('query.survival_curve', p)]);
    state.domainViews.benchmarks = bm;
    state.domainViews.survival_curve = sc;
  }
  state.dirty.life = false;
}

export async function hydrateMoneySub(sub = state.moneySub) {
  if (!isPanelUnlocked('money')) return;
  if (!isPanelUnlocked(`money.${sub}`)) {
    const fallback = ['cashflow', 'balance', 'markets', 'businesses', 'items', 'fo', 'planners', 'ledger'].find((s) => isPanelUnlocked(`money.${s}`));
    if (!fallback) return;
    sub = fallback;
  }
  state.moneySub = sub;
  if (sub === 'items') markPanelsSeen(['money', 'money.items', 'people.items']);
  else markPanelsSeen(['money', `money.${sub}`]);
  const p = { lang: state.lang };
  if (sub === 'cashflow') {
    const [cf, tx] = await Promise.all([safeRPC('query.cashflow', p), safeRPC('query.tax_breakdown', p)]);
    state.domainViews.cashflow = cf;
    state.domainViews.tax = tx;
  } else if (sub === 'balance') {
    const reqs = [
      safeRPC('query.balance_sheet', p),
      safeRPC('query.loans', p),
      safeRPC('query.journal_trajectory', p),
      state.domainViews.housing ? Promise.resolve(state.domainViews.housing) : safeRPC('query.housing', p),
    ];
    const [bal, ln, traj, hs] = await Promise.all(reqs);
    state.domainViews.balance = bal;
    state.domainViews.loans = ln;
    state.domainViews.trajectory_meta = (traj && traj.meta) || {};
    if (hs) state.domainViews.housing = hs;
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
    const [mk, ext] = await Promise.all([safeRPC('query.markets', { lang: state.lang, offset: 0, limit: 60 }), safeRPC('query.markets_extended', p)]);
    state.fullMarkets = mk;
    state.domainViews.markets_ext = ext;
    state.dirty.markets = false;
  } else if (sub === 'businesses') state.domainViews.businesses = await safeRPC('query.businesses', p);
  else if (sub === 'items') {
    const [it, gar] = await Promise.all([
      safeRPC('query.items', p),
      safeRPC('query.garage', p),
    ]);
    state.domainViews.items = it;
    state.domainViews.garage = gar;
  } else if (sub === 'fo') state.domainViews.fo = await safeRPC('query.family_office', p);
  else if (sub === 'ledger') state.domainViews.ledger = await safeRPC('query.sfc_ledger', p);
  else if (sub === 'planners') {
    const pSub = state.plannerSub || 'visa';
    const map = { visa: 'query.planner_visa', city: 'query.planner_city_compare', fire: 'query.planner_tax_fire' };
    state.domainViews[`planner_${pSub}`] = await safeRPC(map[pSub] || map.visa, p);
  }
  state.dirty.money = false;
}

export async function hydrateWorldSub(sub = state.worldSub, isoOverride = '') {
  if (sub === 'planners' || sub === 'mobility' || sub === 'macro') {
    sub = 'map';
  }
  if (sub === 'remit' && !isPanelUnlocked('world.remit')) {
    sub = 'map';
  }
  state.worldSub = sub;
  if (sub === 'remit') markPanelsSeen(['world.remit']);
  const p = { lang: state.lang };
  if (sub === 'map') {
    const worldDirty = Boolean(state.dirty.world);
    const reqs = [];
    if (!state.worldCountries || worldDirty) {
      reqs.push(safeRPC('query.world_map', p).then((wm) => { state.worldCountries = wm; }));
    }
    if (!state.domainViews.migration_arcs || worldDirty) {
      reqs.push(safeRPC('query.migration_arcs', p).then((ma) => { state.domainViews.migration_arcs = ma; }));
    }
    if (!state.domainViews.geo) {
      reqs.push(safeRPC('query.geopolitics', p).then((g) => { state.domainViews.geo = g; }));
    }
    if (!state.domainViews.mobility || worldDirty) {
      reqs.push(safeRPC('query.mobility', { lang: state.lang, target_iso3: isoOverride || state.mapSelectedIso || '' }).then((mb) => { state.domainViews.mobility = mb; }));
    }
    if (reqs.length) await Promise.all(reqs);
    state.dirty.world = false;
  } else if (sub === 'news') {
    const [wn, geo] = await Promise.all([safeRPC('query.world_news', p), safeRPC('query.geopolitics', p)]);
    state.domainViews.world_news = wn;
    state.domainViews.geo = geo;
  } else if (sub === 'geo') state.domainViews.geo = await safeRPC('query.geopolitics', p);
  else if (sub === 'remit') state.domainViews.remit = await safeRPC('query.remittances', p);
}

export async function hydratePeopleSub(sub = state.peopleSub) {
  if (['secrets', 'crime', 'civic', 'items'].includes(sub) && !isPanelUnlocked(`people.${sub}`)) {
    sub = 'social';
  }
  state.peopleSub = sub;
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
    state.domainViews.social_hub = await safeRPC('query.social_hub', p);
  } else if (sub === 'kinship') {
    const [ft, par, eld, fp] = await Promise.all([
      safeRPC('query.family_tree', p),
      safeRPC('query.parenting', p),
      safeRPC('query.elder_care', p),
      safeRPC('query.family_plan', p),
    ]);
    state.domainViews.family_tree = ft;
    state.domainViews.parenting = par;
    state.domainViews.elder_care = eld;
    state.domainViews.family_plan = fp;
  } else if (sub === 'secrets') state.domainViews.secrets = await safeRPC('query.secrets', p);
  else if (sub === 'crime') {
    const [cr, gar, gam] = await Promise.all([
      safeRPC('query.crime_legal', p),
      safeRPC('query.garage', p),
      safeRPC('query.gambling', p),
    ]);
    state.domainViews.crime = cr;
    state.domainViews.garage = gar;
    state.domainViews.gambling = gam;
  } else if (sub === 'civic') {
    const [cv, cl] = await Promise.all([safeRPC('query.civic', p), safeRPC('query.civil_legal', p)]);
    state.domainViews.civic = cv;
    state.domainViews.civil_legal = cl;
  }
  else if (sub === 'items') {
    const [it, gar] = await Promise.all([
      safeRPC('query.items', p),
      safeRPC('query.garage', p),
    ]);
    state.domainViews.items = it;
    state.domainViews.garage = gar;
  } else if (sub === 'legacy') {
    const lSub = state.legacySub || 'estate';
    if (lSub === 'estate') state.domainViews.estate = await safeRPC('query.estate', p);
    else if (lSub === 'hof') {
      const vOff = Number(state.villagePage || 0) * 36;
      const [hof, hofSum, grain, tw] = await Promise.all([
        safeRPC('query.hall_of_fame', { limit: 30 }),
        safeRPC('query.hall_of_fame_summary', { limit: 50 }),
        safeRPC('query.my_grain', { lang: state.lang, offset: vOff, limit: 36 }),
        safeRPC('query.trophy_wall', p),
      ]);
      state.domainViews.legacy_hof = hof;
      state.domainViews.hof_summary = hofSum;
      state.domainViews.my_grain = grain;
      state.domainViews.trophy_wall = tw;
    } else if (lSub === 'bucket') state.domainViews.legacy_bucket = await safeRPC('query.bucket_list', p);
    else {
      const [ret, mp] = await Promise.all([safeRPC('query.retirement', p), safeRPC('query.multi_country_pensions', p)]);
      state.domainViews.legacy_retirement = ret;
      state.domainViews.multi_country_pensions = mp;
    }
  }
  state.dirty.people = false;
}

export async function hydrateActiveTab() {
  const tasks = [];
  if (state.activeTab === 'story') tasks.push(hydrateStorySub(state.storySub));
  else if (state.activeTab === 'life') tasks.push(hydrateLifeSub(state.lifeSub));
  else if (state.activeTab === 'money') tasks.push(hydrateMoneySub(state.moneySub));
  else if (state.activeTab === 'world') tasks.push(hydrateWorldSub(state.worldSub));
  else if (state.activeTab === 'people') tasks.push(hydratePeopleSub(state.peopleSub));
  // SA-45/SA-47: Keep backend Plan() action availability synced on interactive action tabs
  if (!state.playing && state.activeTab !== 'story') tasks.push(refreshActionsHubIfStale(false));
  await Promise.all(tasks);
}

export async function refreshBundle() {
  if (state.refreshPromise) return state.refreshPromise;
  state.refreshPromise = (async () => {
    const needCountries = state.activeTab === 'world';
    const b = await rpc('query.workstation_bundle', {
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
    renderAll();
  })();
  try { await state.refreshPromise; } finally { state.refreshPromise = null; }
}

export async function resync() {
  const prevTimelineId = state.timelineId;
  const res = await rpc('sim.resync', { lang: state.lang });
  state.headSeq = res.head_seq || 0;
  state.timelineId = res.timeline_id || state.timelineId;
  if (prevTimelineId && state.timelineId && state.timelineId !== prevTimelineId) {
    resetTimelineCaches();
  }
  state.bundle = res.workstation;
  state.chronExhausted = false;
  if (res.workstation && Array.isArray(res.workstation.markets)) state.fullMarkets = res.workstation.markets;
  if (res.workstation && Array.isArray(res.workstation.countries)) state.worldCountries = res.workstation.countries;
  markTabsDirty();
  if (res.workstation && res.workstation.overview) {
    const ov = res.workstation.overview;
    recordTrajectoryPoint(ov.tick, ov.date, safeBigInt(ov.net_worth_reserve), ov.health, ov.stress);
  }
  await Promise.all([hydrateActiveTab(), refreshAutopilotStatus()]);
  renderAll();
}

export function handleTickDeltaPush(delta) {
  const action = classifyTickDeltaPush(delta, state.headSeq, state.advanceInFlight);
  if (action === 'skip') return;
  if (action === 'resync') { resync().catch(() => {}); return; }
  state.headSeq = delta.to_seq || state.headSeq;
  recordTrajectoryPoint(delta.tick, delta.date, safeBigInt(delta.net_worth_usd), delta.health, delta.stress);
  markTabsDirty();
  refreshBundle().catch(() => {});
}
