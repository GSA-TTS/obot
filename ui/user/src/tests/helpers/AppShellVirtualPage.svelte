<script lang="ts">
	import AppShell from '$lib/components/AppShell.svelte';
	import VirtualPageViewport from '$lib/components/ui/virtual-page/virtual-page-viewport.svelte';
</script>

<AppShell>
	<VirtualPageViewport as="main" itemHeight={56}>
		<p>Audit log content</p>
	</VirtualPageViewport>
</AppShell>
