import { useState, useEffect, useCallback } from 'react';
import type { CreateProjectPayload, Project, UpdateProjectPayload } from '../types/project.types';
import { projectService } from '../services/project.service';

interface UseProjectsReturn {
  projects: Project[];
  isLoading: boolean;
  error: string | null;
  search: string;
  setSearch: (q: string) => void;
  refetch: () => Promise<void>;
  create: (payload: CreateProjectPayload) => Promise<Project>;
  update: (id: string, payload: UpdateProjectPayload) => Promise<Project>;
  /** archived=true archives, false restores (both idempotent). */
  archive: (id: string, archived: boolean) => Promise<Project>;
  remove: (id: string, opts?: { forceExternal?: boolean }) => Promise<void>;
}

export function useProjects(): UseProjectsReturn {
  const [projects, setProjects] = useState<Project[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [search, setSearchState] = useState('');

  const fetchProjects = useCallback(async (q = '') => {
    setIsLoading(true);
    setError(null);
    try {
      const data = await projectService.list(q);
      setProjects(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load projects');
    } finally {
      setIsLoading(false);
    }
  }, []);

  // Initial load.
  useEffect(() => {
    fetchProjects('');
  }, [fetchProjects]);

  // Re-fetch when search changes (debounced 300ms).
  useEffect(() => {
    const timer = setTimeout(() => {
      fetchProjects(search);
    }, 300);
    return () => clearTimeout(timer);
  }, [search, fetchProjects]);

  const setSearch = useCallback((q: string) => {
    setSearchState(q);
  }, []);

  const refetch = useCallback(() => fetchProjects(search), [fetchProjects, search]);

  const create = useCallback(async (payload: CreateProjectPayload): Promise<Project> => {
    const project = await projectService.create(payload);
    setProjects((prev) => [project, ...prev]);
    return project;
  }, []);

  const update = useCallback(async (id: string, payload: UpdateProjectPayload): Promise<Project> => {
    const project = await projectService.update(id, payload);
    setProjects((prev) => prev.map((p) => (p.id === id ? project : p)));
    return project;
  }, []);

  const archive = useCallback(async (id: string, archived: boolean): Promise<Project> => {
    const project = archived ? await projectService.archive(id) : await projectService.restore(id);
    setProjects((prev) => prev.map((p) => (p.id === id ? project : p)));
    return project;
  }, []);

  const remove = useCallback(async (id: string, opts?: { forceExternal?: boolean }): Promise<void> => {
    await projectService.delete(id, opts);
    setProjects((prev) => prev.filter((p) => p.id !== id));
  }, []);

  return {
    projects,
    isLoading,
    error,
    search,
    setSearch,
    refetch,
    create,
    update,
    archive,
    remove,
  };
}
