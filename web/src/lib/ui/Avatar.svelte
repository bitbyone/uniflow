<script lang="ts">
  // Who it is: a persona's face, or its emoji without one, or a person.
  import { emoji, faceURL, ownFace } from '#lib/format.ts'

  let { icon = '', face = '', person = false, tiny = false, small = false, large = false, title, slot }: {
    icon?: string
    face?: string
    person?: boolean
    tiny?: boolean
    small?: boolean
    large?: boolean
    title?: string
    // Where in a Web Awesome element around it.
    slot?: string
  } = $props()
</script>

{#if face && !person}
  <img class={['avatar', { tiny, small, large, own: ownFace(face) }]} src={faceURL(face, small || tiny)} alt="" {title} {...{ slot }} />
{:else}
  <span class={['avatar', { tiny, small, large }]} {title} {...{ slot }}>{#if person}<wa-icon name="user"></wa-icon>{:else}{emoji(icon)}{/if}</span>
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
  /* As round as the faces uniflow brings are drawn. */
  img.own {
    border-radius: 26.5%;
    object-fit: cover;
  }
  .avatar wa-icon {
    font-size: 0.8rem;
  }
  .large {
    width: var(--uf-avatar-l);
    height: var(--uf-avatar-l);
    font-size: 1.2rem;
  }
  .small {
    width: var(--uf-avatar-s);
    height: var(--uf-avatar-s);
    font-size: 0.65rem;
  }
  .tiny {
    width: var(--uf-avatar-xs);
    height: var(--uf-avatar-xs);
    font-size: 0.6rem;
  }
</style>
