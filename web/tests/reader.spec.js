import { test, expect } from '@playwright/test';
import { appendFile, readFile, rename, writeFile } from 'node:fs/promises';
import { join } from 'node:path';

test('the narrative entry page opens first and links into the graph without becoming an entity', async ({ page, request }) => {
  const graph = await (await request.get('/api/graph')).json();
  expect(graph.entities).toHaveLength(9);
  expect(graph.entry_point).toBeTruthy();
  await page.goto('/');
  await expect(page.getByRole('heading', { name: 'Working together', exact: true })).toHaveCount(1);
  await expect(page.locator('#article .diagram svg')).toHaveCount(1);
  await expect(page.locator('#introduction-link')).toHaveAttribute('aria-current', 'page');
  await page.locator('#article').getByRole('link', { name: 'Invitations', exact: true }).click();
  await expect(page).toHaveURL(/id=CAP-invitations&section=accept/);
  await expect(page.getByRole('heading', { name: 'Invitations', exact: true })).toBeVisible();
  await expect(page.getByRole('complementary', { name: 'Document context' })).toContainText('Introduction');
  await page.goBack();
  await expect(page.getByRole('heading', { name: 'Working together', exact: true })).toBeVisible();
  await page.getByRole('link', { name: 'Graph overview', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'Specification overview', exact: true })).toBeVisible();
  await page.getByRole('link', { name: 'Introduction', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'Working together', exact: true })).toBeVisible();
  await page.getByRole('link', { name: 'Participation', exact: true }).click();
  await expect(page).toHaveURL(/section=participation/);
});

test('a missing entry page reports the gap while keeping the graph available', async ({ page, request }) => {
  const graph = await (await request.get('/api/graph')).json();
  const original = join(graph.root, 'README.md'); const moved = join(graph.root, 'README.txt');
  await rename(original, moved);
  try {
    await request.get('/api/graph?refresh=true');
    await page.goto('/');
    await expect(page.getByRole('heading', { name: 'Specification overview', exact: true })).toBeVisible();
    await expect(page.locator('#introduction-link')).toBeHidden();
    await page.getByRole('link', { name: /Structural findings/ }).click();
    await expect(page.locator('.finding')).toContainText(['Missing specification entry point']);
  } finally { await rename(moved, original); await request.get('/api/graph?refresh=true'); }
});

async function openInvitations(page) {
  await page.goto('/');
  await page.getByRole('button', { name: 'Expand Workspace', exact: true }).click();
  await page.locator('#navigation').getByRole('link', { name: /Invitations/ }).click();
  await expect(page.getByRole('heading', { name: 'Invitations', exact: true })).toBeVisible();
}

test('Decisions are roots with badges, searchable bodies, and links to and from Requirements', async ({ page }) => {
  await page.goto('/');
  await expect(page.locator('#navigation').getByRole('heading', { name: /Decisions/ })).toBeVisible();
  const decision = page.locator('#navigation').getByRole('link', { name: /Use a seven day invitation window/ });
  await expect(decision.locator('.type-badge')).toHaveText('D');
  await decision.click();
  await expect(page.getByRole('heading', { name: 'Use a seven day invitation window', exact: true })).toBeVisible();
  const addresses = page.locator('.connections').filter({ has: page.getByRole('heading', { name: 'Addresses', exact: true }) });
  await expect(addresses.getByRole('link')).toHaveCount(2);
  await addresses.getByRole('link', { name: /Invitation expiry/ }).click();
  await expect(page.getByRole('heading', { name: 'Invitation expiry', exact: true })).toBeVisible();
  const decisions = page.locator('.connections').filter({ has: page.getByRole('heading', { name: 'Decisions', exact: true }) });
  await decisions.getByRole('link', { name: /Use a seven day invitation window/ }).click();
  await expect(page).toHaveURL(/id=DEC-invitation-window/);
  await page.getByRole('searchbox').fill('stale invitations');
  await expect(page.locator('#navigation .search-result')).toHaveCount(1);
  await expect(page.locator('#navigation .search-result')).toContainText('Use a seven day invitation window');
});

