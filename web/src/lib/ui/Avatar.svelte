<script lang="ts">
  // Who it is: a persona's face, or its emoji without one, or a person.
  import { emoji } from '#lib/format.ts'

  let { icon = '', face = '', person = false, small = false, large = false, title }: { icon?: string; face?: string; person?: boolean; small?: boolean; large?: boolean; title?: string } = $props()
</script>

{#if face && !person}
  <img class={['avatar', { small, large }]} src="/faces/{face}{small ? '-small' : ''}.svg" alt="" {title} />
{:else}
  <span class={['avatar', { small, large }]} {title}>{#if person}<wa-icon name="user"></wa-icon>{:else}{emoji(icon)}{/if}</span>
{/if}

<style>
  .avatar {
    display: grid;
    flex: none;
    place-items: center;
    width: var(--uf-avatar);
    height: var(--uf-avatar);
    border-radius: 50%;
    background: var(--uf-active-fill);
    color: var(--uf-active-text);
    font-size: 1rem;
    line-height: 1;
  }
  img.avatar {
    border-radius: 0;
    background: none;
  }
  .avatar wa-icon {
    font-size: 0.8rem;
  }
  .large {
    width: 44px;
    height: 44px;
    font-size: 1.4rem;
  }
  .small {
    width: 22px;
    height: 22px;
    font-size: var(--uf-icon-s);
  }
</style>
