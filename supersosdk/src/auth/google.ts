import { HttpClient } from '../client/index.js';
import { IOAuthModule } from './interfaces.js';

/**
 * GoogleModule implements §7 Google OAuth from docs/auth.md. Exposed at
 * `superso.auth.google`.
 *
 * `GET /auth/google` requires the `x-api-key` header, which a plain browser
 * navigation cannot attach. Per the docs' recommended pattern, proxy this
 * redirect through your own backend rather than navigating the browser to
 * `signIn()`'s URL directly from client-side JavaScript.
 */
export class GoogleModule implements IOAuthModule {
  constructor(private readonly client: HttpClient) {}

  /** Resolves the URL that starts the Google OAuth consent flow. */
  signIn(): string {
    return this.client.resolveUrl('/auth/google');
  }
}
