// Presentation only. Exact backend and ingress allowlists independently enforce scope.
export const ownerProjectAPI = import.meta.env?.VITE_OWNER_PROJECT_API === 'true';
export const ownerProjects = ownerProjectAPI || import.meta.env?.VITE_OWNER_PROJECTS === 'true';
