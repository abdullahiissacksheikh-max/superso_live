import assert from 'node:assert/strict';
import { test } from 'node:test';
import { act, useState } from 'react';
import { createRoot } from 'react-dom/client';
import { MemoryRouter, Routes, Route } from 'react-router-dom';
import { ThemeProvider } from '../../src/theme/ThemeContext';
import { AuthProvider } from '../../src/store/authStore';
import ProjectLayout from '../../src/pages/projects/ProjectLayout';
import { projectService } from '../../src/services/project.service';
import { authService } from '../../src/services/auth.service';
import Modal from '../../src/components/ui/Modal';
import CreateProjectModal from '../../src/components/projects/CreateProjectModal';
import DeleteApiKeyModal from '../../src/components/api-keys/DeleteApiKeyModal';
import RotateApiKeyModal from '../../src/components/api-keys/RotateApiKeyModal';
import type { Project } from '../../src/types/project.types';
import type { APIKey } from '../../src/types/api-key.types';

const mockProject: Project = {
  id: 'proj-a11y-1',
  name: 'Alpha Production',
  slug: 'alpha-production',
  description: 'Accessibility test project',
  environment: 'production',
  status: 'active',
  created_by: 'admin-1',
  created_by_name: 'Owner',
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
};

const mockApiKey: APIKey = {
  id: 'key-1',
  project_id: 'proj-a11y-1',
  name: 'prod_backend_key',
  description: 'Backend key',
  created_by: 'admin-1',
  created_by_name: 'Owner',
  key_prefix: 'sp_live_',
  permissions: ['read', 'write'],
  allowed_domains: [],
  allowed_ips: [],
  last_used_at: null,
  expires_at: null,
  is_active: true,
  is_expired: false,
  status: 'active',
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
};

function setViewportWidth(width: number) {
  Object.defineProperty(window, 'innerWidth', { value: width, configurable: true, writable: true });
  window.matchMedia = (query: string) => ({
    matches: query.includes('max-width: 900px') ? width <= 900 : false,
    media: query,
    onchange: null,
    addEventListener: () => {},
    removeEventListener: () => {},
    addListener: () => {},
    removeListener: () => {},
    dispatchEvent: () => false,
  });
}

async function flush() {
  await act(async () => {
    await new Promise((r) => setTimeout(r, 20));
  });
}

async function mount(node: React.ReactNode) {
  const el = document.createElement('div');
  document.body.appendChild(el);
  const root = createRoot(el);
  await act(async () => {
    root.render(node);
  });
  await flush();
  return {
    el,
    unmount: async () => {
      await act(async () => root.unmount());
      el.remove();
    },
  };
}

function pressKey(target: EventTarget, key: string, shiftKey = false) {
  const ev = new window.KeyboardEvent('keydown', {
    key,
    shiftKey,
    bubbles: true,
    cancelable: true,
  });
  target.dispatchEvent(ev);
  return ev;
}