test('Concepts appear first and their definitions are navigable and searchable', async ({ page }) => {
  await page.goto('/');
  await expect(page.locator('#navigation .nav-section').first().getByRole('heading')).toContainText('Concepts');
  const concept = page.locator('#navigation').getByRole('link', { name: /Participant/ });
  await expect(concept.locator('.type-badge')).toHaveText('Co');
  await concept.click();
  await expect(page.getByRole('heading', { name: 'Participant', exact: true })).toBeVisible();
  await expect(page.locator('#article')).toContainText('Participation is distinct');
  await page.getByRole('searchbox').fill('proposes');
  await expect(page.locator('#navigation .search-result')).toHaveCount(1);
  await expect(page.locator('#navigation .search-result')).toContainText('Participant');
  await page.reload();
  await expect(page).toHaveURL(/id=CON-participant/);
  await expect(page.getByRole('heading', { name: 'Participant', exact: true })).toBeVisible();
  await page.locator('.page-header').getByRole('link', { name: 'Participant', exact: true }).click();
  await expect(page).toHaveURL(/id=CAP-membership&section=grant/);
  await expect(page.locator('#grant')).toBeVisible();
});

test('roots are grouped by type, the hierarchy expands, and relationships and files are navigable', async ({ page }) => {
  await openInvitations(page);
  await expect(page.locator('#navigation')).toContainText('Capabilities');
  await expect(page.locator('#navigation')).toContainText('Requirements');
  await expect(page.locator('#navigation')).toContainText('Assumptions');
  await page.locator('.connections').filter({ has: page.getByRole('heading', { name: 'Requirements', exact: true }) }).getByRole('link', { name: /Invitation admission/ }).click();
  await expect(page.getByRole('heading', { name: 'Invitation admission', exact: true })).toBeVisible();
  await page.locator('#article').getByRole('link', { name: 'Request shape' }).click();
  await expect(page.getByRole('heading', { name: 'invitation.schema.json', exact: true })).toBeVisible();
  await expect(page.locator('#article .hljs-attr').first()).toBeVisible();
  await expect(page.locator('#article')).toContainText('recipient');
  await expect(page.getByRole('complementary', { name: 'Document context' })).toContainText('Invitation admission');
  await page.goBack();
  await expect(page.getByRole('heading', { name: 'Invitation admission', exact: true })).toBeVisible();
  await page.reload();
  await expect(page.getByRole('heading', { name: 'Invitation admission', exact: true })).toBeVisible();
  await page.goto('/#id=CAP-workspace');
  await page.locator('#article').getByRole('link', { name: 'Invitations', exact: true }).click();
  await expect(page).toHaveURL(/id=CAP-invitations&section=accept/);
  await expect(page.getByRole('heading', { name: 'Accept', exact: true })).toBeInViewport();
  await page.reload();
  await expect(page.locator('#navigation .selected')).toContainText('Invitations');
  await expect(page.locator('#navigation .selected')).toBeVisible();
});

test('Markdown, tables, inline schemas and Pele sequence/flow diagrams render without external assets or active HTML', async ({ page }) => {
  const errors = []; const external = [];
  page.on('pageerror', error => errors.push(error.message));
  page.on('request', request => { if (!request.url().startsWith('http://127.0.0.1:7332') && !request.url().startsWith('data:')) external.push(request.url()); });
  await openInvitations(page);
  await expect(page.locator('#article table')).toBeVisible();
  await expect(page.locator('#article .diagram svg')).toHaveCount(2);
  await expect(page.locator('#article .diagram').first()).toContainText('Accept invitation');
  await expect(page.locator('#article .diagram').nth(1)).toContainText('Grant membership');
  await expect(page.locator('#article .hljs-attr').last()).toBeAttached();
  expect(await page.evaluate(() => window.intentXss)).not.toBe(true);
  await expect(page.locator('#article script, #article [onerror]')).toHaveCount(0);
  expect(errors).toEqual([]); expect(external).toEqual([]);
  await page.screenshot({ path: '/tmp/intent-web-desktop.png', fullPage: true });
});

test('invalid Mermaid leaves the page readable and exposes source and a local error', async ({ page }) => {
  await page.goto('/#id=REQ-diagram');
  await expect(page.locator('.diagram-error')).toContainText('Diagram could not be rendered');
  await expect(page.locator('.diagram-source[open]')).toContainText('not-a-real-diagram');
  await expect(page.getByRole('heading', { name: 'Next step' })).toBeVisible();
  await expect(page.locator('.connection.unresolved')).toHaveCount(2);
  await expect(page.locator('.connections')).toContainText('CAP-unwritten');
  await expect(page.locator('.connections')).toContainText('CAP-deferred');
  await page.getByRole('link', { name: /Structural findings/ }).click();
  await expect(page.getByRole('heading', { name: 'Structural findings', exact: true })).toBeVisible();
  await expect(page.locator('.finding')).toHaveCount(2);
});

