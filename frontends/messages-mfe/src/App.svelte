<script lang="ts">
  import ChatView from './components/ChatView.svelte';
  import type { Writable } from 'svelte/store';
  
  let { authPropsStore = null } = $props<{ authPropsStore: Writable<any> | null }>();
  
  let authProps = $derived(authPropsStore ? $authPropsStore : {});
</script>

<main class="absolute inset-0 flex flex-col bg-background text-foreground overflow-hidden">
  {#if authProps}
    <ChatView {authProps} />
  {/if}
</main>
