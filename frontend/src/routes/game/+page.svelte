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


<style>
    .floating_btn__add_game {
        position: fixed;
        font-weight: 600;
        right: 1rem;
        bottom: 1rem;
        color: var(--third-color);
        background-color: var(--secondary-color);
        border: 1px solid var(--third-color);
        padding: 0.6rem;
        border-radius: 0.6rem;
        transition: background-color 200ms ease-in-out;
    }

    .floating_btn__add_game:hover {
        background-color: var(--primary-color);
    }


   
</style>

<div class="container" style="position: relative; min-height: 1230px;">
	{#if games}
		<div class="catalog">
			{#each games as game (game.id)}
                <div class="catalog__card anim-rise">
                    <a href={resolve(`/game/[id]`, { id: String(game.id) })}>
                        <h2 class="truncate">{game.title}</h2>
                        <div>{game.genre}</div>
                    </a>
                    <div class="hint_right">
                        {game.title}
                    </div>
                </div>
			{/each}
		</div>
	{:else}
		<p>loading...</p>
	{/if}
    <button class="floating_btn__add_game">
        Add Game
    </button>
</div>
