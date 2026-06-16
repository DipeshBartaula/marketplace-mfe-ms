<script lang="ts">
  import ChatView from './components/ChatView.svelte';
  
  let { authProps = {} } = $props();
</script>

<main class="h-full w-full bg-background text-foreground">
  <ChatView {authProps} />
</main>
