import { forwardRef, type InputHTMLAttributes } from 'react';

interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  label: string;
  error?: string;
  hint?: string;
}

const Input = forwardRef<HTMLInputElement, InputProps>(
  ({ label, error, hint, id, ...props }, ref) => {
    const inputId = id ?? label.toLowerCase().replace(/\s+/g, '-');

    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
        <label
          htmlFor={inputId}
          style={{
            fontSize: 'var(--text-sm)',
            fontWeight: 'var(--font-medium)',
            color: 'var(--text-primary)',
            letterSpacing: '-0.01em',
          }}
        >
          {label}
        </label>
        <input
          ref={ref}
          id={inputId}
          aria-invalid={Boolean(error) || undefined}
          {...props}
          style={{
            width: '100%',
            height: 38,
            padding: '0 12px',
            fontSize: 'var(--text-sm)',
            fontWeight: 'var(--font-regular)',
            color: 'var(--text-primary)',
            backgroundColor: 'var(--bg-input)',
            border: `1px solid ${error ? 'var(--status-danger-fg)' : 'var(--border-control)'}`,
            borderRadius: 'var(--radius-md)',
            outline: 'none',
            transition: 'border-color var(--transition-fast), box-shadow var(--transition-fast)',
            ...props.style,
          }}
          onFocus={(e) => {
            e.currentTarget.style.borderColor = error ? 'var(--status-danger-fg)' : 'var(--border-focus)';
            e.currentTarget.style.boxShadow = error
              ? '0 0 0 3px var(--status-danger-bg)'
              : '0 0 0 3px var(--accent-subtle)';
            props.onFocus?.(e);
          }}
          onBlur={(e) => {
            e.currentTarget.style.borderColor = error ? 'var(--status-danger-fg)' : 'var(--border-control)';
            e.currentTarget.style.boxShadow = 'none';
            props.onBlur?.(e);
          }}
        />
        {hint && !error && (
          <span
            style={{
              fontSize: 'var(--text-xs)',
              color: 'var(--text-muted)',
              lineHeight: 1.4,
            }}
          >
            {hint}
          </span>
        )}
        {error && (
          <span
            role="alert"
            style={{
              fontSize: 'var(--text-xs)',
              color: 'var(--status-danger-fg)',
              fontWeight: 'var(--font-medium)',
              letterSpacing: '-0.01em',
            }}
          >
            {error}
          </span>
        )}
      </div>
    );
  },
);

Input.displayName = 'Input';

export default Input;
