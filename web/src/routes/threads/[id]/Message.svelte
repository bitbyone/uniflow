<script lang="ts">
  // One message of a thread: who wrote it, to whom, what, and the answers
  // a question of theirs may get.
  import { createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { q } from '#lib/queries.ts'
  import type { Message, Question } from '#lib/types.ts'
  import Answers from '#lib/ui/Answers.svelte'
  import Avatar from '#lib/ui/Avatar.svelte'

  let { message: m, question, onanswer }: { message: Message; question?: Question; onanswer: (question: Question, option: string) => void } = $props()

  const personas = createQuery(() => q.personas())
  const face = $derived(m.author.kind === 'agent' ? personas.data?.find((p) => p.name === m.author.name)?.face : '')
  const kinds: Record<string, string> = { handoff: 'Hands over', result: 'Hands back', note: 'Between agents' }
  // What every browser shows; anything else is there to save.
  const pictures = ['image/png', 'image/jpeg', 'image/gif', 'image/webp']
</script>

<article class={m.kind}>
  <Avatar icon={m.author.icon} {face} person={m.author.kind === 'human'} />
  <div class="grow">
    <header>
      <b>{m.author.display_name}</b>
      {#if m.to}<span class="quiet"><wa-icon name="arrow-right"></wa-icon></span><b>{m.to}</b>{/if}
      {#if m.kind}<span class="tag">{kinds[m.kind] ?? m.kind}</span>{/if}
      <span class="quiet tiny"><wa-relative-time date={m.created_at} sync></wa-relative-time></span>
    </header>
    <div class="text">{m.text}</div>
    {#each m.attachments ?? [] as a (a.id)}
      {#if pictures.includes(a.mime)}
        <img src={api.attachmentURL(a.id)} alt={m.text || a.name} />
      {:else}
        <a class="file small" href={api.attachmentURL(a.id)} download={a.name}><wa-icon name="paperclip"></wa-icon> {a.name} <wa-format-bytes class="quiet" value={a.size}></wa-format-bytes></a>
      {/if}
    {/each}
    {#if question && m.author.kind !== 'human'}
      {#if question.answered_at}
        <div class="answer quiet small"><wa-icon name="circle-check" class="ok"></wa-icon> answered by {question.answered_by}</div>
      {:else}
        <div class="answer"><Answers {question} {onanswer}><span class="quiet small">{question.options?.length ? 'or reply below' : 'reply below'}</span></Answers></div>
      {/if}
    {/if}
  </div>
</article>

<style>
  article {
    display: flex;
    gap: var(--wa-space-s);
    padding: var(--wa-space-s) var(--uf-card-pad);
    border-top: 1px solid var(--uf-line);
  }
  /* What agents say to each other is beside the talk with the person. */
  .note,
  .handoff,
  .result {
    background: var(--uf-sunken);
  }
  header {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-3xs) var(--uf-space-sm);
  }
  b {
    font-weight: var(--wa-font-weight-heading);
  }
  header wa-icon {
    font-size: 0.7em;
  }
  .text {
    margin-top: var(--wa-space-3xs);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
  img {
    display: block;
    max-width: 100%;
    margin-top: var(--wa-space-s);
    border-radius: var(--uf-radius-control);
    /* Diagrams are drawn for a light ground. */
    background: white;
  }
  .file {
    display: block;
    margin-top: var(--wa-space-s);
    overflow-wrap: anywhere;
  }
  .answer {
    margin-top: var(--wa-space-s);
  }
</style>
