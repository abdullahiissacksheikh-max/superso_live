import { useEffect, useState, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import {
  listInbox,
  markInboxRead,
  markInboxUnread,
  markAllInboxRead,
  archiveInboxItem,
  archiveAllInbox,
  restoreInboxItem,
  starInboxItem,
  unstarInboxItem,
  deleteInboxItem,
  permanentDeleteInboxItem,
  deleteAllInbox,
  getInboxCount,
  getInboxCategories,
  type InboxItem,
  type InboxListParams,
} from '../../../services/notification.service';

// ── constants ─────────────────────────────────────────────────────────────────

const LIMIT = 25;

const PRIORITY_COLORS: Record<string, string> = {
  low: 'var(--text-tertiary)',
  normal: 'var(--text-secondary)',
  high: 'var(--warning)',
  urgent: 'var(--error)',
};

const PRIORITY_BG: Record<string, string> = {
  low: 'transparent',
  normal: 'transparent',
  high: 'rgba(245,158,11,0.08)',
  urgent: 'rgba(239,68,68,0.08)',
};

// ── helpers ───────────────────────────────────────────────────────────────────

function fmtDate(iso: string) {
  const d = new Date(iso);
  const now = new Date();
  const diff = now.getTime() - d.getTime();
  if (diff < 60_000) return 'just now';
  if (diff < 3_600_000) return `${Math.floor(diff / 60_000)}m ago`;
  if (diff < 86_400_000) return `${Math.floor(diff / 3_600_000)}h ago`;
  return d.toLocaleDateString(undefined, { month: 'short', day: 'numeric', year: 'numeric' });
}

// ── types ─────────────────────────────────────────────────────────────────────

type ViewMode = 'inbox' | 'archived' | 'starred';
type SortOption = 'created_at_desc' | 'created_at_asc' | 'priority_desc' | 'priority_asc';

// ── component ─────────────────────────────────────────────────────────────────

export default function NotificationInbox() {
  const { id: projectId } = useParams<{ id: string }>();

  // filter / view state
  const [userIdFilter, setUserIdFilter] = useState('');
  const [userIdInput, setUserIdInput] = useState('');
  const [viewMode, setViewMode] = useState<ViewMode>('inbox');
  const [categoryFilter, setCategoryFilter] = useState('');
  const [searchQuery, setSearchQuery] = useState('');
  const [unreadOnly, setUnreadOnly] = useState(false);
  const [sortBy, setSortBy] = useState<SortOption>('created_at_desc');
  const [offset, setOffset] = useState(0);

  // data
  const [items, setItems] = useState<InboxItem[]>([]);
  const [total, setTotal] = useState(0);
  const [unreadCount, setUnreadCount] = useState(0);
  const [totalCount, setTotalCount] = useState(0);
  const [archivedCount, setArchivedCount] = useState(0);
  const [starredCount, setStarredCount] = useState(0);
  const [categories, setCategories] = useState<string[]>([]);

  // ui
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [actionLoading, setActionLoading] = useState<Record<string, boolean>>({});
  const [bulkLoading, setBulkLoading] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState<{ id: string; permanent: boolean } | null>(null);
  const [confirmBulk, setConfirmBulk] = useState<'archive-all' | 'delete-all' | null>(null);

  // ── load items ─────────────────────────────────────────────────────────────

  const load = useCallback(() => {
    if (!projectId) return;
    setLoading(true);
    setError('');

    const params: InboxListParams = {
      archived: viewMode === 'archived',
      starred: viewMode === 'starred' ? true : undefined,
      unread: unreadOnly || undefined,
      category: categoryFilter || undefined,
      search: searchQuery || undefined,
      sort: sortBy,
      limit: LIMIT,
      offset,
    };
    if (userIdFilter) params.user_id = userIdFilter;

    listInbox(projectId, params)
      .then((r) => {
        setItems(r.data.data?.items ?? []);
        setTotal(r.data.data?.total ?? 0);
        setUnreadCount(r.data.data?.unread_count ?? 0);
      })
      .catch(() => setError('Failed to load inbox'))
      .finally(() => setLoading(false));
  }, [projectId, userIdFilter, viewMode, unreadOnly, categoryFilter, searchQuery, sortBy, offset]);

  const loadStats = useCallback(() => {
    if (!projectId) return;
    const uid = userIdFilter || undefined;

    // Total + unread
    getInboxCount(projectId, uid).then((r) => {
      setTotalCount(r.data.data?.total ?? 0);
      setUnreadCount(r.data.data?.unread ?? 0);
    }).catch(() => {});

    // Archived count
    listInbox(projectId, { user_id: uid, archived: true, limit: 1, offset: 0 })
      .then((r) => setArchivedCount(r.data.data?.total ?? 0))
      .catch(() => {});

    // Starred count
    listInbox(projectId, { user_id: uid, starred: true, limit: 1, offset: 0 })
      .then((r) => setStarredCount(r.data.data?.total ?? 0))
      .catch(() => {});

    // Categories
    getInboxCategories(projectId, uid).then((r) => {
      setCategories(r.data.data?.categories ?? []);
    }).catch(() => {});
  }, [projectId, userIdFilter]);

  useEffect(() => { load(); }, [load]);
  useEffect(() => { loadStats(); }, [loadStats]);

  const reload = () => { load(); loadStats(); };

  // Apply user_id filter
  const applyUserFilter = () => {
    setUserIdFilter(userIdInput.trim());
    setOffset(0);
  };

  const clearUserFilter = () => {
    setUserIdInput('');
    setUserIdFilter('');
    setOffset(0);
  };

  // ── per-item actions ───────────────────────────────────────────────────────

  function setItemLoading(id: string, v: boolean) {
    setActionLoading((prev) => ({ ...prev, [id]: v }));
  }

  async function doAction(id: string, fn: () => Promise<unknown>) {
    setItemLoading(id, true);
    try { await fn(); reload(); } catch { /* ignore */ }
    finally { setItemLoading(id, false); }
  }

  const toggleRead = (item: InboxItem) =>
    doAction(item.id, () =>
      item.is_read ? markInboxUnread(projectId!, item.id) : markInboxRead(projectId!, item.id)
    );

  const toggleStar = (item: InboxItem) =>
    doAction(item.id, () =>
      item.is_starred ? unstarInboxItem(projectId!, item.id) : starInboxItem(projectId!, item.id)
    );

  const toggleArchive = (item: InboxItem) =>
    doAction(item.id, () =>
      item.is_archived ? restoreInboxItem(projectId!, item.id) : archiveInboxItem(projectId!, item.id)
    );

  const handleDelete = (id: string, permanent: boolean) => setConfirmDelete({ id, permanent });

  const confirmDoDelete = async () => {
    if (!confirmDelete || !projectId) return;
    setItemLoading(confirmDelete.id, true);
    try {
      if (confirmDelete.permanent) {
        await permanentDeleteInboxItem(projectId, confirmDelete.id);
      } else {
        await deleteInboxItem(projectId, confirmDelete.id);
      }
      if (selectedId === confirmDelete.id) setSelectedId(null);
      reload();
    } catch { /* ignore */ }
    finally {
      setItemLoading(confirmDelete.id, false);
      setConfirmDelete(null);
    }
  };

  // ── bulk actions ───────────────────────────────────────────────────────────

  const doBulk = async (action: 'mark-all-read' | 'archive-all' | 'delete-all') => {
    if (!projectId || !userIdFilter) return;
    setBulkLoading(true);
    setConfirmBulk(null);
    try {
      if (action === 'mark-all-read') await markAllInboxRead(projectId, userIdFilter);
      else if (action === 'archive-all') await archiveAllInbox(projectId, userIdFilter);
      else if (action === 'delete-all') await deleteAllInbox(projectId, userIdFilter);
      setSelectedId(null);
      reload();
    } catch { /* ignore */ }
    finally { setBulkLoading(false); }
  };

  // ── derived ────────────────────────────────────────────────────────────────

  const selectedItem = items.find((i) => i.id === selectedId);

  // ── render ─────────────────────────────────────────────────────────────────

  return (
    <div style={{ padding: 32, minHeight: '100%' }}>

      {/* Header */}
      <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', marginBottom: 20, gap: 16, flexWrap: 'wrap' }}>
        <div>
          <h2 style={{ margin: 0, fontSize: '1.2rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', display: 'flex', alignItems: 'center', gap: 8 }}>
            Inbox
            {unreadCount > 0 && (
              <span style={{
                background: 'var(--accent)', color: 'var(--text-on-accent)',
                borderRadius: 'var(--radius-full)', fontSize: '0.65rem',
                padding: '2px 7px', fontWeight: 600,
              }}>
                {unreadCount}
              </span>
            )}
          </h2>
          <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
            {userIdFilter
              ? `Viewing inbox for user: ${userIdFilter}`
              : "Project-wide — all users' in-app notifications"}
          </p>
        </div>

        {/* User ID filter */}
        <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
          <input
            value={userIdInput}
            onChange={(e) => setUserIdInput(e.target.value)}
            onKeyDown={(e) => { if (e.key === 'Enter') applyUserFilter(); }}
            placeholder="Filter by user ID (optional)"
            style={{
              padding: '7px 12px', borderRadius: 'var(--radius-md)',
              border: `1px solid ${userIdFilter ? 'var(--accent)' : 'var(--border-default)'}`,
              background: 'var(--bg-surface)',
              color: 'var(--text-primary)', fontSize: '0.82rem', width: 240,
              outline: 'none',
            }}
          />
          <button
            onClick={applyUserFilter}
            style={{
              padding: '7px 14px', borderRadius: 'var(--radius-md)',
              border: 'none', background: 'var(--accent)', color: 'var(--text-on-accent)',
              fontSize: '0.82rem', cursor: 'pointer', fontWeight: 500,
            }}
          >
            Filter
          </button>
          {userIdFilter && (
            <button
              onClick={clearUserFilter}
              title="Clear user filter"
              style={{
                padding: '7px 10px', borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)', background: 'transparent',
                color: 'var(--text-secondary)', fontSize: '0.82rem', cursor: 'pointer',
              }}
            >
              ✕
            </button>
          )}
        </div>
      </div>

      {/* Stats bar */}
      <div style={{ display: 'flex', gap: 12, marginBottom: 20, flexWrap: 'wrap' }}>
        {[
          { label: 'Total', value: totalCount, color: 'var(--text-secondary)' },
          { label: 'Unread', value: unreadCount, color: 'var(--accent)' },
          { label: 'Archived', value: archivedCount, color: 'var(--text-tertiary)' },
          { label: 'Starred', value: starredCount, color: 'var(--warning)' },
        ].map(({ label, value, color }) => (
          <div key={label} style={{
            padding: '8px 16px', borderRadius: 'var(--radius-md)',
            border: '1px solid var(--border-default)', background: 'var(--bg-surface)',
            display: 'flex', flexDirection: 'column', alignItems: 'center', minWidth: 72,
          }}>
            <span style={{ fontSize: '1.1rem', fontWeight: 700, color }}>{value}</span>
            <span style={{ fontSize: '0.68rem', color: 'var(--text-tertiary)', marginTop: 1 }}>{label}</span>
          </div>
        ))}
      </div>

      {/* Controls bar */}
      <div style={{ display: 'flex', gap: 10, marginBottom: 16, flexWrap: 'wrap', alignItems: 'center' }}>

        {/* View mode tabs */}
        <div style={{ display: 'flex', gap: 4, background: 'var(--bg-muted)', borderRadius: 'var(--radius-md)', padding: 3 }}>
          {(['inbox', 'archived', 'starred'] as ViewMode[]).map((mode) => (
            <button key={mode} onClick={() => { setViewMode(mode); setOffset(0); }} style={{
              padding: '5px 14px', borderRadius: 'var(--radius-sm)', border: 'none',
              background: viewMode === mode ? 'var(--bg-surface)' : 'transparent',
              color: viewMode === mode ? 'var(--text-primary)' : 'var(--text-secondary)',
              fontSize: '0.8rem', cursor: 'pointer', fontWeight: viewMode === mode ? 600 : 400,
              boxShadow: viewMode === mode ? 'var(--shadow-xs)' : 'none',
              textTransform: 'capitalize',
            }}>
              {mode}
            </button>
          ))}
        </div>

        {/* Unread toggle */}
        <button onClick={() => { setUnreadOnly((v) => !v); setOffset(0); }} style={{
          padding: '5px 12px', borderRadius: 'var(--radius-full)',
          border: `1px solid ${unreadOnly ? 'var(--accent)' : 'var(--border-default)'}`,
          background: unreadOnly ? 'var(--accent-subtle)' : 'transparent',
          color: unreadOnly ? 'var(--accent)' : 'var(--text-secondary)',
          fontSize: '0.78rem', cursor: 'pointer',
        }}>
          Unread only
        </button>

        {/* Category filter */}
        {categories.length > 0 && (
          <select
            value={categoryFilter}
            onChange={(e) => { setCategoryFilter(e.target.value); setOffset(0); }}
            style={{
              padding: '5px 10px', borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)', background: 'var(--bg-surface)',
              color: 'var(--text-secondary)', fontSize: '0.78rem', cursor: 'pointer',
            }}
          >
            <option value="">All categories</option>
            {categories.map((c) => (
              <option key={c} value={c}>{c}</option>
            ))}
          </select>
        )}

        {/* Sort */}
        <select
          value={sortBy}
          onChange={(e) => { setSortBy(e.target.value as SortOption); setOffset(0); }}
          style={{
            padding: '5px 10px', borderRadius: 'var(--radius-md)',
            border: '1px solid var(--border-default)', background: 'var(--bg-surface)',
            color: 'var(--text-secondary)', fontSize: '0.78rem', cursor: 'pointer',
          }}
        >
          <option value="created_at_desc">Newest first</option>
          <option value="created_at_asc">Oldest first</option>
          <option value="priority_desc">Highest priority</option>
          <option value="priority_asc">Lowest priority</option>
        </select>

        {/* Search */}
        <input
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          onKeyDown={(e) => { if (e.key === 'Enter') { setOffset(0); load(); } }}
          placeholder="Search title / body…"
          style={{
            padding: '5px 12px', borderRadius: 'var(--radius-md)',
            border: '1px solid var(--border-default)', background: 'var(--bg-surface)',
            color: 'var(--text-primary)', fontSize: '0.78rem', width: 200,
          }}
        />

        <div style={{ flex: 1 }} />

        {/* Bulk actions — only available when a user is filtered */}
        {viewMode === 'inbox' && userIdFilter && (
          <div style={{ display: 'flex', gap: 8 }}>
            <button onClick={() => doBulk('mark-all-read')} disabled={bulkLoading} style={{
              padding: '5px 12px', borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)', background: 'transparent',
              color: 'var(--text-secondary)', fontSize: '0.78rem', cursor: 'pointer',
            }}>
              Mark all read
            </button>
            <button onClick={() => setConfirmBulk('archive-all')} disabled={bulkLoading} style={{
              padding: '5px 12px', borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)', background: 'transparent',
              color: 'var(--text-secondary)', fontSize: '0.78rem', cursor: 'pointer',
            }}>
              Archive all
            </button>
            <button onClick={() => setConfirmBulk('delete-all')} disabled={bulkLoading} style={{
              padding: '5px 12px', borderRadius: 'var(--radius-md)',
              border: '1px solid var(--error)', background: 'transparent',
              color: 'var(--error)', fontSize: '0.78rem', cursor: 'pointer',
            }}>
              Delete all
            </button>
          </div>
        )}
      </div>

      {/* Error */}
      {error && (
        <div style={{
          padding: '10px 16px', borderRadius: 'var(--radius-md)',
          background: 'var(--error-subtle)', color: 'var(--error)',
          fontSize: '0.82rem', marginBottom: 16,
        }}>{error}</div>
      )}

      {/* Main layout: list + detail panel */}
      <div style={{ display: 'flex', gap: 16, alignItems: 'flex-start' }}>

        {/* List */}
        <div style={{ flex: 1, minWidth: 0 }}>
          {loading ? (
            <div style={{ padding: 32, textAlign: 'center', color: 'var(--text-tertiary)', fontSize: '0.82rem' }}>
              Loading…
            </div>
          ) : items.length === 0 ? (
            <div style={{
              padding: 40, textAlign: 'center', borderRadius: 'var(--radius-lg)',
              border: '1px dashed var(--border-default)', color: 'var(--text-secondary)',
            }}>
              <div style={{ fontSize: '1.8rem', marginBottom: 8 }}>
                {viewMode === 'archived' ? '📦' : viewMode === 'starred' ? '⭐' : '📭'}
              </div>
              <div style={{ fontWeight: 500 }}>
                {viewMode === 'archived' ? 'No archived messages' : viewMode === 'starred' ? 'No starred messages' : 'No notifications found'}
              </div>
              {!userIdFilter && (
                <div style={{ fontSize: '0.78rem', marginTop: 6, color: 'var(--text-tertiary)' }}>
                  Showing project-wide results. Use the user ID filter to narrow down.
                </div>
              )}
            </div>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
              {items.map((item) => (
                <div
                  key={item.id}
                  onClick={() => setSelectedId(selectedId === item.id ? null : item.id)}
                  style={{
                    padding: '12px 14px',
                    borderRadius: 'var(--radius-md)',
                    border: `1px solid ${selectedId === item.id ? 'var(--accent)' : 'var(--border-default)'}`,
                    background: selectedId === item.id
                      ? 'var(--accent-subtle)'
                      : item.is_read ? 'var(--bg-surface)' : 'var(--bg-elevated)',
                    cursor: 'pointer',
                    transition: 'border-color 0.15s, background 0.15s',
                    position: 'relative',
                    ...(!item.is_read ? { borderLeft: '3px solid var(--accent)' } : {}),
                    ...(PRIORITY_BG[item.priority] !== 'transparent' ? { background: PRIORITY_BG[item.priority] } : {}),
                  }}
                >
                  <div style={{ display: 'flex', alignItems: 'flex-start', gap: 10 }}>
                    {/* Unread dot */}
                    <div style={{
                      width: 8, height: 8, borderRadius: '50%', marginTop: 5, flexShrink: 0,
                      background: item.is_read ? 'transparent' : 'var(--accent)',
                    }} />

                    <div style={{ flex: 1, minWidth: 0 }}>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 3 }}>
                        <span style={{
                          fontWeight: item.is_read ? 400 : 600,
                          fontSize: '0.875rem',
                          color: 'var(--text-primary)',
                          overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap',
                        }}>
                          {item.title}
                        </span>
                        {item.priority !== 'normal' && (
                          <span style={{
                            fontSize: '0.65rem', padding: '1px 6px', borderRadius: 'var(--radius-full)',
                            background: PRIORITY_BG[item.priority] || 'var(--bg-muted)',
                            color: PRIORITY_COLORS[item.priority], fontWeight: 600,
                            border: `1px solid ${PRIORITY_COLORS[item.priority]}`,
                            flexShrink: 0,
                          }}>
                            {item.priority.toUpperCase()}
                          </span>
                        )}
                        {item.category && (
                          <span style={{
                            fontSize: '0.65rem', padding: '1px 6px', borderRadius: 'var(--radius-full)',
                            background: 'var(--bg-muted)', color: 'var(--text-secondary)',
                            flexShrink: 0,
                          }}>
                            {item.category}
                          </span>
                        )}
                        {/* Show user_id when in project-wide mode */}
                        {!userIdFilter && (
                          <span style={{
                            fontSize: '0.6rem', padding: '1px 6px', borderRadius: 'var(--radius-full)',
                            background: 'var(--bg-muted)', color: 'var(--text-tertiary)',
                            fontFamily: 'monospace', flexShrink: 0, maxWidth: 120,
                            overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap',
                          }}>
                            {item.user_id}
                          </span>
                        )}
                      </div>
                      <div style={{
                        fontSize: '0.78rem', color: 'var(--text-secondary)',
                        overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap',
                      }}>
                        {item.body}
                      </div>
                      <div style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)', marginTop: 4 }}>
                        {fmtDate(item.created_at)}
                      </div>
                    </div>

                    {/* Quick action icons */}
                    <div
                      style={{ display: 'flex', gap: 6, flexShrink: 0 }}
                      onClick={(e) => e.stopPropagation()}
                    >
                      <button
                        title={item.is_starred ? 'Unstar' : 'Star'}
                        disabled={actionLoading[item.id]}
                        onClick={() => toggleStar(item)}
                        style={{
                          background: 'none', border: 'none', cursor: 'pointer',
                          color: item.is_starred ? 'var(--warning)' : 'var(--text-tertiary)',
                          fontSize: '0.9rem', padding: 2,
                        }}
                      >
                        {item.is_starred ? '★' : '☆'}
                      </button>
                      <button
                        title={item.is_read ? 'Mark unread' : 'Mark read'}
                        disabled={actionLoading[item.id]}
                        onClick={() => toggleRead(item)}
                        style={{
                          background: 'none', border: 'none', cursor: 'pointer',
                          color: 'var(--text-tertiary)', fontSize: '0.75rem', padding: 2,
                        }}
                      >
                        {item.is_read ? '○' : '●'}
                      </button>
                      <button
                        title={item.is_archived ? 'Restore' : 'Archive'}
                        disabled={actionLoading[item.id]}
                        onClick={() => toggleArchive(item)}
                        style={{
                          background: 'none', border: 'none', cursor: 'pointer',
                          color: 'var(--text-tertiary)', fontSize: '0.75rem', padding: 2,
                        }}
                      >
                        {item.is_archived ? '↩' : '⊡'}
                      </button>
                      <button
                        title="Delete"
                        disabled={actionLoading[item.id]}
                        onClick={() => handleDelete(item.id, false)}
                        style={{
                          background: 'none', border: 'none', cursor: 'pointer',
                          color: 'var(--text-tertiary)', fontSize: '0.75rem', padding: 2,
                        }}
                      >
                        ✕
                      </button>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          )}

          {/* Pagination */}
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: 16 }}>
            <span style={{ fontSize: '0.78rem', color: 'var(--text-secondary)' }}>
              {items.length > 0
                ? `${offset + 1}–${Math.min(offset + LIMIT, total)} of ${total}`
                : `0 of ${total}`}
            </span>
            <div style={{ display: 'flex', gap: 8 }}>
              <button
                onClick={() => setOffset((v) => Math.max(0, v - LIMIT))}
                disabled={offset === 0}
                style={{
                  padding: '5px 14px', borderRadius: 'var(--radius-md)',
                  border: '1px solid var(--border-default)', background: 'transparent',
                  color: 'var(--text-secondary)', fontSize: '0.78rem', cursor: 'pointer',
                  opacity: offset === 0 ? 0.4 : 1,
                }}
              >
                ← Prev
              </button>
              <button
                onClick={() => setOffset((v) => v + LIMIT)}
                disabled={offset + LIMIT >= total}
                style={{
                  padding: '5px 14px', borderRadius: 'var(--radius-md)',
                  border: '1px solid var(--border-default)', background: 'transparent',
                  color: 'var(--text-secondary)', fontSize: '0.78rem', cursor: 'pointer',
                  opacity: offset + LIMIT >= total ? 0.4 : 1,
                }}
              >
                Next →
              </button>
            </div>
          </div>
        </div>

        {/* Detail panel */}
        {selectedItem && (
          <div style={{
            width: 360, flexShrink: 0, borderRadius: 'var(--radius-lg)',
            border: '1px solid var(--border-default)', background: 'var(--bg-surface)',
            padding: 20, position: 'sticky', top: 24,
          }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
              <span style={{ fontWeight: 600, fontSize: '0.9rem', color: 'var(--text-primary)' }}>Detail</span>
              <button onClick={() => setSelectedId(null)} style={{
                background: 'none', border: 'none', cursor: 'pointer',
                color: 'var(--text-tertiary)', fontSize: '1rem',
              }}>✕</button>
            </div>

            <div style={{ marginBottom: 14 }}>
              <div style={{ fontWeight: 600, fontSize: '0.95rem', color: 'var(--text-primary)', marginBottom: 6 }}>
                {selectedItem.title}
              </div>
              <div style={{ fontSize: '0.82rem', color: 'var(--text-secondary)', lineHeight: 1.6 }}>
                {selectedItem.body}
              </div>
            </div>

            {/* Meta grid */}
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '8px 12px', fontSize: '0.75rem', marginBottom: 16 }}>
              <MetaField label="User ID" value={<span style={{ fontFamily: 'monospace', fontSize: '0.7rem' }}>{selectedItem.user_id}</span>} />
              <MetaField label="Priority" value={
                <span style={{ color: PRIORITY_COLORS[selectedItem.priority], fontWeight: 600 }}>
                  {selectedItem.priority}
                </span>
              } />
              <MetaField label="Category" value={selectedItem.category || '—'} />
              <MetaField label="Read" value={selectedItem.is_read ? `✓ ${selectedItem.read_at ? fmtDate(selectedItem.read_at) : ''}` : 'No'} />
              <MetaField label="Starred" value={selectedItem.is_starred ? '★ Yes' : 'No'} />
              <MetaField label="Clicked" value={selectedItem.clicked ? `✓ ${selectedItem.clicked_at ? fmtDate(selectedItem.clicked_at) : ''}` : 'No'} />
              <MetaField label="Archived" value={selectedItem.is_archived ? 'Yes' : 'No'} />
              <MetaField label="Created" value={fmtDate(selectedItem.created_at)} />
              <MetaField label="Updated" value={fmtDate(selectedItem.updated_at)} />
              {selectedItem.log_id && <MetaField label="Log ID" value={selectedItem.log_id.slice(0, 8) + '…'} />}
              {selectedItem.batch_id && <MetaField label="Batch ID" value={selectedItem.batch_id.slice(0, 8) + '…'} />}
            </div>

            {selectedItem.action_url && (
              <div style={{ marginBottom: 12 }}>
                <div style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)', marginBottom: 4 }}>Action URL</div>
                <a
                  href={selectedItem.action_url}
                  target="_blank"
                  rel="noreferrer"
                  style={{ fontSize: '0.75rem', color: 'var(--accent)', wordBreak: 'break-all' }}
                >
                  {selectedItem.action_url}
                </a>
              </div>
            )}

            {selectedItem.metadata && Object.keys(selectedItem.metadata).length > 0 && (
              <div style={{ marginBottom: 12 }}>
                <div style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)', marginBottom: 4 }}>Metadata</div>
                <pre style={{
                  fontSize: '0.7rem', color: 'var(--text-secondary)',
                  background: 'var(--bg-muted)', borderRadius: 'var(--radius-sm)',
                  padding: 8, margin: 0, overflowX: 'auto', whiteSpace: 'pre-wrap',
                }}>
                  {JSON.stringify(selectedItem.metadata, null, 2)}
                </pre>
              </div>
            )}

            {/* Detail actions */}
            <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
              <button onClick={() => toggleStar(selectedItem)} disabled={actionLoading[selectedItem.id]} style={btnStyle('var(--border-default)', 'var(--text-secondary)')}>
                {selectedItem.is_starred ? '☆ Unstar' : '★ Star'}
              </button>
              <button onClick={() => toggleRead(selectedItem)} disabled={actionLoading[selectedItem.id]} style={btnStyle('var(--border-default)', 'var(--text-secondary)')}>
                {selectedItem.is_read ? 'Mark Unread' : 'Mark Read'}
              </button>
              <button onClick={() => toggleArchive(selectedItem)} disabled={actionLoading[selectedItem.id]} style={btnStyle('var(--border-default)', 'var(--text-secondary)')}>
                {selectedItem.is_archived ? '↩ Restore' : '⊡ Archive'}
              </button>
              <button onClick={() => handleDelete(selectedItem.id, false)} disabled={actionLoading[selectedItem.id]} style={btnStyle('var(--border-default)', 'var(--error)')}>
                Delete
              </button>
              <button onClick={() => handleDelete(selectedItem.id, true)} disabled={actionLoading[selectedItem.id]} style={btnStyle('var(--error)', 'var(--error)', true)}>
                Permanently Delete
              </button>
            </div>
          </div>
        )}
      </div>

      {/* Delete confirm modal */}
      {confirmDelete && (
        <Modal onClose={() => setConfirmDelete(null)}>
          <div style={{ fontWeight: 600, marginBottom: 8, color: 'var(--text-primary)' }}>
            {confirmDelete.permanent ? 'Permanently delete?' : 'Delete notification?'}
          </div>
          <div style={{ fontSize: '0.82rem', color: 'var(--text-secondary)', marginBottom: 20 }}>
            {confirmDelete.permanent
              ? 'This cannot be undone. The notification will be removed from the database.'
              : 'The notification will be soft-deleted and hidden from the inbox.'}
          </div>
          <div style={{ display: 'flex', gap: 10, justifyContent: 'flex-end' }}>
            <button onClick={() => setConfirmDelete(null)} style={btnStyle('var(--border-default)', 'var(--text-secondary)')}>
              Cancel
            </button>
            <button onClick={confirmDoDelete} style={btnStyle('var(--error)', 'var(--error)', true)}>
              {confirmDelete.permanent ? 'Delete Forever' : 'Delete'}
            </button>
          </div>
        </Modal>
      )}

      {/* Bulk confirm modal */}
      {confirmBulk && (
        <Modal onClose={() => setConfirmBulk(null)}>
          <div style={{ fontWeight: 600, marginBottom: 8, color: 'var(--text-primary)' }}>
            {confirmBulk === 'archive-all' ? 'Archive all messages?' : 'Delete all messages?'}
          </div>
          <div style={{ fontSize: '0.82rem', color: 'var(--text-secondary)', marginBottom: 20 }}>
            {confirmBulk === 'archive-all'
              ? `All active inbox items for user "${userIdFilter}" will be archived.`
              : `All inbox items for user "${userIdFilter}" will be soft-deleted.`}
          </div>
          <div style={{ display: 'flex', gap: 10, justifyContent: 'flex-end' }}>
            <button onClick={() => setConfirmBulk(null)} style={btnStyle('var(--border-default)', 'var(--text-secondary)')}>
              Cancel
            </button>
            <button
              onClick={() => doBulk(confirmBulk === 'archive-all' ? 'archive-all' : 'delete-all')}
              style={btnStyle('var(--error)', 'var(--error)', true)}
            >
              Confirm
            </button>
          </div>
        </Modal>
      )}
    </div>
  );
}