test('Mobile ProjectLayout (<= 900px): closed drawer prevents keyboard focus, aria-expanded tracks state, Escape dismisses & restores focus', async () => {
  setViewportWidth(390);
  const origGetById = projectService.getById;
  const origMe = authService.session;
  projectService.getById = async () => mockProject;
  authService.session = async () => ({
    id: 'admin-1',
    full_name: 'Owner',
    username: 'owner',
    email: 'owner@example.com',
    phone: '+15550000',
    role: 'super_admin',
    status: 'active',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
  });

  try {
    const { el, unmount } = await mount(
      <ThemeProvider>
        <AuthProvider>
          <MemoryRouter initialEntries={[`/dashboard/projects/${mockProject.id}/overview`]}>
            <Routes>
              <Route path="/dashboard/projects/:id" element={<ProjectLayout />}>
                <Route path="overview" element={<div data-testid="overview-page">Overview Content</div>} />
              </Route>
            </Routes>
          </MemoryRouter>
        </AuthProvider>
      </ThemeProvider>,
    );

    const trigger = el.querySelector('.ss-mobile-nav-btn') as HTMLButtonElement | null;
    const sidebar = el.querySelector('#ss-project-sidebar') as HTMLElement | null;
    assert.ok(trigger, 'mobile navigation trigger button exists');
    assert.ok(sidebar, 'project sidebar with id ss-project-sidebar exists');

    // 1. Closed state on mobile
    assert.equal(trigger.getAttribute('aria-expanded'), 'false', 'aria-expanded is false when closed');
    assert.equal(trigger.getAttribute('aria-controls'), 'ss-project-sidebar', 'aria-controls points to sidebar');
    assert.equal(sidebar.getAttribute('aria-hidden'), 'true', 'closed mobile sidebar has aria-hidden="true"');
    assert.equal(sidebar.getAttribute('data-open'), 'false', 'closed mobile sidebar has data-open="false"');
    assert.ok(sidebar.hasAttribute('inert'), 'closed mobile sidebar has inert attribute');

    const closedButtons = Array.from(sidebar.querySelectorAll<HTMLButtonElement>('button'));
    assert.ok(closedButtons.length > 0, 'sidebar contains navigation buttons');
    for (const btn of closedButtons) {
      assert.equal(btn.tabIndex, -1, 'every sidebar button has tabIndex=-1 when closed on mobile');
    }

    // 2. Open drawer via trigger
    trigger.focus();
    assert.equal(document.activeElement, trigger);
    await act(async () => {
      trigger.click();
    });
    await flush();

    assert.equal(trigger.getAttribute('aria-expanded'), 'true', 'aria-expanded becomes true when open');
    assert.equal(sidebar.getAttribute('aria-hidden'), null, 'open mobile sidebar removes aria-hidden');
    assert.equal(sidebar.getAttribute('data-open'), 'true', 'open mobile sidebar has data-open="true"');
    assert.equal(sidebar.hasAttribute('inert'), false, 'open mobile sidebar removes inert');

    const openButtons = Array.from(sidebar.querySelectorAll<HTMLButtonElement>('button:not([disabled])'));
    for (const btn of openButtons) {
      assert.equal(btn.tabIndex, 0, 'enabled sidebar buttons are keyboard focusable when open');
    }
    assert.ok(sidebar.contains(document.activeElement), 'opening mobile drawer moves initial focus inside sidebar');

    // 3. Focus containment (Tab / Shift+Tab wrap inside open drawer)
    const firstBtn = openButtons[0];
    const lastBtn = openButtons[openButtons.length - 1];
    lastBtn.focus();
    assert.equal(document.activeElement, lastBtn);
    await act(async () => {
      pressKey(document, 'Tab', false);
    });
    assert.equal(document.activeElement, firstBtn, 'Tab from last sidebar button wraps to first sidebar button');

    await act(async () => {
      pressKey(document, 'Tab', true);
    });
    assert.equal(document.activeElement, lastBtn, 'Shift+Tab from first sidebar button wraps to last sidebar button');

    // 4. Escape dismissal + focus restoration to trigger
    await act(async () => {
      pressKey(document, 'Escape', false);
    });
    await flush();

    assert.equal(trigger.getAttribute('aria-expanded'), 'false', 'Escape closes drawer and resets aria-expanded');
    assert.equal(sidebar.getAttribute('aria-hidden'), 'true', 'Escape restores aria-hidden="true" on sidebar');
    assert.equal(document.activeElement, trigger, 'Escape restores focus to mobile navigation trigger button');

    await unmount();
  } finally {
    projectService.getById = origGetById;
    authService.session = origMe;
  }
});

