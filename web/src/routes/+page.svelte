<script lang="ts">
    import { getContext } from "svelte";
    import { Menu } from "@lucide/svelte";
    import Streams from "./Streams.svelte";
    const activePage = getContext<{ value: string }>("activePage");
</script>

<main class="flex-1 min-w-0">
    <header
        class="h-16 border-b border-stone-300 flex items-center justify-between px-8"
    >
        <div class="flex items-center gap-3">
            <button class="md:hidden" aria-label="Open menu">
                <Menu size={20} />
            </button>
            <h1 class="font-semibold text-lg">{activePage.value}</h1>
        </div>
    </header>

    {#if activePage.value === "Streams"}
        <Streams />
    {/if}
</main>
