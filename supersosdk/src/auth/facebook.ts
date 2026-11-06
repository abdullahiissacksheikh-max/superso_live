import { HttpClient } from '../client/index.js';
import { IOAuthModule } from './interfaces.js';

/**
 * FacebookModule implements §8 Facebook OAuth from docs/auth.md. Exposed at
 * `superso.auth.facebook`.
 *
 * `GET /auth/facebook` requires the `x-api-key` header, which a plain
 * browser navigation cannot attach. Per the docs' recommended pattern,
 * proxy this redirect through your own backend rather than navigating the
 * browser to `signIn()`'s URL directly from client-side JavaScript.
 */
export class FacebookModule implements IOAuthModule {
  constructor(private readonly client: HttpClient) {}

  /** Resolves the URL that starts the Facebook OAuth login flow. */
  signIn(): string {
    return this.client.resolveUrl('/auth/facebook');
  }
}
