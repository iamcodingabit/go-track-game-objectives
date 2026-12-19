<script lang="ts">
	import { resolve } from "$app/paths";
	import { onMount } from "svelte";

    interface Game {
        id: Number;
        title: String;
        genre: String;
    }

    let games = $state(<Game[] | null>(null));

    onMount(() => {
        async function loadData(){
            const response = await fetch("http://localhost:8080/api/games");
            games = await response.json()
        }

        loadData();
    })
</script>

<svelte:head>
    <title>Game</title>
</svelte:head>

{#if games}
    {#each games as game (game.id)}
        <div><a href={resolve(`/game/[id]`, {id: String(game.id)})}>{game.title}</a></div>
    {/each}
{:else}
    <p>loading...</p>
{/if}