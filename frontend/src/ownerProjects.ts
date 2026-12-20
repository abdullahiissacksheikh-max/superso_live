// Presentation only. Exact backend and ingress allowlists independently enforce scope.
export const ownerProjects = import.meta.env?.VITE_OWNER_PROJECTS === 'true';
