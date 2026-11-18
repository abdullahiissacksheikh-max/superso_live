const assert = require('node:assert/strict');
const { chromium } = require(process.env.UI_TOOLS + '/playwright');

const ui = 'http://localhost:' + (process.env.WEBSITE_TEST_UI_PORT || '5176');
const apiOrigin = 'http://localhost:' + (process.env.WEBSITE_TEST_API_PORT || '18083');
const api = apiOrigin + '/api/v1';
const publicPath = '/website-settings/login';
const settingsPath = '/admin/website-settings';
const email = process.env.SUPERSO_TEST_OWNER_EMAIL;
const password = process.env.SUPERSO_TEST_OWNER_PASSWORD;
const testCloud = process.env.WEBSITE_TEST_CLOUDINARY === '1';

async function call(path, { method = 'GET', token, data } = {}) {
  const headers = token ? { Authorization: 'Bearer ' + token } : {};
  if (data && !(data instanceof FormData)) headers['Content-Type'] = 'application/json';
  const response = await fetch(api + path, {
    method, headers, body: data instanceof FormData ? data : data ? JSON.stringify(data) : undefined,
  });
  return { status: response.status, data: (await response.json()).data };
}

async function main() {
  assert.equal(process.env.WEBSITE_TEST_DISPOSABLE, '1');
  const ready = await fetch(apiOrigin + '/ready');
  assert.equal(ready.status, 200);
  assert.deepEqual(await ready.json(), { status: 'ok', database: 'ok' });
  const owner = await call('/admin/login', { method: 'POST', data: { email, password } });
  assert.equal(owner.status, 200);
  const token = owner.data.token;
  assert.equal((await call(settingsPath)).status, 401);
  const svg = new FormData();
  svg.append('file', new Blob(['<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>'], { type: 'image/png' }), 'fake.png');
  assert.equal((await call(settingsPath + '/assets', { method: 'POST', data: svg })).status, 401);
  assert.equal((await call(settingsPath + '/assets', { method: 'POST', data: svg, token })).status, 422);
  const developerEmail = 'website-developer@example.test';
  assert.equal((await call('/admin/developers', { method: 'POST', token, data: {
    email: developerEmail, username: 'websitedev', full_name: 'Website Developer', phone: '+254700000019',
    password, confirm_password: password,
  } })).status, 201);
  const developer = await call('/admin/login', { method: 'POST', data: { email: developerEmail, password } });
  assert.equal(developer.status, 200);
  assert.equal((await call(settingsPath, { token: developer.data.token })).status, 403);
  assert.equal((await call(settingsPath + '/assets', { method: 'POST', token: developer.data.token, data: svg })).status, 403);
  for (const [method, suffix] of [['PUT', ''], ['POST', '/publish'], ['POST', '/discard'], ['POST', '/restore']]) {
    const data = { revision: 1 };
    assert.equal((await call(settingsPath + suffix, { method, data })).status, 401);
    assert.equal((await call(settingsPath + suffix, { method, data, token: developer.data.token })).status, 403);
  }
  console.log('PASS anonymous/developer settings and asset authorization; disguised SVG rejected');

  const browser = await chromium.launch({ channel: 'chrome', headless: true });
  try {
    const admin = await browser.newPage({ viewport: { width: 1440, height: 1000 } });
    const guest = await browser.newPage({ viewport: { width: 390, height: 844 }, reducedMotion: 'reduce' });
    await admin.goto(ui + '/login');
    await admin.getByLabel('Email', { exact: true }).fill(email);
    await admin.getByLabel('Password', { exact: true }).fill(password);
    await admin.getByRole('button', { name: 'Sign in', exact: true }).click();
    await admin.waitForURL('**/admin');
    for (const width of [390, 768, 1440]) {
      await admin.setViewportSize({ width, height: 900 });
      await admin.getByRole('link', { name: 'Superso Live Admin', exact: true }).waitFor();
    }
    const loading = admin.waitForResponse(response => response.url() === api + settingsPath &&
      response.request().method() === 'GET' && response.status() === 200);
    await admin.getByRole('link', { name: 'Website Settings' }).click();
    const loaded = await loading;
    assert.match(loaded.headers()['content-type'], /application\/json/);
    assert.equal((await loaded.json()).data.draft.name, 'Superso Live');
    console.log('PASS Chrome Network GET ' + loaded.url() + ' 200 JSON from Go');
    await admin.getByRole('heading', { name: 'Website Settings', exact: true }).waitFor();
    await admin.getByLabel('Platform display name').fill('Orbit Developer Console');
    await admin.getByLabel('Welcome heading').fill('Build on Orbit');
    await admin.getByLabel('Supporting description', { exact: true }).fill('Your developer workspace.');
    await admin.getByLabel('Owner display name', { exact: true }).fill('Platform contact');
    await admin.getByLabel('Contact email', { exact: true }).fill('contact@example.test');
    await admin.getByLabel('Heading font', { exact: true }).selectOption('serif');
    await admin.getByLabel('Appearance', { exact: true }).selectOption('light');
    await admin.getByRole('combobox', { name: 'Login layout', exact: true }).selectOption('split');
    await admin.getByText('Build on Orbit', { exact: true }).waitFor();
    await admin.getByRole('button', { name: 'Save draft', exact: true }).click();
    await admin.getByText('Draft saved', { exact: false }).waitFor();
    await admin.reload();
    assert.equal(await admin.getByLabel('Welcome heading').inputValue(), 'Build on Orbit');
    console.log('PASS saved draft reload reads persisted PostgreSQL settings');
    await guest.goto(ui + '/login');
    await guest.getByRole('heading', { name: 'Welcome back', exact: true }).waitFor();
    assert.equal((await call(publicPath)).data.settings.heading, 'Welcome back');

    async function imageFile(color, format = 'png', mimeType = 'image/' + format) {
      const dataURL = await admin.evaluate(fill => {
        const canvas = document.createElement('canvas');
        canvas.width = canvas.height = 32;
        const ctx = canvas.getContext('2d');
        ctx.fillStyle = fill.color;
        ctx.fillRect(0, 0, 32, 32);
        return canvas.toDataURL('image/' + fill.format);
      }, { color, format });
      return { name: 'branding-test.' + format, mimeType, buffer: Buffer.from(dataURL.split(',')[1], 'base64') };
    }
    async function uploadImage(label, color) {
      const file = await imageFile(color);
      const uploaded = admin.waitForResponse(response =>
        response.request().method() === 'POST' && response.url().endsWith('/website-settings/assets'));
      await admin.getByLabel(label, { exact: true }).setInputFiles(file);
      return uploaded;
    }
    if (testCloud) {
      const original = await uploadImage('Upload Main logo', '#7864d9');
      assert.equal(original.status(), 201);
      await admin.getByLabel('Replace Main logo', { exact: true }).waitFor();
      const replacement = await uploadImage('Replace Main logo', '#252d50');
      assert.equal(replacement.status(), 201);
      assert.notEqual((await original.json()).data.id, (await replacement.json()).data.id);
      await admin.getByText('Image uploaded.', { exact: false }).waitFor();
      assert.deepEqual((await call(publicPath)).data.assets, {});
    } else {
      const missing = await uploadImage('Upload Main logo', '#7864d9');
      assert.equal(missing.status(), 503);
      assert.equal(missing.headers()['access-control-allow-origin'], ui);
      await admin.getByText('Website image storage is not configured.', { exact: true }).waitFor();
      console.log('PASS Chrome valid PNG receives readable 503 when the Cloudinary provider is unconfigured');

      const assetRoute = '**/admin/website-settings/assets';
      const fields = [
        ['Main logo', 'png', 'application/octet-stream'],
        ['Alternate logo', 'jpeg', 'image/jpeg'],
        ['Brand mark', 'webp', 'image/webp'],
        ['Background image', 'jpeg', 'application/octet-stream'],
      ];
      const fixture = await imageFile('#7864d9');
      let requests = 0;
      let failure;
      let pendingUpload;
      await admin.route(assetRoute, async route => {
        if (route.request().method() !== 'POST') return route.continue();
        requests++;
        await pendingUpload;
        if (failure === 'network') return route.abort('connectionreset');
        if (failure) return route.fulfill(failure);
        assert.match(route.request().headers()['content-type'], /^multipart\/form-data;.*boundary=/i);
        assert.ok(route.request().postDataBuffer()?.includes(Buffer.from('name="file"')));
        return route.fulfill({
          status: 201,
          json: { success: true, data: {
            id: 'mock-image-' + requests,
            url: 'https://res.cloudinary.com/website-test/image/upload/' + requests + '.png',
          } },
        });
      });
      await admin.route('https://res.cloudinary.com/website-test/**', route =>
        route.fulfill({ contentType: 'image/png', body: fixture.buffer }));
      for (const [label, format, mime] of fields) {
        await admin.getByLabel('Upload ' + label, { exact: true }).setInputFiles(await imageFile('#7864d9', format, mime));
        await admin.getByLabel('Replace ' + label, { exact: true }).waitFor();
        const row = admin.locator('.website-asset').filter({ has: admin.getByText(label, { exact: true }) });
        await row.locator('img').waitFor();
        assert.ok(await row.locator('img').evaluate(img => img.decode().then(() => img.naturalWidth > 0)));
      }
      assert.equal(requests, 4);
      const main = admin.getByLabel('Replace Main logo', { exact: true });
      await main.setInputFiles({ name: 'fake.png', mimeType: 'image/png', buffer: Buffer.from('<svg/>') });
      await admin.getByRole('alert').filter({ hasText: 'Choose a valid PNG, JPEG or WebP' }).waitFor();
      await main.setInputFiles({ ...fixture, buffer: Buffer.alloc(2 * 1024 * 1024 + 1) });
      await admin.getByRole('alert').filter({ hasText: 'Choose an image up to 2 MiB.' }).waitFor();
      assert.equal(requests, 4);
      for (const [result, message] of [
        [{ status: 413, contentType: 'text/html', body: 'Too large' }, 'The server rejected the upload size.'],
        [{ status: 403, json: { error: { message: 'Denied' } } }, 'authorized Super Admin session'],
        [{ status: 502, json: { error: { message: 'Image storage could not accept the upload.' } } }, 'Image storage could not accept'],
        [{ status: 504, body: 'Timeout' }, 'The image upload timed out.'],
        ['network', 'The browser did not receive a readable upload response.'],
      ]) {
        failure = result;
        await main.setInputFiles(fixture);
        await admin.getByRole('alert').filter({ hasText: message }).waitFor();
        const row = admin.locator('.website-asset').filter({ has: admin.getByText('Main logo', { exact: true }) });
        assert.match(await row.locator('img').getAttribute('src'), /\/1\.png$/);
      }
      failure = undefined;
      let releaseUpload;
      pendingUpload = new Promise(resolve => { releaseUpload = resolve; });
      const replacement = admin.waitForRequest(request =>
        request.method() === 'POST' && request.url().endsWith('/website-settings/assets'));
      try {
        await main.setInputFiles(fixture);
        await replacement;
        for (const [label] of fields) {
          assert.equal(await admin.getByLabel('Replace ' + label, { exact: true }).isDisabled(), true);
        }
        assert.equal(await admin.getByRole('button', { name: 'Publish changes', exact: true }).isDisabled(), true);
      } finally {
        releaseUpload();
      }
      await admin.getByText('Image uploaded.', { exact: false }).waitFor();
      await admin.getByRole('button', { name: 'Remove Main logo' }).click();
      await admin.getByLabel('Upload Main logo', { exact: true }).waitFor();
      assert.deepEqual((await call(publicPath)).data.assets, {});
      // Mock IDs have no corresponding database rows. Reload the real draft.
      await admin.reload();
      await admin.getByRole('heading', { name: 'Website Settings', exact: true }).waitFor();
      console.log('PASS Chrome mocked role uploads, JPEG/PNG/WebP, client validation, error messages, replacement, and removal');
    }

    await admin.getByRole('button', { name: 'Publish changes', exact: true }).click();
    await admin.getByText('Published. The sign-in page', { exact: false }).waitFor();
    await guest.reload();
    await guest.getByRole('heading', { name: 'Build on Orbit', exact: true }).waitFor();
    const live = (await call(publicPath)).data;
    assert.equal(live.settings.name, 'Orbit Developer Console');
    assert.equal(live.settings.owner_email, '');
    assert.equal(live.settings.owner_name, '');
    assert.equal(await guest.getByText('Platform contact', { exact: true }).count(), 0);
    assert.equal(live.settings.layout, 'split');
    assert.equal(live.settings.heading_font, 'serif');
    assert.equal(live.settings.theme, 'light');
    assert.ok(await guest.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    const presentation = guest.locator('.website-login');
    assert.equal(await presentation.getAttribute('data-theme'), 'light');
    assert.equal(await presentation.getAttribute('data-layout'), 'split');
    const titleFont = await guest.getByRole('heading', { name: 'Build on Orbit' }).evaluate(el => getComputedStyle(el).fontFamily);
    assert.match(titleFont, /Georgia/);
    const duration = await guest.locator('.website-login__frame').evaluate(el => getComputedStyle(el).animationDuration);
    assert.ok(Number.parseFloat(duration) < .01);
    await guest.setViewportSize({ width: 1440, height: 900 });
    assert.ok(await guest.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    await guest.setViewportSize({ width: 390, height: 844 });
    if (testCloud) {
      const url = live.assets[live.settings.logo];
      assert.ok(url);
      assert.equal((await fetch(url)).status, 200);
      await guest.waitForFunction(asset => [...document.images].some(img => img.src === asset && img.naturalWidth > 0), url);
      await admin.getByRole('button', { name: 'Remove Main logo' }).click();
      console.log('PASS real Cloudinary upload and replacement, published CDN retrieval, browser rendering and editor removal');
    }
    console.log('PASS real browser unsaved preview, saved draft isolation, publish, mobile refresh and responsive layout');

    await admin.getByLabel('Show owner information publicly', { exact: false }).check();
    await admin.getByLabel('Owner display name', { exact: true }).fill('Platform contact');
    await admin.getByLabel('Contact email', { exact: true }).fill('contact@example.test');
    await admin.getByRole('button', { name: 'Publish changes', exact: true }).click();
    await admin.getByText('Published. The sign-in page', { exact: false }).waitFor();
    await guest.reload();
    await guest.getByRole('link', { name: 'contact@example.test' }).waitFor();
    if (testCloud) assert.deepEqual((await call(publicPath)).data.assets, {});

    await admin.getByRole('button', { name: 'Restore previous publication' }).click();
    await admin.getByRole('button', { name: 'Restore publication', exact: true }).click();
    await admin.getByText('Previous publication restored.', { exact: true }).waitFor();
    await guest.reload();
    await guest.getByRole('heading', { name: 'Build on Orbit', exact: true }).waitFor();
    assert.equal(await guest.getByRole('link', { name: 'contact@example.test' }).count(), 0);
    await admin.getByLabel('Welcome heading').fill('Discard this draft');
    await admin.getByRole('button', { name: 'Save draft', exact: true }).click();
    await admin.getByText('Draft saved', { exact: false }).waitFor();
    await admin.getByRole('button', { name: 'Discard changes', exact: true }).click();
    await admin.getByRole('dialog').getByRole('button', { name: 'Discard changes', exact: true }).click();
    await admin.getByText('Unpublished changes discarded.', { exact: true }).waitFor();
    assert.equal((await call(settingsPath, { token })).data.draft.heading, 'Build on Orbit');
    console.log('PASS Chrome restore and discard verified against persisted settings');
    const offline = await browser.newPage();
    await offline.route('**/website-settings/login', route => route.abort());
    await offline.goto(ui + '/login');
    await offline.getByRole('heading', { name: 'Welcome back', exact: true }).waitFor();
    await offline.getByRole('button', { name: 'Sign in', exact: true }).waitFor();
    await offline.close();
    console.log('PASS fallback sign-in remains usable when presentation request fails');
    for (const layout of ['centered', 'branded']) {
      await admin.getByRole('combobox', { name: 'Login layout', exact: true }).selectOption(layout);
      await admin.getByRole('button', { name: 'Publish changes', exact: true }).click();
      await admin.getByText('Published. The sign-in page', { exact: false }).waitFor();
      await guest.reload();
      await guest.locator(`.website-login[data-layout="${layout}"]`).waitFor();
      for (const width of [390, 768, 1440]) {
        await guest.setViewportSize({ width, height: 900 });
        assert.ok(await guest.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
        assert.ok(await guest.getByRole('button', { name: 'Sign in', exact: true }).isVisible());
      }
    }
    console.log('PASS published centered and branded layouts on phone, tablet and desktop');
    const workspace = (await call(settingsPath, { token })).data;
    const retired = 'Developer access is managed by your platform administrator.';
    const legacy = { ...workspace.published, name: 'Superso Core', supporting_text: retired,
      footer: retired + ' Keep this footer.', description: 'Superso Core developer workspace.' };
    assert.equal((await call(settingsPath + '/publish', { method: 'POST', token,
      data: { revision: workspace.revision, settings: legacy } })).status, 200);
    await guest.reload();
    await guest.getByText('Superso Live', { exact: true }).waitFor();
    await guest.getByText('Keep this footer.', { exact: true }).waitFor();
    for (const width of [390, 768, 1440]) {
      await guest.setViewportSize({ width, height: 900 });
      const visible = await guest.locator('body').innerText();
      assert.ok(!visible.includes(retired) && !visible.includes('Superso Core'));
      assert.ok(await guest.getByRole('button', { name: 'Sign in', exact: true }).isVisible());
    }
    assert.equal(await guest.title(), 'Superso Live · Developer Login');
    console.log('PASS Superso Live branding and retired text removal across desktop, tablet and mobile, including legacy publication');
    await guest.getByLabel('Email', { exact: true }).fill(developerEmail);
    await guest.getByLabel('Password', { exact: true }).fill(password);
    await guest.getByRole('button', { name: 'Sign in', exact: true }).click();
    await guest.waitForURL('**/dashboard');
    for (const width of [390, 768, 1440]) {
      await guest.setViewportSize({ width, height: 900 });
      await guest.locator('header').getByText('Superso Live', { exact: true }).waitFor();
    }
    console.log('PASS real Super Admin and Developer dashboard headers at phone, tablet and desktop widths');
    console.log('PASS contact opt-in, restoration, hidden owner information and existing developer sign-in');

    // Expanded content is managed through the real editor and existing API.
    const publicVisitor = await browser.newPage({ viewport: { width: 390, height: 844 }, reducedMotion: 'reduce' });
    await publicVisitor.goto(ui + '/');
    await publicVisitor.waitForURL('**/login');
    await publicVisitor.getByRole('link', { name: 'Sign In', exact: true }).click();
    assert.ok(await publicVisitor.getByLabel('Email', { exact: true }).evaluate(el => el === document.activeElement));
    await admin.reload();
    const openSection = async title => { await admin.locator('summary').filter({ hasText: new RegExp('^' + title + '$') }).click(); };
    await openSection('Platform presentation');
    await admin.getByLabel('Primary headline', { exact: true }).fill('Build with a unified backend');
    await admin.getByLabel('Hero eyebrow', { exact: true }).fill('Developer infrastructure');
    await openSection('Founder profile');
    await admin.getByLabel('Founder display name', { exact: true }).fill('Example founder fixture');
    await admin.getByLabel('Professional title', { exact: true }).fill('Platform creator');
    await admin.getByLabel('Short professional biography', { exact: true }).fill('Fictional browser test profile, not a published credential claim.');
    await admin.getByLabel('Show founder profile', { exact: true }).check();
    await openSection('Expertise');
    await admin.getByRole('button', { name: 'Add Expertise', exact: true }).click();
    await admin.getByLabel('Expertise 1 title', { exact: true }).fill('Example expertise fixture');
    await admin.getByLabel('Show Expertise 1', { exact: true }).check();
    await openSection('Featured projects');
    await admin.getByRole('button', { name: 'Add Project', exact: true }).click();
    await admin.getByLabel('Project 1 name', { exact: true }).fill('Example public project fixture');
    await admin.getByLabel('Project 1 public URL', { exact: true }).fill('https://example.test/project');
    await admin.getByLabel('Show Project 1', { exact: true }).check();
    await openSection('Social links');
    await admin.getByRole('button', { name: 'Add Social link', exact: true }).click();
    await admin.getByLabel('Social link 1 label', { exact: true }).fill('Example professional profile');
    await admin.getByLabel('Social link 1 URL', { exact: true }).fill('https://example.test/profile');
    await admin.getByLabel('Show Social link 1', { exact: true }).check();
    await openSection('Platform capabilities');
    await admin.getByRole('button', { name: 'Add Capability', exact: true }).click();
    await admin.getByLabel('Capability 1 title', { exact: true }).fill('Database');
    await admin.getByLabel('Capability 1 description', { exact: true }).fill('Example configured capability description.');
    await admin.getByLabel('Show Capability 1', { exact: true }).check();
    await openSection('Contact and trust');
    await admin.getByLabel('Public contact email', { exact: true }).fill('public@example.test');
    await admin.getByLabel('Show public contact', { exact: true }).check();
    await admin.getByLabel('Credibility statement', { exact: true }).fill('Owner-supplied evidence belongs here.');
    await admin.getByLabel('Show trust content', { exact: true }).check();
    await openSection('Header and navigation');
    await admin.getByLabel('Show public header identity and navigation', { exact: true }).check();
    await admin.getByLabel('Collapse mobile navigation', { exact: true }).check();
    await admin.getByRole('button', { name: 'Add Navigation link', exact: true }).click();
    await admin.getByLabel('Navigation link 1 label', { exact: true }).fill('Founder');
    await admin.getByLabel('Navigation link 1 URL', { exact: true }).fill('#founder');
    await admin.getByLabel('Show Navigation link 1', { exact: true }).check();
    const preview = admin.locator('.website-login--preview');
    await preview.getByRole('heading', { name: 'Example founder fixture', exact: true }).waitFor();
    await preview.getByRole('heading', { name: 'Example public project fixture', exact: true }).waitFor();
    await admin.getByRole('button', { name: 'Save draft', exact: true }).click();
    await admin.getByText('Draft saved', { exact: false }).waitFor();
    assert.ok(!(await call(publicPath)).data.settings.presentation, 'draft-only extension is private');
    await admin.reload();
    await admin.locator('summary').filter({ hasText: /^Founder profile$/ }).click();
    assert.equal(await admin.getByLabel('Founder display name', { exact: true }).inputValue(), 'Example founder fixture');
    await admin.getByRole('button', { name: 'Publish changes', exact: true }).click();
    await admin.getByText('Published. The sign-in page', { exact: false }).waitFor();
    await publicVisitor.reload();
    await publicVisitor.getByRole('heading', { name: 'Example founder fixture', exact: true }).waitFor();
    await publicVisitor.getByRole('heading', { name: 'Example public project fixture', exact: true }).waitFor();
    const social = publicVisitor.getByRole('link', { name: /Example professional profile/ });
    assert.equal(await social.getAttribute('target'), '_blank');
    assert.equal(await social.getAttribute('rel'), 'noopener noreferrer');
    for (const theme of ['dark', 'light']) {
      await admin.getByLabel('Appearance', { exact: true }).selectOption(theme);
      await admin.getByRole('button', { name: 'Publish changes', exact: true }).click();
      await admin.getByText('Published. The sign-in page', { exact: false }).waitFor();
      await publicVisitor.reload();
      await publicVisitor.locator(`.website-login[data-theme="${theme}"]`).waitFor();
      for (const width of [390, 768, 1440]) {
        await publicVisitor.setViewportSize({ width, height: 900 });
        assert.ok(await publicVisitor.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
        const signin = publicVisitor.getByRole('link', { name: 'Sign In', exact: true });
        assert.ok(await signin.isVisible());
        await signin.focus(); await publicVisitor.keyboard.press('Enter');
        assert.ok(await publicVisitor.getByLabel('Email', { exact: true }).evaluate(el => el === document.activeElement));
        await publicVisitor.screenshot({ path: `/tmp/superso-public-${theme}-${width}.png`, fullPage: true });
      }
    }
    const previewLinkColor = await admin.locator('.website-login--preview').getByRole('link', { name: /Example professional profile/ }).evaluate(el => getComputedStyle(el).color);
    const publicLinkColor = await publicVisitor.getByRole('link', { name: /Example professional profile/ }).evaluate(el => getComputedStyle(el).color);
    assert.equal(previewLinkColor, publicLinkColor, 'public link colors match the shared preview theme');
    await publicVisitor.setViewportSize({ width: 390, height: 844 });
    await publicVisitor.locator('.website-public-navigation summary').click();
    assert.ok(await publicVisitor.getByRole('navigation', { name: 'Mobile public navigation' }).getByRole('link', { name: 'Founder', exact: true }).isVisible());
    // Hiding optional identity/navigation still leaves Sign In accessible.
    await admin.locator('summary').filter({ hasText: /^Header and navigation$/ }).click();
    await admin.getByLabel('Show public header identity and navigation', { exact: true }).uncheck();
    await admin.getByLabel('Show founder profile', { exact: true }).uncheck();
    await admin.getByRole('button', { name: 'Publish changes', exact: true }).click();
    await admin.getByText('Published. The sign-in page', { exact: false }).waitFor();
    await publicVisitor.reload();
    assert.equal(await publicVisitor.getByRole('heading', { name: 'Example founder fixture', exact: true }).count(), 0);
    assert.ok(await publicVisitor.getByRole('link', { name: 'Sign In', exact: true }).isVisible());

    for (const theme of ['dark', 'light']) {
      if (await admin.locator('html').getAttribute('data-theme') !== theme) await admin.getByRole('button', { name: /^Switch to .* mode$/ }).click();
      for (const width of [390, 768, 1440]) {
        await admin.setViewportSize({ width, height: 900 });
        assert.ok(await admin.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
        await admin.screenshot({ path: `/tmp/superso-editor-${theme}-${width}.png`, fullPage: true });
      }
    }
    await guest.goto(ui + '/'); await guest.waitForURL('**/dashboard');
    await guest.goto(ui + '/login'); await guest.waitForURL('**/dashboard');
    await guest.getByRole('button', { name: 'Account menu', exact: true }).click();
    await guest.getByRole('menuitem', { name: 'Sign Out', exact: true }).click();
    await guest.waitForURL('**/login');
    await guest.reload(); await guest.waitForURL('**/login');
    await admin.getByRole('button', { name: 'Sign out', exact: true }).click();
    await admin.waitForURL('**/login');
    console.log('PASS expanded admin screenshots in both themes at three widths; authenticated root/login redirects and real developer/admin logout');
    console.log('PASS expanded editor, live preview, draft isolation, persistence, publication, safe links, founder visibility, header Sign In keyboard focus, mobile navigation, six responsive/theme screenshots');
    await publicVisitor.close();
    if (!testCloud) console.log('NOT TESTED Cloudinary delivery (set WEBSITE_TEST_CLOUDINARY=1 with approved test configuration)');
  } finally {
    await browser.close();
  }
}

main().catch(error => { console.error(error); process.exitCode = 1; });