test('search finds body content, Markdown fragment links work, and source stays available', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('searchbox').fill('amber heron');
  await expect(page.locator('#navigation .search-result')).toHaveCount(1);
  await page.locator('#navigation .search-result').click();
  await expect(page.getByRole('heading', { name: 'Invitation admission', exact: true })).toBeVisible();
  await page.getByRole('searchbox').fill('');
  await openInvitations(page);
  await page.getByRole('link', { name: 'Successful interaction', exact: true }).click();
  await expect(page).toHaveURL(/section=successful-interaction/);
  await page.locator('.source-view > summary').click();
  await expect(page.locator('.source-view[open]')).toContainText('sequenceDiagram');
});

test('moving the document title preserves validated fragments and duplicate-heading numbering', async ({ page, request }) => {
  const graph = await (await request.get('/api/graph')).json();
  const member = graph.entities.find(item => item.id === 'CAP-membership');
  for (const fragment of ['membership', 'membership-1']) {
    const link = await (await request.get('/api/link', { params: { source: member.key, destination: `#${fragment}` } })).json();
    expect(link.fragment).toBe(fragment);
    await page.goto(`/#id=CAP-membership&section=${fragment}`);
    await expect(page.locator(`#${fragment}`)).toHaveText('Membership');
  }
  await expect(page.locator('.page-header h1')).toHaveAttribute('id', 'membership');
  await expect(page.locator('#article h2#membership-1')).toBeVisible();
  await expect(page.locator('.toc').getByRole('link', { name: 'Membership', exact: true })).toHaveAttribute('href', /section=membership-1/);
  for (const [title, fragment] of [['שָׁלוֹם', 'שָׁלוֹם'], ['Alpha\u0085Beta', 'alpha-beta'], ['Alpha\uFEFFBeta', 'alphabeta']]) {
    const link = await (await request.get('/api/link', { params: { source: member.key, destination: `#${fragment}` } })).json();
    expect(link.fragment).toBe(fragment);
    await page.goto(`/#${new URLSearchParams({ id: 'CAP-membership', section: fragment })}`);
    await expect(page.locator('#article h2').filter({ hasText: title })).toHaveAttribute('id', fragment);
  }
});

test('refresh rereads edited files while preserving the selected stable ID', async ({ page, request }) => {
  const graph = await (await request.get('/api/graph')).json();
  const path = join(graph.root, 'capabilities/membership.md'); const before = await readFile(path, 'utf8');
  const moved = join(graph.root, 'capabilities/participation.md'); let renamed = false;
  try {
    await page.goto('/#id=CAP-membership');
    await appendFile(path, '\n## Recovery\n\nMembership survives restart.\n');
    await page.getByRole('button', { name: 'Refresh' }).click();
    await expect(page.locator('#article')).toContainText('Membership survives restart.');
    await expect(page).toHaveURL(/id=CAP-membership/);
    await rename(path, moved); renamed = true;
    await page.getByRole('button', { name: 'Refresh' }).click();
    await expect(page.locator('.file-path')).toHaveText('capabilities/participation.md');
    await expect(page.locator('#article')).toContainText('Membership survives restart.');
    await page.reload();
    await expect(page.locator('.page-header h1')).toHaveText('Membership');
  } finally {
    if (renamed) await rename(moved, path);
    await writeFile(path, before); await request.get('/api/graph?refresh=true');
  }
});

test('dark appearance keeps diagrams and code readable', async ({ page }) => {
  await page.emulateMedia({ colorScheme: 'dark' });
  await openInvitations(page);
  await expect(page.locator('#article .diagram svg')).toHaveCount(2);
  expect(await page.locator('.diagram').first().evaluate(node => getComputedStyle(node).backgroundColor)).toBe('rgb(32, 41, 32)');
  await page.screenshot({ path: '/tmp/intent-web-dark.png', fullPage: true });
});

test('mobile navigation and native YAML files remain readable without page-wide overflow', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto('/');
  await expect(page.getByRole('button', { name: 'Toggle navigation' })).toBeVisible();
  await page.getByRole('button', { name: 'Toggle navigation' }).click();
  await expect(page.locator('#sidebar')).toHaveClass(/mobile-open/);
  await page.locator('#navigation').getByRole('link', { name: /openapi.yaml/ }).click();
  await expect(page.getByRole('heading', { name: 'openapi.yaml', exact: true })).toBeVisible();
  await expect(page.locator('#sidebar')).not.toBeInViewport();
  await expect(page.locator('#article')).toContainText('Workspace API');
  await expect(page.locator('#article .hljs-attr').first()).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await page.screenshot({ path: '/tmp/intent-web-mobile.png', fullPage: true });
});
