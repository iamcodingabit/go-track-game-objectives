<script lang="ts">
	import favicon from '#lib/assets/favicon.svg';
	import Navbar from '#lib/components/Navbar/Navbar.svelte';
	import type { LayoutProps } from './$types';
	import "#lib/style/animation.css"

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
		overflow-x: clip
	}

	:global(a) {
		color: var(--primary-color);
        text-decoration: none;
		cursor: pointer;
	}

	:global(.link) {
		color: var(--primary-color);
		cursor: pointer;
		text-decoration: underline;
		transition: color 200ms ease-in-out, text-decoration 200ms ease-in-out;
	}

	:global(.link:hover) {
		color: var(--secondary-color);
	}

	:global(h1, h2, h3, h4, h5, h6, p) {
		margin: 0;
	}

	:global(.container) {
		margin: 0 auto;
		max-width: 800px;
	}

	:global(.catalog) {
        display: grid;
        grid-template-columns: 1fr 1fr;
        align-content: center;
        gap: 0.5rem;
    }

    :global(.catalog__card) {
		position: relative;
        display: flex;
        flex-direction: column;
        justify-content: center;
        width: auto;
		height: 4em;
        border: 1px solid var(--secondary-color);
        padding: 1rem;
		transition-property: border;
		transition-duration: 200ms;
		transition-timing-function: ease-in-out;
		overflow:hidden;
		animation: riseUp 300ms ease-in-out both;
    }

    :global(.catalog__card:hover){
		border-color: var(--primary-color);
        border-left-width: 0.5rem;
		
    }

	 :global(.hint_right){
        position: absolute;
        border-radius: 0.3rem;
        z-index: 5;
        right: 0.5rem;
        bottom: 0.5rem;
        color: var(--secondary-color);
        background-color: var(--fourth-color);
        padding: 0.2rem;
        opacity: 0;
		transition: opacity 300ms ease-in-out;
    }
	
	:global(.catalog__card:hover .hint_right){
		opacity: 1;
    }
	:global(.truncate) {
		text-wrap:nowrap;
		overflow:hidden;
		text-overflow: ellipsis;
	}

    :global(.catalog__card:hover .catalog__card__link) {
        
    }
</style>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<Navbar />
{@render children()}

