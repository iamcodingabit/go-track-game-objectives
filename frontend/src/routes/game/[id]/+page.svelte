<script lang="ts">
	import { page } from "$app/state";
	import { defineParams } from "@sveltejs/kit/params";
	import { onMount } from "svelte";

    interface Game {
        id: Number;
        title: String;
        genre: String;
    }

    /*
    &pplat.Playthrough.ID,
    &pplat.Playthrough.Name,
    &pplat.Playthrough.Description,
    &pplat.Playthrough.Status,
    &pplat.Playthrough.GameID,
    &pplat.Playthrough.PlatformID,
    &pplat.Platform.ID,
    &pplat.Platform.Name, 
    */

    interface Playthrough {
        Playthrough: {
            ID: Number;
            Name: String;
            Description: String;
            Status: String;
            GameID: Number;
            PlatformID: Number;
        };
        Platform: {
            id: Number;
            name: String;
        };
    }

    const game_id = $derived(page.params.id)
    let game = $state(<Game | null>(null));
    let playthroughs = $state(<Playthrough[] | null>(null))

    onMount(() => {
        async function loadGame(){
            const response = await fetch(`http://localhost:8080/api/game/${game_id}`);
            game = await response.json();
        }

        async function loadPlaythroughs(){
            const response = await fetch(`http://localhost:8080/api/game/${game_id}/playthroughs`);
            playthroughs = await response.json();
        }

        loadGame();
        loadPlaythroughs();
    })
</script>

<svelte:head>
    <title>{game?.title}</title>
</svelte:head>

<style>
    .hero__game {
        position: relative;
        padding: 2rem;
        margin-bottom: 1rem;
        background-color: var(--fourth-color);
    }

    
</style>

<div class="hero__game">
    <div class="container">
        <h1>{game?.title}</h1>
        <sub>{game?.genre}</sub>
    </div>
</div>
<div class="container">
    {#if playthroughs}
        <div class="catalog">
            {#each playthroughs as playthrough (playthrough.Playthrough.ID)}
                    <div class="catalog__card">
                        <a class="catalog__card__link" href="#">
                            <h2>{playthrough.Playthrough.Name}</h2>
                            <div>{playthrough.Platform.name}</div>
                        </a>
                    </div>
            {/each}
       </div>
    {:else if playthroughs === null}
        <p>No playthroughs</p>
    {:else}
        <p>loading</p>
    {/if}
    
</div>