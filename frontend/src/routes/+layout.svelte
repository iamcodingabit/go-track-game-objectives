<script lang="ts">
	import favicon from '#lib/assets/favicon.svg';
	import Navbar from '#lib/components/Navbar/Navbar.svelte';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<style>
	:global(:root) {
		--primary-color: #e7eaf6;
		--secondary-color: #a2a8d3;
		--third-color: #38598b;
		--fourth-color: #113f67;

		
		font-family: sans-serif;
		font-size: 16px;
	}

	:global(body) {
		color: var(--primary-color);
		background-color: var(--third-color);
		padding: 0; margin: 0;
	}

	:global(a) {
		color: var(--primary-color);
        text-decoration: none;
		cursor: pointer;
		text-decoration: underline;
		transition: color 200ms ease-in-out, text-decoration 200ms ease-in-out;
	}

	:global(a:hover) {
		color: var(--secondary-color);
	}

	.container {
		margin: 0 auto;
		padding: 1.5rem 0;
		max-width: 1200px;
	}
</style>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<Navbar />

<div class="container">
	{@render children()}
</div>
