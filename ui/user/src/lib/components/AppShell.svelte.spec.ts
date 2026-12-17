import AppShell from './AppShell.svelte';
import { createRawSnippet } from 'svelte';
import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

describe('common application shell', () => {
	it('renders one footer alongside route content', async () => {
		const children = createRawSnippet(() => ({ render: () => '<main>Application content</main>' }));
		render(AppShell, { children });
		await expect.element(page.getByRole('main')).toHaveTextContent('Application content');
		await expect.element(page.getByRole('contentinfo')).toBeVisible();
		expect(await page.getByRole('contentinfo').elements()).toHaveLength(1);
	});

	it('renders the footer even without route content', async () => {
		render(AppShell);
		await expect.element(page.getByRole('contentinfo')).toBeVisible();
	});

	it('reserves the rendered footer height for full-height screens', async () => {
		const children = createRawSnippet(() => ({
			render: () => '<main class="h-app">Application content</main>'
		}));
		render(AppShell, { children });
		await expect.element(page.getByRole('contentinfo')).toBeVisible();
		const main = await page.getByRole('main').element();
		const footer = await page.getByRole('contentinfo').element();
		await expect
			.poll(() =>
				Math.round(main.getBoundingClientRect().height + footer.getBoundingClientRect().height)
			)
			.toBe(window.innerHeight);
	});

	it('updates reserved space when the footer wraps on a narrow screen', async () => {
		const children = createRawSnippet(() => ({
			render: () => '<main class="h-app">Application content</main>'
		}));
		render(AppShell, { children });
		const main = await page.getByRole('main').element();
		const footer = await page.getByRole('contentinfo').element();
		footer.parentElement!.style.width = '240px';
		await expect.poll(() => footer.getBoundingClientRect().height).toBeGreaterThan(69);
		await expect
			.poll(() =>
				Math.round(main.getBoundingClientRect().height + footer.getBoundingClientRect().height)
			)
			.toBe(window.innerHeight);
	});
});
