<script lang="ts">
  let count: number = 0; // clicks
  $: doubled = count * 2;
</script>

{#if count < 10}
  <button on:click={() => (count += 1)}>Clicked {count} times</button>
{:else}
  <p>Twice that is {doubled}.</p>
{/if}

<style>
  button {
    color: #0969da;
  }
</style>
