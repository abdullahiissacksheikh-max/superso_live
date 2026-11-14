import { type ButtonHTMLAttributes, type ReactNode } from 'react';

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  children: ReactNode;
  variant?: 'primary' | 'secondary' | 'ghost' | 'danger';
  size?: 'sm' | 'md' | 'lg';
  isLoading?: boolean;
  fullWidth?: boolean;
}

export default function Button({
  children,
  variant = 'primary',
  size = 'md',
  isLoading = false,
  fullWidth = false,
  disabled,
  style,
  ...props
}: ButtonProps) {
  const isDisabled = disabled || isLoading;

  const heightMap = { sm: 32, md: 38, lg: 42 };
  const paddingMap = { sm: '0 12px', md: '0 16px', lg: '0 20px' };

  const getVariantStyle = () => {
    switch (variant) {
      case 'primary':
        return {
          border: '1px solid transparent',
          backgroundColor: 'var(--accent-primary)',
          color: 'var(--text-on-accent)',
          boxShadow: 'var(--shadow-xs)',
        };
      case 'secondary':
        return {
          border: '1px solid var(--border-subtle)',
          backgroundColor: 'var(--bg-surface)',
          color: 'var(--text-primary)',
          boxShadow: 'var(--shadow-xs)',
        };
      case 'danger':
        return {
          border: '1px solid var(--status-danger-border)',
          backgroundColor: 'var(--status-danger-bg)',
          color: 'var(--status-danger-fg)',
        };
      case 'ghost':
      default:
        return {
          border: '1px solid var(--border-subtle)',
          backgroundColor: 'transparent',
          color: 'var(--text-secondary)',
        };
    }
  };

  const baseVariant = getVariantStyle();

  return (
    <button
      {...props}
      disabled={isDisabled}
      style={{
        display: 'inline-flex',
        alignItems: 'center',
        justifyContent: 'center',
        gap: 8,
        height: heightMap[size],
        padding: paddingMap[size],
        fontSize: size === 'sm' ? 'var(--text-xs)' : 'var(--text-sm)',
        fontWeight: 'var(--font-medium)',
        letterSpacing: '-0.01em',
        borderRadius: 'var(--radius-md)',
        width: fullWidth ? '100%' : undefined,
        cursor: isDisabled ? 'not-allowed' : 'pointer',
        opacity: isDisabled ? 0.55 : 1,
        transition:
          'background-color var(--transition-fast), color var(--transition-fast), border-color var(--transition-fast), box-shadow var(--transition-fast)',
        whiteSpace: 'nowrap',
        ...baseVariant,
        ...style,
      }}
      onMouseEnter={(e) => {
        if (!isDisabled) {
          if (variant === 'primary') {
            e.currentTarget.style.backgroundColor = 'var(--accent-primary-hover)';
          } else if (variant === 'secondary') {
            e.currentTarget.style.backgroundColor = 'var(--bg-raised)';
            e.currentTarget.style.borderColor = 'var(--border-strong)';
          } else if (variant === 'danger') {
            e.currentTarget.style.borderColor = 'var(--status-danger-fg)';
          } else {
            e.currentTarget.style.backgroundColor = 'var(--bg-raised)';
            e.currentTarget.style.color = 'var(--text-primary)';
          }
        }
        props.onMouseEnter?.(e);
      }}
      onMouseLeave={(e) => {
        if (!isDisabled) {
          e.currentTarget.style.backgroundColor = String(style?.backgroundColor ?? baseVariant.backgroundColor);
          e.currentTarget.style.color = String(style?.color ?? baseVariant.color);
          if (baseVariant.border) {
            e.currentTarget.style.border = String(style?.border ?? baseVariant.border);
          }
        }
        props.onMouseLeave?.(e);
      }}
    >
      {isLoading ? <Spinner /> : children}
    </button>
  );
}

function Spinner() {
  return (
    <svg
      width="14"
      height="14"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.5"
      style={{ animation: 'ss-spin 0.7s linear infinite' }}
    >
      <path d="M12 2a10 10 0 0 1 10 10" strokeLinecap="round" />
    </svg>
  );
}
