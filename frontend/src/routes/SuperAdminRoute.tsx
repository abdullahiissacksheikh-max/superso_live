import { Navigate, Outlet } from 'react-router-dom';
import { useAuth } from '../store/authStore';

/** Supplementary UI boundary; the backend independently checks every operation. */
export default function SuperAdminRoute() {
  const { admin, isAuthenticated, isLoading } = useAuth();
  if (isLoading) return <p role="status">Checking access…</p>;
  if (!isAuthenticated) return <Navigate to="/login" replace />;
  if (admin?.must_change_password) return <Navigate to="/dashboard/change-password" replace />;
  if (admin?.role !== 'super_admin') return <Navigate to="/dashboard" replace />;
  return <Outlet />;
}
