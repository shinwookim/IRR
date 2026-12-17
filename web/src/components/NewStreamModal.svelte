<script lang="ts">
    import { createStream, type StreamInputParams } from "../lib/api/streams";

    interface Props {
        open: boolean;
        onClose: () => void;
        onCreated: () => void;
    }

    let { open, onClose, onCreated }: Props = $props();

    let form = $state<StreamInputParams>({
        name: "",
        stream_url: "",
    });
    let loading = $state(false);
    let error = $state("");

    function resetForm() {
        form = {
            name: "",
            stream_url: "",
        };
        error = "";
    }

    function close() {
        if (loading) return;
        resetForm();
        onClose();
    }

    async function handleSubmit(event: SubmitEvent) {
        event.preventDefault();

        if (loading) return;

        loading = true;
        error = "";

        try {
            await createStream(form);
            resetForm();
            onCreated();
        } catch (err) {
            error =
                "Failed to create station. Please check your input and try again.";
            console.error(err);
        } finally {
            loading = false;
        }
    }
</script>

{#if open}
    <div
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
        role="presentation"
        onclick={(e) => {
            if (e.target === e.currentTarget) close();
        }}
    >
        <section
            class="w-full max-w-lg border border-zinc-500 bg-stone-800 p-3"
        >
            <div class="mb-6 flex items-center justify-between">
                <h2 id="station-modal-title" class="text-xl font-semibold">
                    Add station
                </h2>
                <button
                    type="button"
                    onclick={close}
                    disabled={loading}
                    aria-label="Close modal"
                    class="rounded p-2 hover:bg-stone-600"
                >
                    ✕
                </button>
            </div>

            <form onsubmit={handleSubmit} class="space-y-5">
                <div>
                    <label
                        for="station-name"
                        class="mb-1 block text-sm font-medium"
                    >
                        Station name
                    </label>
                    <input
                        id="station-name"
                        type="text"
                        bind:value={form.name}
                        required
                        maxlength="255"
                        placeholder="e.g. BBC World Service"
                        class="w-full border border-zinc-500 px-3 py-2 outline-none focus:border-zinc-300 focus:ring-2 focus:ring-zinc-300/20"
                    />
                </div>

                <div>
                    <label
                        for="stream-url"
                        class="mb-1 block text-sm font-medium"
                    >
                        Stream URL
                    </label>
                    <input
                        id="stream-url"
                        type="url"
                        bind:value={form.stream_url}
                        required
                        placeholder="https://example.com/stream.mp3"
                        class="w-full border border-zinc-500 px-3 py-2 outline-none focus:border-zinc-300 focus:ring-2 focus:ring-zinc-300/20"
                    />
                </div>

                {#if error}
                    <p role="alert" class="text-sm text-red-600">
                        {error}
                    </p>
                {/if}

                <div class="flex justify-end gap-3 pt-2">
                    <button
                        type="button"
                        onclick={close}
                        disabled={loading}
                        class=" border border-zinc-500 hover:bg-stone-600 px-4 py-2 text-sm"
                    >
                        Cancel
                    </button>

                    <button
                        type="submit"
                        disabled={loading}
                        class="border border-zinc-500
                        bg-stone-700 hover:bg-stone-600 px-4 py-2 text-sm font-medium text-white disabled:opacity-50"
                    >
                        {loading ? "Creating..." : "Create station"}
                    </button>
                </div>
            </form>
        </section>
    </div>
{/if}