// ── sub-components ────────────────────────────────────────────────────────────

function MetaField({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <div>
      <div style={{ color: 'var(--text-tertiary)', fontSize: '0.68rem', marginBottom: 2 }}>{label}</div>
      <div style={{ color: 'var(--text-secondary)', fontWeight: 500 }}>{value}</div>
    </div>
  );
}

function Modal({ children, onClose }: { children: React.ReactNode; onClose: () => void }) {
  return (
    <div
      style={{
        position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.4)',
        display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 1000,
      }}
      onClick={onClose}
    >
      <div
        style={{
          background: 'var(--bg-surface)', borderRadius: 'var(--radius-lg)',
          padding: 24, width: 360, boxShadow: 'var(--shadow-xl)',
          border: '1px solid var(--border-default)',
        }}
        onClick={(e) => e.stopPropagation()}
      >
        {children}
      </div>
    </div>
  );
}

function btnStyle(borderColor: string, textColor: string, solid = false): React.CSSProperties {
  return {
    padding: '7px 14px', borderRadius: 'var(--radius-md)',
    border: `1px solid ${borderColor}`,
    background: solid ? `${borderColor}15` : 'transparent',
    color: textColor, fontSize: '0.8rem', cursor: 'pointer',
    width: '100%', textAlign: 'left',
  };
}
