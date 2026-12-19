<svelte:head>
    <title>One Game</title>
</svelte:head>

<script lang="ts">
	import { onMount } from "svelte";

    interface Game {
        id: Number;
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

<div>
    WAZZAPPPP
</div>