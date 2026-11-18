import { BrowserRouter } from 'react-router-dom';
import { ThemeProvider } from '../theme/ThemeContext';
import { AuthProvider } from '../store/authStore';
import AppRoutes from '../routes/AppRoutes';
import { PublishedWebsiteProvider } from '../components/website/PublishedWebsite';

export default function App() {
  return (
    <BrowserRouter>
      <ThemeProvider>
        <PublishedWebsiteProvider><AuthProvider>
          <AppRoutes />
        </AuthProvider></PublishedWebsiteProvider>
      </ThemeProvider>
    </BrowserRouter>
  );
}
