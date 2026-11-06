import { Navigate, Outlet, useLocation } from 'react-router-dom';
import { useAuth } from '../store/authStore';

/**
 * Renders child routes only when the user is authenticated.
 * While the auth state is being validated (initial token check), renders nothing.
 * Unauthenticated users are redirected to /login.
 */
export default function ProtectedRoute() {
  const { admin, isAuthenticated, isLoading } = useAuth();
  const location = useLocation();

  if (isLoading) return null;
  if (!isAuthenticated) return <Navigate to="/login" replace />;

  if (admin?.must_change_password && location.pathname !== '/dashboard/change-password') return <Navigate to="/dashboard/change-password" replace />;
  return <Outlet />;
}
