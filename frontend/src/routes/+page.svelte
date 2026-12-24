<script lang="ts">
	import type { PageProps } from "./$types";

    
    let { data, form }: PageProps = $props();
</script>

{#each data.games as d (d.id)}
    <div class="flex gap-2 items-center">
        <div>{d.title} - {d.genre}</div>
        <div>
            <form method="POST" action="?/delete">
                <input name="id" value={d.id} type="hidden"/>
                <button class="border p-1">Delete</button>
            </form>
        </div>
    </div>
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