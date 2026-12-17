import AppShellVirtualPage from '../../tests/helpers/AppShellVirtualPage.svelte';
import { expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

it('keeps the footer within the window alongside a virtualized audit-log viewport', async () => {
	render(AppShellVirtualPage);
	await expect.element(page.getByRole('main')).toHaveTextContent('Audit log content');
	await expect.element(page.getByRole('contentinfo')).toBeVisible();
	const footer = await page.getByRole('contentinfo').element();
	await expect
		.poll(() => Math.round(footer.getBoundingClientRect().bottom))
		.toBeLessThanOrEqual(window.innerHeight);
});
