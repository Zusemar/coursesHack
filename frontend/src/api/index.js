import { createFeed } from './external-feed.js';
import * as mock from './mock-api.js';
import * as http from './http-api.js';

export * from './mock-api.js';

const mode = new URLSearchParams(globalThis.location?.search).get('api');
export const isMock = mode !== 'server';
export const withImports = mode === 'http';

function hybridAPI() {
  const refresh = createFeed(mock.replaceImportedActivities);
  const api = { ...mock };
  for (const name of ['getHome', 'getCatalog', 'getActivity', 'getSimilar', 'getRecommendations', 'getCalendar']) {
    api[name] = async (...args) => {
      const unavailable = await refresh();
      const result = await mock[name](...args);
      if (name === 'getCatalog' && unavailable) result.feedUnavailable = true;
      return result;
    };
  }
  return api;
}

const client = withImports ? hybridAPI() : isMock ? mock : http;
export const {
  getMentorProgram, listMentors, getMentor,
  sendMentorRequest, listMentorRequests, sendFeedback,
  getMe, listInstitutes, listInterestOptions, setInterests, getCatalog, getActivity, getSimilar, getClub, getCourse, getHomework, submitHomework,
  register, cancelRegistration, enroll, leaveCourse, listMyCourses, addToPlans, removeFromPlans,
  getCalendar, getHome, getRecommendations, sendRecommendationFeedback, completeOnboarding, updateEducation,
  checkIn, listCheckinOptions, listAttendances, getStats, getNotificationSettings, setNotifications,
} = client;

export const { advanceOnboarding, skipOnboarding } = http;
export const getCalendarWindow = isMock ? client.getCalendar : http.getCalendarWindow;
export const { analyticsAccess, analyticsCSV, sendAnalytics, recordSignal } = http;
export const { getCreditOptions, listCreditApplications, getCreditApplication, saveCreditApplication } = client;

export function createSignalTracker(inTelegram) {
  let profile;
  function start() {
    if (!inTelegram || !withImports) return;
    profile ??= http.getMe().then(() => true).catch(() => {
      profile = undefined;
      return false;
    });
    return profile;
  }
  async function record(entity, id, action) {
    if (!inTelegram) return;
    if (isMock) {
      if (!withImports || (entity !== 'app' && (entity !== 'activity' || !id.startsWith('ext-')))) return;
      if (!await start()) return;
    }
    await http.recordSignal(entity, id, action);
  }
  return { start, record };
}
