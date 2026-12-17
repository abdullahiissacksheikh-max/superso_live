import { fixture } from './mockApi';
export const useAuth = () => ({logout:async()=>{fixture.logouts++;}});
