import { forwardRef, type InputHTMLAttributes } from 'react';

interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  label: string;
  error?: string;
}

const Input = forwardRef<HTMLInputElement, InputProps>(
  ({ label, error, id, ...props }, ref) => {
    const inputId = id ?? label.toLowerCase().replace(/\s+/g, '-');

    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
        <label
          htmlFor={inputId}
          style={{
            fontSize: 'var(--text-sm)',
            fontWeight: 'var(--font-medium)',
            color: 'var(--text-secondary)',
            letterSpacing: '-0.01em',
          }}
        >
          {label}
        </label>
        <input
          ref={ref}
          id={inputId}
          {...props}
          style={{
            width: '100%',
            height: 40,
            padding: '0 12px',
            fontSize: 'var(--text-sm)',
            fontWeight: 'var(--font-regular)',
            color: 'var(--text-primary)',
            backgroundColor: 'var(--bg-secondary)',
            border: `1px solid ${error ? 'var(--error)' : 'var(--border-default)'}`,
            borderRadius: 'var(--radius-md)',
            outline: 'none',
            transition: 'border-color var(--transition-fast), box-shadow var(--transition-fast)',
            ...props.style,
          }}
          onFocus={(e) => {
            e.currentTarget.style.borderColor = error ? 'var(--error)' : 'var(--border-strong)';
            e.currentTarget.style.boxShadow = error
              ? '0 0 0 3px rgba(220, 38, 38, 0.08)'
              : '0 0 0 3px var(--accent-subtle)';
            props.onFocus?.(e);
          }}
          onBlur={(e) => {
            e.currentTarget.style.borderColor = error ? 'var(--error)' : 'var(--border-default)';
            e.currentTarget.style.boxShadow = 'none';
            props.onBlur?.(e);
          }}
        />
        {error && (
          <span style={{
            fontSize: 'var(--text-xs)',
            color: 'var(--error)',
            letterSpacing: '-0.01em',
          }}>
            {error}
          </span>
        )}
      </div>
    );
  },
);

Input.displayName = 'Input';

export default Input;
