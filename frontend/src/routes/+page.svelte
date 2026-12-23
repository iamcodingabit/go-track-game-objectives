<script lang="ts">
	import type { PageProps } from "./$types";

    
    let { data, form }: PageProps = $props();
</script>

{#each data.games as d (d.id)}
    <div>{d.title} - {d.genre}</div>
{/each}

<div>
    <form method="POST" action="?/create">
        <label>
            Title
            <input name="title" type="text">
        </label>
        <label>
            Genre
            <input name="genre" type="text">
        </label>
        <button>Submit</button>
    </form>
</div>