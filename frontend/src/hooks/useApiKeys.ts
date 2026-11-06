import { useState, useEffect, useCallback, useRef } from 'react';
import { apiKeyService } from '../services/api-key.service';
import type {
  APIKey,
  APIKeyFilters,
  CreateAPIKeyPayload,
  CreateAPIKeyResponse,
  UpdateAPIKeyPayload,
  RotateAPIKeyResponse,
} from '../types/api-key.types';

interface UseApiKeysReturn {
  apiKeys: APIKey[];
  isLoading: boolean;
  error: string | null;
  filters: APIKeyFilters;
  setFilters: (filters: Partial<APIKeyFilters>) => void;
  refresh: () => void;
  create: (payload: CreateAPIKeyPayload) => Promise<CreateAPIKeyResponse>;
  update: (keyId: string, payload: UpdateAPIKeyPayload) => Promise<APIKey>;
  rotate: (keyId: string) => Promise<RotateAPIKeyResponse>;
  setStatus: (keyId: string, isActive: boolean) => Promise<APIKey>;
  remove: (keyId: string) => Promise<void>;
}

const DEFAULT_FILTERS: APIKeyFilters = {
  search: '',
  env: '',
  status: '',
  sort: 'newest',
};

export function useApiKeys(projectId: string): UseApiKeysReturn {
  const [apiKeys, setApiKeys] = useState<APIKey[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [filters, setFiltersState] = useState<APIKeyFilters>(DEFAULT_FILTERS);
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const fetchRef = useRef<number>(0);

  const fetchKeys = useCallback(
    async (f: APIKeyFilters) => {
      const id = ++fetchRef.current;
      setIsLoading(true);
      setError(null);
      try {
        const keys = await apiKeyService.list(projectId, f);
        if (id === fetchRef.current) {
          setApiKeys(keys);
        }
      } catch (err) {
        if (id === fetchRef.current) {
          setError(err instanceof Error ? err.message : 'Failed to load API keys');
        }
      } finally {
        if (id === fetchRef.current) {
          setIsLoading(false);
        }
      }
    },
    [projectId]
  );

  // Debounce search; apply other filter changes immediately.
  const setFilters = useCallback(
    (partial: Partial<APIKeyFilters>) => {
      setFiltersState((prev) => {
        const next = { ...prev, ...partial };

        if (partial.search !== undefined && partial.search !== prev.search) {
          // Debounce search 300 ms
          if (debounceRef.current) clearTimeout(debounceRef.current);
          debounceRef.current = setTimeout(() => fetchKeys(next), 300);
        } else {
          fetchKeys(next);
        }

        return next;
      });
    },
    [fetchKeys]
  );

  const refresh = useCallback(() => fetchKeys(filters), [fetchKeys, filters]);

  useEffect(() => {
    if (projectId) fetchKeys(filters);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [projectId]);

  // ── CRUD operations ───────────────────────────────────────────────────────

  const create = useCallback(
    async (payload: CreateAPIKeyPayload): Promise<CreateAPIKeyResponse> => {
      const result = await apiKeyService.create(projectId, payload);
      // Optimistically prepend the new key to the list.
      setApiKeys((prev) => [result.api_key, ...prev]);
      return result;
    },
    [projectId]
  );

  const update = useCallback(
    async (keyId: string, payload: UpdateAPIKeyPayload): Promise<APIKey> => {
      const updated = await apiKeyService.update(projectId, keyId, payload);
      setApiKeys((prev) => prev.map((k) => (k.id === keyId ? updated : k)));
      return updated;
    },
    [projectId]
  );

  const rotate = useCallback(
    async (keyId: string): Promise<RotateAPIKeyResponse> => {
      const result = await apiKeyService.rotate(projectId, keyId);
      setApiKeys((prev) => prev.map((k) => (k.id === keyId ? result.api_key : k)));
      return result;
    },
    [projectId]
  );

  const setStatus = useCallback(
    async (keyId: string, isActive: boolean): Promise<APIKey> => {
      const updated = await apiKeyService.setStatus(projectId, keyId, isActive);
      setApiKeys((prev) => prev.map((k) => (k.id === keyId ? updated : k)));
      return updated;
    },
    [projectId]
  );

  const remove = useCallback(
    async (keyId: string): Promise<void> => {
      await apiKeyService.delete(projectId, keyId);
      setApiKeys((prev) => prev.filter((k) => k.id !== keyId));
    },
    [projectId]
  );

  return {
    apiKeys,
    isLoading,
    error,
    filters,
    setFilters,
    refresh,
    create,
    update,
    rotate,
    setStatus,
    remove,
  };
}
