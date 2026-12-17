<script lang="ts">
	import GsaFooter from './GsaFooter.svelte';
	import type { Snippet } from 'svelte';

	let { children }: { children?: Snippet } = $props();
	let footerHeight = $state(69);
</script>

<div class="flex min-h-dvh flex-col" style:--app-viewport-height="calc(100dvh - {footerHeight}px)">
	<div class="min-w-0 flex-1">
		{@render children?.()}
	</div>
	<div class="shrink-0" bind:clientHeight={footerHeight}>
		<GsaFooter />
	</div>
</div>
