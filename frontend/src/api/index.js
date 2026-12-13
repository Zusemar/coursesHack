import * as mock from './mock-api.js';
import * as http from './http-api.js';

export * from './mock-api.js';

export const isMock = new URLSearchParams(globalThis.location?.search).get('api') !== 'server';
export const {
  getMentorProgram, listMentors, getMentor,
  sendMentorRequest, listMentorRequests, sendFeedback,
  getMe, listInstitutes, listInterestOptions, setInterests, getCatalog, getActivity, getSimilar, getClub, getCourse, getHomework, submitHomework,
  register, cancelRegistration, enroll, leaveCourse, listMyCourses, addToPlans, removeFromPlans,
  getCalendar, getHome, getRecommendations, sendRecommendationFeedback, completeOnboarding, updateEducation,
  checkIn, listCheckinOptions, listAttendances, getStats, getNotificationSettings, setNotifications,
} = isMock ? mock : http;

export const { advanceOnboarding, skipOnboarding } = http;
export const getCalendarWindow = isMock ? mock.getCalendar : http.getCalendarWindow;
export const { analyticsAccess, analyticsCSV, sendAnalytics, recordSignal } = http;
export const { getCreditOptions, listCreditApplications, getCreditApplication, saveCreditApplication } = isMock ? mock : http;
