import { createMockProfile, createPageData } from '../tests/helpers/pageData';
import { worker } from '../tests/mocks/worker';
import type { PageData } from './$types';
import RootLayout from './+layout.svelte';
import { http, HttpResponse } from 'msw';
import { createRawSnippet } from 'svelte';
import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

describe('root layout GSA footer', () => {
	it.each([false, true])('renders exactly once when unauthorized is %s', async (unauthorized) => {
		// Root-layout head links are unrelated to footer behavior. Keep these tests offline.
		worker.use(
			http.get(
				'https://fonts.googleapis.com/css2',
				() => new HttpResponse('', { headers: { 'Content-Type': 'text/css' } })
			),
			http.get(
				'https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.10.0/styles/github.min.css',
				() => new HttpResponse('', { headers: { 'Content-Type': 'text/css' } })
			),
			http.get(
				'https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.10.0/styles/github-dark.min.css',
				() => new HttpResponse('', { headers: { 'Content-Type': 'text/css' } })
			)
		);
		const data = createPageData<PageData>({
			profile: { ...createMockProfile(), unauthorized }
		});
		const children = createRawSnippet(() => ({ render: () => '<main>Route content</main>' }));
		render(RootLayout, { data, children });
		await expect.element(page.getByRole('main')).toHaveTextContent('Route content');
		await expect.element(page.getByRole('contentinfo')).toBeVisible();
		expect(await page.getByRole('contentinfo').elements()).toHaveLength(1);
		// Browser stylesheet requests are asynchronous. Finish them before the shared
		// afterEach resets MSW handlers, otherwise late requests become unhandled.
		for (const href of [
			'https://fonts.googleapis.com/css2?family=Poppins',
			'https://fonts.googleapis.com/css2?family=Manrope',
			'https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.10.0/styles/'
		]) {
			const link = await page.getByCSS(`link[rel="stylesheet"][href^="${href}"]`).element();
			await expect.poll(() => (link as HTMLLinkElement).sheet).not.toBeNull();
		}
	});
});
