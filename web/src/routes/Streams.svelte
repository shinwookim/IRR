<script lang="ts">
    import { listStreams, type Stream } from "#lib/api/streams.ts";
    import { Plus } from "@lucide/svelte";
    import { onMount } from "svelte";
    import NewStreamModal from "../components/NewStreamModal.svelte";

    let streams = $state<Stream[]>([]);
    let loading = $state(true);
    let error = $state<string | null>(null);
    let showCreateModal = $state(false);
    async function handleStationCreated() {
        showCreateModal = false;
        streams = await listStreams();
    }

    onMount(async () => {
        try {
            streams = await listStreams();
        } catch (err) {
            error = err instanceof Error ? err.message : "Something went wrong";
        } finally {
            loading = false;
        }
    });
</script>

<section class="space-y-4 mt-5">
    <button
        onclick={() => (showCreateModal = true)}
        class="group flex h-11 items-center gap-3 px-3 mx-auto border border-zinc-500 bg-stone-700 hover:bg-stone-600 text-sm font-semibold"
    >
        <Plus size={18} /> Add New Stream
    </button>

    <NewStreamModal
        open={showCreateModal}
        onClose={() => (showCreateModal = false)}
        onCreated={handleStationCreated}
    />

    {#if loading}
        <p>Loading streams...</p>
    {:else if error}
        <p class="text-red-600">{error}</p>
    {:else if streams.length === 0}
        <p>No streams added yet.</p>
    {:else}
        <div class="space-y-2">
            {#each streams as stream (stream.id)}
                <div class="border mx-auto w-100 p-4">
                    <h3 class="font-medium">{stream.name}</h3>
                    <p class="text-sm text-stone-500 truncate">
                        {stream.stream_url}
                    </p>
                </div>
            {/each}
        </div>
    {/if}
</section>
