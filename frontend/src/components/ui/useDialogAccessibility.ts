import { useEffect, useRef, type RefObject } from 'react';

const FOCUSABLE_SELECTOR = [
  'input:not([type="hidden"]):not([type="file"]):not(:disabled)',
  'select:not(:disabled)',
  'textarea:not(:disabled)',
  'button:not(:disabled)',
  'a[href]',
  '[tabindex]:not([tabindex="-1"])',
].join(', ');

const EDITABLE_CONTROL_SELECTOR = [
  'input:not([type="hidden"]):not([type="file"]):not([readonly]):not(:disabled)',
  'select:not(:disabled)',
  'textarea:not([readonly]):not(:disabled)',
].join(', ');

function isElementVisible(el: HTMLElement): boolean {
  if (el.style.display === 'none' || el.style.visibility === 'hidden') return false;
  if (el.getAttribute('aria-hidden') === 'true') return false;
  return true;
}

export function getFocusableElements(container: HTMLElement): HTMLElement[] {
  return Array.from(container.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR)).filter(isElementVisible);
}

interface UseDialogAccessibilityOptions {
  isOpen: boolean;
  onClose?: () => void;
  isDismissDisabled?: boolean;
  preferCancelFocus?: boolean;
}

export function useDialogAccessibility<T extends HTMLElement = HTMLDivElement>({
  isOpen,
  onClose,
  isDismissDisabled = false,
  preferCancelFocus = false,
}: UseDialogAccessibilityOptions): RefObject<T | null> {
  const dialogRef = useRef<T | null>(null);
  const onCloseRef = useRef(onClose);
  const isDismissDisabledRef = useRef(isDismissDisabled);
  const previousActiveRef = useRef<HTMLElement | null>(null);
  const wasOpenRef = useRef(false);

  if (isOpen && !wasOpenRef.current) {
    wasOpenRef.current = true;
    if (typeof document !== 'undefined' && document.activeElement instanceof HTMLElement) {
      previousActiveRef.current = document.activeElement;
    }
  } else if (!isOpen && wasOpenRef.current) {
    wasOpenRef.current = false;
  }

  useEffect(() => {
    onCloseRef.current = onClose;
    isDismissDisabledRef.current = isDismissDisabled;
  }, [onClose, isDismissDisabled]);

  useEffect(() => {
    if (!isOpen) return;

    const dialogEl = dialogRef.current;
    if (
      (!previousActiveRef.current || (dialogEl && dialogEl.contains(previousActiveRef.current))) &&
      typeof document !== 'undefined' &&
      document.activeElement instanceof HTMLElement &&
      (!dialogEl || !dialogEl.contains(document.activeElement))
    ) {
      previousActiveRef.current = document.activeElement;
    }
    const previousActive = previousActiveRef.current;

    if (typeof document !== 'undefined') {
      document.body.style.overflow = 'hidden';
    }

    if (dialogEl) {
      const explicitTarget = dialogEl.querySelector<HTMLElement>('[data-initial-focus="true"]:not(:disabled)');
      const editableTarget = !preferCancelFocus
        ? Array.from(dialogEl.querySelectorAll<HTMLElement>(EDITABLE_CONTROL_SELECTOR)).find(isElementVisible)
        : undefined;
      const focusables = getFocusableElements(dialogEl);
      const initialTarget = explicitTarget ?? editableTarget ?? focusables[0] ?? dialogEl;
      initialTarget.focus();
    }

    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        if (!isDismissDisabledRef.current && onCloseRef.current) {
          e.preventDefault();
          e.stopPropagation();
          onCloseRef.current();
        }
        return;
      }

      if (e.key === 'Tab' && dialogRef.current) {
        const focusables = getFocusableElements(dialogRef.current);
        if (focusables.length === 0) {
          e.preventDefault();
          dialogRef.current.focus();
          return;
        }

        const first = focusables[0];
        const last = focusables[focusables.length - 1];
        const active = document.activeElement as HTMLElement | null;

        if (e.shiftKey) {
          if (!active || active === first || !dialogRef.current.contains(active)) {
            e.preventDefault();
            last.focus();
          }
        } else {
          if (!active || active === last || !dialogRef.current.contains(active)) {
            e.preventDefault();
            first.focus();
          }
        }
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => {
      window.removeEventListener('keydown', handleKeyDown);
      if (typeof document !== 'undefined') {
        document.body.style.overflow = '';
        if (
          previousActive &&
          previousActive !== document.body &&
          typeof previousActive.focus === 'function' &&
          document.body.contains(previousActive)
        ) {
          previousActive.focus();
        }
      }
    };
  }, [isOpen, preferCancelFocus]);

  return dialogRef;
}
