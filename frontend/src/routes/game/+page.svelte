<script lang="ts">
	import { resolve } from '$app/paths';
	import { onMount } from 'svelte';

	interface Game {
		id: Number;
		title: String;
		genre: String;
	}

	let games = $state(<Game[] | null>null);

	onMount(() => {
		async function loadData() {
			const response = await fetch('http://localhost:8080/api/games');
			games = await response.json();
		}

		loadData();
	});
</script>

<svelte:head>
	<title>Game</title>
</svelte:head>

<div class="container">
	{#if games}
		<div class="catalog">
			{#each games as game (game.id)}
				<div class="catalog__card anim-rise">
					<a href={resolve(`/game/[id]`, { id: String(game.id) })}>
						<h2 class="truncate">{game.title}</h2>
						<div>{game.genre}</div>
					</a>
				</div>
			{/each}
            
		</div>
	{:else}
		<p>loading...</p>
	{/if}
</div>
