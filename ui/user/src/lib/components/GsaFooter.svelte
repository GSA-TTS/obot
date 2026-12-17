<script lang="ts">
	import { m } from '$lib/i18n';
</script>

<footer
	class="border-base-300 bg-base-100 text-base-content flex w-full shrink-0 items-center justify-center gap-3 border-t px-4 py-3 text-sm"
>
	<img
		src="/user/images/gsa/gsa-black.svg"
		alt={m.footer_gsa_seal()}
		width="44"
		height="44"
		class="size-11 shrink-0 dark:hidden"
	/>
	<img
		src="/user/images/gsa/gsa-white.svg"
		alt={m.footer_gsa_seal()}
		width="44"
		height="44"
		class="hidden size-11 shrink-0 dark:block"
	/>
	<p lang="en">
		{m.footer_gsa_powered_by_prefix()}
		<a
			href="https://www.gsa.gov/"
			class="rounded-sm underline underline-offset-4 hover:no-underline focus-visible:outline-2 focus-visible:outline-offset-4"
			>{m.footer_gsa_agency()}</a
		>
	</p>
</footer>
