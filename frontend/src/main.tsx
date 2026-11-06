import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import './theme/index.css';
import App from './app/App';

// Apply initial theme before first render to avoid flash.
const stored = localStorage.getItem('superso-theme');
const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
const theme = stored === 'light' || stored === 'dark' ? stored : prefersDark ? 'dark' : 'light';
document.documentElement.setAttribute('data-theme', theme);

const root = document.getElementById('root');
if (!root) throw new Error('Root element not found');

createRoot(root).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
