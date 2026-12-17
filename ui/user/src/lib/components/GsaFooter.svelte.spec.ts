import GsaFooter from './GsaFooter.svelte';
import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

describe('GSA footer', () => {
	it('displays the required attribution and local black seal in light mode', async () => {
		render(GsaFooter);
		await expect.element(page.getByRole('contentinfo')).toBeVisible();
		await expect
			.element(
				page.getByText('Powered by the U.S. General Services Administration', { exact: true })
			)
			.toBeVisible();
		await expect
			.element(page.getByRole('link', { name: 'General Services Administration', exact: true }))
			.toHaveAttribute('href', 'https://www.gsa.gov/');
		await expect
			.element(page.getByRole('img', { name: 'U.S. General Services Administration seal' }))
			.toHaveAttribute('src', '/user/images/gsa/gsa-black.svg');
		const seal = await page
			.getByRole('img', { name: 'U.S. General Services Administration seal' })
			.element();
		await expect.poll(() => (seal as HTMLImageElement).naturalWidth).toBeGreaterThan(0);
	});

	it('displays the local white seal in dark mode', async () => {
		render(GsaFooter);
		const footer = await page.getByRole('contentinfo').element();
		footer.classList.add('dark');
		await expect
			.element(page.getByRole('img', { name: 'U.S. General Services Administration seal' }))
			.toHaveAttribute('src', '/user/images/gsa/gsa-white.svg');
		const seal = await page
			.getByRole('img', { name: 'U.S. General Services Administration seal' })
			.element();
		await expect.poll(() => (seal as HTMLImageElement).naturalWidth).toBeGreaterThan(0);
	});
});
