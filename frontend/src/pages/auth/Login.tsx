import { useEffect, useState, type ChangeEvent, type FormEvent } from 'react';
import { useNavigate } from 'react-router-dom';
import axios from 'axios';
import Input from '../../components/ui/Input';
import LoginPresentation from '../../components/website/LoginPresentation';
import { defaultWebsiteSettings } from '../../services/websiteSettings';
import Button from '../../components/ui/Button';
import { usePublishedWebsite } from '../../components/website/PublishedWebsite';
import { authService } from '../../services/auth.service';
import { useAuth } from '../../store/authStore';
import type { LoginPayload, ValidationError } from '../../types/admin.types';

type FieldErrors = Partial<Record<keyof LoginPayload, string>>;

const INITIAL: LoginPayload = { email: '', password: '' };

export default function Login() {
  const navigate = useNavigate();
  const { login } = useAuth();

  const [form, setForm] = useState<LoginPayload>(INITIAL);
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});
  const [serverError, setServerError] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [showPassword, setShowPassword] = useState(false);

  const published = usePublishedWebsite();

  useEffect(() => {
    const previousTitle = document.title;
    document.title = `${defaultWebsiteSettings.name} · Developer Login`;
    return () => { document.title = previousTitle; };
  }, []);

  const handleChange = (e: ChangeEvent<HTMLInputElement>) => {
    const { name, value } = e.target;
    setForm(prev => ({ ...prev, [name]: value }));
    if (fieldErrors[name as keyof LoginPayload]) {
      setFieldErrors(prev => ({ ...prev, [name]: undefined }));
    }
    setServerError('');
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setIsLoading(true);
    setFieldErrors({});
    setServerError('');

    try {
      const result = await authService.login(form);
      login(result.token, result.admin);
      navigate(result.admin.must_change_password ? '/dashboard/change-password' : result.admin.role === 'super_admin' ? '/admin' : '/dashboard', { replace: true });
    } catch (err) {
      if (axios.isAxiosError(err) && err.response?.data?.errors && Array.isArray(err.response.data.errors)) {
        const mapped: FieldErrors = {};
        (err.response.data.errors as ValidationError[]).forEach(e => { mapped[e.field as keyof LoginPayload] = e.message; });
        setFieldErrors(mapped);
      } else {
        setServerError(err instanceof Error ? err.message : 'Sign in failed. Please try again.');
      }
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <LoginPresentation settings={published.settings} assets={published.assets}>
      {/* Server error */}
      {serverError && (
        <div role="alert" style={{
          padding: '10px 14px',
          borderRadius: 'var(--radius-md)',
          backgroundColor: 'var(--error-bg)',
          border: '1px solid var(--error)',
          marginBottom: 20,
          boxShadow: 'var(--shadow-xs)',
        }}>
          <p style={{ margin: 0, fontSize: 'var(--text-sm)', color: 'var(--error)', letterSpacing: '-0.01em' }}>
            {serverError}
          </p>
        </div>
      )}

      {/* Form */}
      <form onSubmit={handleSubmit} noValidate className="website-login__form">
        <Input
          label="Email"
          name="email"
          type="email"
          placeholder="jane@example.com"
          autoComplete="email"
          value={form.email}
          onChange={handleChange}
          error={fieldErrors.email}
        />

        <div className="website-login__password">
          <Input
            label="Password"
            name="password"
            type={showPassword ? 'text' : 'password'}
            placeholder="Your password"
            autoComplete="current-password"
            value={form.password}
            onChange={handleChange}
            error={fieldErrors.password}
          />

          <button type="button" className="website-login__password-toggle" aria-label={showPassword ? 'Hide password' : 'Show password'} aria-pressed={showPassword}
            onClick={() => setShowPassword(value => !value)}>
            <svg aria-hidden="true" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round">
              <path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z" /><circle cx="12" cy="12" r="3" />{showPassword && <path d="m3 3 18 18" />}
            </svg>
          </button>
        </div>
        <div style={{ marginTop: 8 }}>
          <Button type="submit" fullWidth isLoading={isLoading}>
            Sign in
          </Button>
        </div>
      </form>
    </LoginPresentation>
  );
}
