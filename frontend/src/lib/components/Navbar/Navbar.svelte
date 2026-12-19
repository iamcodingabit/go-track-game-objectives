<script>
	import { resolve } from "$app/paths";

</script>
<style>
    .navbar {
        border: 1px solid var(--primary-color);
        display: flex;
        flex: 1 1 0;
        padding: 1rem;
    }

    .navbar__menu {
        margin: 0;
        display: flex;
        column-gap: 1rem;
        list-style-type: none;
        flex: 1 1 0;
    }

    .navbar__group__link {
        
    }

    .navbar__group__link:hover {
        color: var(--secondary-color);
        text-decoration: underline;
    }
</style>

<nav class="navbar">
    <div class="navbar__group"><a class="navbar__group__link" href={resolve("/")}>Home</a></div>
    <ul class="navbar__group navbar__menu">
        <li><a class="navbar__group__link" href={resolve("/game")}>Games</a></li>
        <li><a class="navbar__group__link">Playthrough</a></li>
    </ul>
</nav>