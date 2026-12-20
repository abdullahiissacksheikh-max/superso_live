// Presentation control only. The API and ingress must independently deny unavailable services.
export const storageEnabled = import.meta.env?.VITE_STORAGE_ENABLED !== 'false';
