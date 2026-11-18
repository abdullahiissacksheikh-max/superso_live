import {
  createContext,
  useContext,
  useReducer,
  useEffect,
  useCallback,
  useRef,
  type ReactNode,
} from 'react';
import { createElement } from 'react';
import type { Admin } from '../types/admin.types';
import { tokenStore } from '../utils/token';
import { authService } from '../services/auth.service';

// ── State ────────────────────────────────────────────────────
interface AuthState {
  admin: Admin | null;
  token: string | null;
  isAuthenticated: boolean;
  isLoading: boolean;
}

type AuthAction =
  | { type: 'AUTH_START' }
  | { type: 'AUTH_SUCCESS'; payload: { admin: Admin; token: string | null } }
  | { type: 'AUTH_FAILURE' }
  | { type: 'UPDATE_ADMIN'; payload: Admin }
  | { type: 'UPDATE_TOKEN'; payload: string }
  | { type: 'LOGOUT' };

function authReducer(state: AuthState, action: AuthAction): AuthState {
  switch (action.type) {
    case 'AUTH_START':
      return { ...state, isLoading: true };
    case 'AUTH_SUCCESS':
      return {
        admin: action.payload.admin,
        token: action.payload.token,
        isAuthenticated: true,
        isLoading: false,
      };
    case 'AUTH_FAILURE':
      return { admin: null, token: null, isAuthenticated: false, isLoading: false };
    case 'UPDATE_ADMIN':
      return { ...state, admin: action.payload };
    case 'UPDATE_TOKEN':
      return { ...state, token: action.payload };
    case 'LOGOUT':
      return { admin: null, token: null, isAuthenticated: false, isLoading: false };
    default:
      return state;
  }
}

// ── Context ───────────────────────────────────────────────────
interface AuthContextValue extends AuthState {
  login: (token: string, admin: Admin) => void;
  logout: () => Promise<void>;
  /** Call after a successful profile update to keep the global admin state in sync. */
  updateAdmin: (admin: Admin) => void;
  /** Call after a successful password change to store the fresh JWT. */
  updateToken: (token: string) => void;
}

const AuthContext = createContext<AuthContextValue | null>(null);

// ── Provider ─────────────────────────────────────────────────
export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, dispatch] = useReducer(authReducer, {
    admin: null,
    token: tokenStore.get(),
    isAuthenticated: false,
    isLoading: true,
  });

  const restore = useRef<Promise<Admin | null> | null>(null);
  const generation = useRef(0);
  // The HttpOnly cookie cannot be detected in JavaScript. Discover it through
  // a nullable, anonymous-safe endpoint rather than issuing a protected probe.
  useEffect(() => {
    let alive = true;
    const started = generation.current;
    const storedToken = tokenStore.get();
    restore.current ??= authService.session();
    restore.current.then(admin => {
      if (!alive || generation.current !== started) return;
      if (admin) dispatch({ type: 'AUTH_SUCCESS', payload: { admin, token: storedToken } });
      else { tokenStore.clear(); dispatch({ type: 'AUTH_FAILURE' }); }
    }).catch(() => {
      if (!alive || generation.current !== started) return;
      // Never log request/error objects: they may contain credentials/headers.
      console.error('Session restoration failed. Check session endpoint availability and connectivity.');
      tokenStore.clear(); dispatch({ type: 'AUTH_FAILURE' });
    });
    return () => { alive = false; };
  }, []);

  // Session expiry/revocation is broadcast by the shared API client.
  useEffect(() => {
    const handleAuthExpired = () => {
      generation.current++;
      tokenStore.clear();
      dispatch({ type: 'LOGOUT' });
    };
    const handlePasswordChangeRequired = () => {
      authService.me().then(admin => dispatch({ type: 'UPDATE_ADMIN', payload: admin })).catch(handleAuthExpired);
    };
    window.addEventListener('superso:auth-expired', handleAuthExpired);
    window.addEventListener('superso:password-change-required', handlePasswordChangeRequired);
    return () => {
      window.removeEventListener('superso:auth-expired', handleAuthExpired);
      window.removeEventListener('superso:password-change-required', handlePasswordChangeRequired);
    };
  }, []);

  const login = useCallback((token: string, admin: Admin) => {
    generation.current++;
    tokenStore.set(token);
    dispatch({ type: 'AUTH_SUCCESS', payload: { admin, token } });
  }, []);

  const logout = useCallback(async () => {
    await authService.logout();
    generation.current++;
    tokenStore.clear();
    dispatch({ type: 'LOGOUT' });
  }, []);

  const updateAdmin = useCallback((admin: Admin) => {
    dispatch({ type: 'UPDATE_ADMIN', payload: admin });
  }, []);

  const updateToken = useCallback((token: string) => {
    tokenStore.set(token);
    dispatch({ type: 'UPDATE_TOKEN', payload: token });
  }, []);

  return createElement(
    AuthContext.Provider,
    { value: { ...state, login, logout, updateAdmin, updateToken } },
    children,
  );
}

// ── Hook ──────────────────────────────────────────────────────
export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth must be used within AuthProvider');
  return ctx;
}