test('Desktop ProjectLayout (> 900px): sidebar remains accessible and focusable', async () => {
  setViewportWidth(1440);
  const origGetById = projectService.getById;
  const origMe = authService.session;
  projectService.getById = async () => mockProject;
  authService.session = async () => ({
    id: 'admin-1',
    full_name: 'Owner',
    username: 'owner',
    email: 'owner@example.com',
    phone: '+15550000',
    role: 'super_admin',
    status: 'active',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
  });

  try {
    const { el, unmount } = await mount(
      <ThemeProvider>
        <AuthProvider>
          <MemoryRouter initialEntries={[`/dashboard/projects/${mockProject.id}/overview`]}>
            <Routes>
              <Route path="/dashboard/projects/:id" element={<ProjectLayout />}>
                <Route path="overview" element={<div>Overview Content</div>} />
              </Route>
            </Routes>
          </MemoryRouter>
        </AuthProvider>
      </ThemeProvider>,
    );

    const sidebar = el.querySelector('#ss-project-sidebar') as HTMLElement;
    assert.equal(sidebar.getAttribute('aria-hidden'), null, 'desktop sidebar is not aria-hidden');
    assert.equal(sidebar.hasAttribute('inert'), false, 'desktop sidebar is not inert');
    const enabledButtons = Array.from(sidebar.querySelectorAll<HTMLButtonElement>('button:not([disabled])'));
    assert.ok(enabledButtons.length > 0);
    for (const btn of enabledButtons) {
      assert.equal(btn.tabIndex, 0, 'desktop sidebar buttons have tabIndex=0');
    }

    await unmount();
  } finally {
    projectService.getById = origGetById;
    authService.session = origMe;
  }
});

test('Shared Modal (destructive confirmation): initial focus on Cancel, focus trap, Escape dismissal, scroll-lock & focus restoration', async () => {
  function Harness() {
    const [open, setOpen] = useState(false);
    return (
      <div>
        <button data-testid="open-modal" onClick={() => setOpen(true)}>Delete project</button>
        <button data-testid="outside-btn">Outside action</button>
        <Modal
          isOpen={open}
          onClose={() => setOpen(false)}
          onConfirm={() => setOpen(false)}
          title="Delete project permanently?"
          message="This action cannot be undone."
          confirmLabel="Delete"
          cancelLabel="Cancel"
          variant="danger"
        />
      </div>
    );
  }

  const { el, unmount } = await mount(<Harness />);
  const trigger = el.querySelector('[data-testid="open-modal"]') as HTMLButtonElement;
  trigger.focus();
  assert.equal(document.activeElement, trigger);

  await act(async () => {
    trigger.click();
  });
  await flush();

  const dialog = el.querySelector('[role="dialog"]') as HTMLElement | null;
  assert.ok(dialog, 'modal renders with role="dialog"');
  assert.equal(dialog.getAttribute('aria-modal'), 'true');
  assert.ok(dialog.getAttribute('aria-labelledby'), 'modal has aria-labelledby');
  assert.ok(dialog.getAttribute('aria-describedby'), 'modal has aria-describedby');
  assert.equal(document.body.style.overflow, 'hidden', 'body scroll is locked while modal is open');

  const buttons = Array.from(dialog.querySelectorAll<HTMLButtonElement>('button:not([disabled])'));
  assert.equal(buttons.length, 2);
  const [cancelBtn, confirmBtn] = buttons;
  assert.equal(document.activeElement, cancelBtn, 'initial focus lands on Cancel button in confirmation dialog');

  // Tab forward from confirmBtn wraps to cancelBtn
  confirmBtn.focus();
  await act(async () => {
    pressKey(document, 'Tab', false);
  });
  assert.equal(document.activeElement, cancelBtn, 'Tab at end of modal wraps to first focusable control');

  // Shift+Tab backward from cancelBtn wraps to confirmBtn
  await act(async () => {
    pressKey(document, 'Tab', true);
  });
  assert.equal(document.activeElement, confirmBtn, 'Shift+Tab at start of modal wraps to last focusable control');

  // Escape dismisses modal and restores focus to trigger
  await act(async () => {
    pressKey(document, 'Escape', false);
  });
  await flush();

  assert.equal(el.querySelector('[role="dialog"]'), null, 'Escape closes modal');
  assert.equal(document.body.style.overflow, '', 'body scroll lock is restored on close');
  assert.equal(document.activeElement, trigger, 'focus is restored to trigger button after dismissal');

  await unmount();
});

