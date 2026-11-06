import { BrowserRouter } from 'react-router-dom';
import { ThemeProvider } from '../theme/ThemeContext';
import { AuthProvider } from '../store/authStore';
import AppRoutes from '../routes/AppRoutes';

export default function App() {
  return (
    <BrowserRouter>
      <ThemeProvider>
        <AuthProvider>
          <AppRoutes />
        </AuthProvider>
      </ThemeProvider>
    </BrowserRouter>
  );
}
