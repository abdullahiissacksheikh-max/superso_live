import api from './api';
import { createSecurityApi } from './securityApi';

/** Owner security API bound to the dashboard HTTP client. */
export const securityService = createSecurityApi(api);
