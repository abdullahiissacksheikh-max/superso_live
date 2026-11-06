import { Navigate } from 'react-router-dom';

/** Public developer registration is disabled; creation is Super Admin only. */
export default function Register() { return <Navigate to="/login" replace />; }