test('Form Modal (CreateProjectModal) & Custom Destructive Modals (DeleteApiKeyModal, RotateApiKeyModal): initial focus, focus containment & focus restoration', async () => {
  function FormHarness() {
    const [mode, setMode] = useState<'none' | 'create' | 'delete-key' | 'rotate-key'>('none');
    return (
      <div>
        <button data-testid="btn-create" onClick={() => setMode('create')}>New Project</button>
        <button data-testid="btn-delete-key" onClick={() => setMode('delete-key')}>Delete Key</button>
        <button data-testid="btn-rotate-key" onClick={() => setMode('rotate-key')}>Rotate Key</button>
        <CreateProjectModal
          isOpen={mode === 'create'}
          onClose={() => setMode('none')}
          onCreate={async () => setMode('none')}
        />
        <DeleteApiKeyModal
          apiKey={mode === 'delete-key' ? mockApiKey : null}
          isOpen={mode === 'delete-key'}
          isSubmitting={false}
          onClose={() => setMode('none')}
          onDelete={async () => setMode('none')}
        />
        <RotateApiKeyModal
          apiKey={mode === 'rotate-key' ? mockApiKey : null}
          isOpen={mode === 'rotate-key'}
          isSubmitting={false}
          onClose={() => setMode('none')}
          onRotate={async () => 'sp_live_FAKE'}
        />
      </div>
    );
  }

  const { el, unmount } = await mount(<FormHarness />);

  // 1. CreateProjectModal (form dialog -> focuses first input)
  const createTrigger = el.querySelector('[data-testid="btn-create"]') as HTMLButtonElement;
  createTrigger.focus();
  await act(async () => {
    createTrigger.click();
  });
  await flush();

  const createDialog = el.querySelector('[role="dialog"]') as HTMLElement;
  assert.ok(createDialog, 'CreateProjectModal has role="dialog"');
  const firstInput = createDialog.querySelector('input') as HTMLInputElement;
  assert.ok(document.activeElement === firstInput, 'CreateProjectModal focuses first editable input on open');

  await act(async () => {
    pressKey(document, 'Escape', false);
  });
  await flush();
  assert.ok(document.activeElement === createTrigger, 'CreateProjectModal restores focus to trigger on Escape');

  // 2. DeleteApiKeyModal (destructive confirmation with confirmation input -> focuses DELETE input, traps Tab between input and Cancel button)
  const deleteTrigger = el.querySelector('[data-testid="btn-delete-key"]') as HTMLButtonElement;
  deleteTrigger.focus();
  await act(async () => {
    deleteTrigger.click();
  });
  await flush();

  const deleteDialog = el.querySelector('[role="dialog"]') as HTMLElement;
  assert.ok(deleteDialog, 'DeleteApiKeyModal has role="dialog"');
  const deleteInput = deleteDialog.querySelector('input') as HTMLInputElement;
  const deleteCancelBtn = deleteDialog.querySelector('button:not([disabled])') as HTMLButtonElement;
  assert.ok(document.activeElement === deleteInput, 'DeleteApiKeyModal focuses confirmation input on open');

  // Verify focus trap inside DeleteApiKeyModal
  deleteCancelBtn.focus();
  await act(async () => {
    pressKey(document, 'Tab', false);
  });
  assert.ok(document.activeElement === deleteInput, 'DeleteApiKeyModal traps Tab focus back to first control');

  await act(async () => {
    pressKey(document, 'Escape', false);
  });
  await flush();
  assert.ok(document.activeElement === deleteTrigger, 'DeleteApiKeyModal restores focus to trigger on Escape');

  // 3. RotateApiKeyModal (confirmation -> focuses Cancel button)
  const rotateTrigger = el.querySelector('[data-testid="btn-rotate-key"]') as HTMLButtonElement;
  rotateTrigger.focus();
  await act(async () => {
    rotateTrigger.click();
  });
  await flush();

  const rotateDialog = el.querySelector('[role="dialog"]') as HTMLElement;
  assert.ok(rotateDialog, 'RotateApiKeyModal has role="dialog"');
  const rotateButtons = Array.from(rotateDialog.querySelectorAll<HTMLButtonElement>('button:not([disabled])'));
  assert.ok(document.activeElement === rotateButtons[0], 'RotateApiKeyModal focuses Cancel button on open');

  await act(async () => {
    pressKey(document, 'Escape', false);
  });
  await flush();
  assert.ok(document.activeElement === rotateTrigger, 'RotateApiKeyModal restores focus to trigger on Escape');

  await unmount();
});
