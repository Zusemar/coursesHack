import * as mock from './mock-api.js';
import * as http from './http-api.js';

export * from './mock-api.js';

export const isMock = new URLSearchParams(globalThis.location?.search).get('api') !== 'http';
export const {
  getMe, listInterestOptions, setInterests, getCatalog, getActivity, getSimilar, getClub, getCourse,
  register, cancelRegistration, enroll, leaveCourse, listMyCourses, addToPlans, removeFromPlans,
  getCalendar,
} = isMock ? mock : http;
