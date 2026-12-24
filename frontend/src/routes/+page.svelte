<script lang="ts">
	import type { PageProps } from "./$types";

    
    let { data, form }: PageProps = $props();
</script>

<div class="container">
    <div>
        {#each data.games as d (d.id)}
            <div class="flex gap-2 items-center animate-rise-up">
                <div>{d.title} - {d.genre}</div>
                <div>
                    <form method="POST" action="?/delete">
                        <input name="id" value={d.id} type="hidden"/>
                        <button class="border p-1 hover:bg-slate-300 hover:text-slate-800 transition">Delete</button>
                    </form>
                </div>
            </div>
        {/each}
    </div>
    <div>
        <form method="POST" action="?/create">
            <div class="flex flex-col gap-2">
                <label class="flex flex-col">
                    Title
                    <input name="title" type="text">
                </label>
                <label class="flex flex-col">
                    Genre
                    <input name="genre" type="text">
                </label>
                <button class="border p-1 hover:bg-slate-300 hover:text-slate-800 transition">Submit</button>
            </div>
        </form>
    </div>
</div>