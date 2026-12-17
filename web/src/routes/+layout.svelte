<script lang="ts">
    import {
        LayoutDashboard,
        Radio,
        CalendarDays,
        Library,
    } from "@lucide/svelte";
    import { setContext } from "svelte";

    import "./layout.css";
    import favicon from "#lib/assets/favicon.svg";
    import type { LayoutProps } from "./$types";

    let { children }: LayoutProps = $props();
    let activePage = $state("Dashboard");

    const navigation = [
        { name: "Dashboard", icon: LayoutDashboard },
        { name: "Stations", icon: Radio },
        { name: "Schedules", icon: CalendarDays },
        { name: "Recordings", icon: Library },
    ];

    setContext("activePage", {
        get value() {
            return activePage;
        },
        set value(page: string) {
            activePage = page;
        },
    });
</script>

<svelte:head>
    <link rel="icon" href={favicon} />
</svelte:head>

<div class="min-h-screen flex">
    <aside class="w-64 text-white flex flex-col bg-stone-800">
        <div class="px-6 py-5">
            <div class="flex items-center gap-3">
                <Radio size={18} />
                <span class="text-lg font-semibold">
                    Internet Radio Recorder
                </span>
            </div>
        </div>

        <nav class="flex-1 p-4 space-y-1">
            {#each navigation as item}
                <button
                    onclick={() => (activePage = item.name)}
                    class="group flex h-11 items-center gap-3 w-full px-3
                         border border-zinc-500
                         bg-stone-700 hover:bg-stone-600
                         text-sm font-semibold"
                >
                    <span
                        class="h-6 w-1 rounded-sm
                        {activePage === item.name
                            ? 'bg-amber-400'
                            : 'bg-amber-950'}"
                    >
                    </span>
                    <item.icon size={18} />
                    {item.name}
                </button>
            {/each}
        </nav>
    </aside>
    {@render children()}
</div>
