<script lang="ts">
  // Who it is: a persona's emoji, or a person.
  import { emoji } from '#lib/format.ts'

  let { icon = '', person = false, small = false, title }: { icon?: string; person?: boolean; small?: boolean; title?: string } = $props()
</script>

<span class={['avatar', { small }]} {title}>{#if person}<wa-icon name="user"></wa-icon>{:else}{emoji(icon)}{/if}</span>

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
  .avatar wa-icon {
    font-size: 0.8rem;
  }
  .small {
    width: 22px;
    height: 22px;
    font-size: var(--uf-icon-s);
  }
</style>
