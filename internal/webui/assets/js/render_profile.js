/* Thin ES Barrel: Profile, Health, Lifestyle, Kinship, Mobility & Social Renderers */

export { isMedicalSubscription } from './panels/profile_shared.js';
export {
  openBeliefModal,
  openAspirationReflectionModal,
  renderProfileIdentityView,
} from './panels/profile_identity.js';
export {
  openCustomGoalModal,
  openRoutineHabitsModal,
  renderHealthView,
} from './panels/profile_health.js';
export {
  openLifeRhythmModal,
  openLivingStandardModal,
  openHobbiesModal,
  openPetsModal,
} from './panels/profile_lifestyle_modals.js';
export {
  renderLifestyleView,
  renderHealthLifestyleView,
} from './panels/profile_lifestyle.js';
export {
  openFamilyPlanningModal,
  renderKinshipFamilyView,
  renderMobilityAndTravelView,
} from './panels/profile_kinship.js';
export {
  openSocialActionModal,
  renderPersonDossierModal,
} from './panels/profile_social_modals.js';
export { renderRelationshipsDatingView } from './panels/profile_social.js';
