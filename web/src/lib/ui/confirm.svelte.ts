// Asking the person before something that is not undone. One question is
// open at a time; Confirm.svelte, in the layout, shows it.
export interface Question {
  title: string
  // What comes of it, a line each; an empty one is left out.
  lines?: string[]
  // What the button does: "Delete", never "OK".
  label: string
  // It takes something away.
  danger?: boolean
}

export const asking = $state<{ now: (Question & { answer: (yes: boolean) => void }) | null }>({ now: null })

export function confirmed(q: Question): Promise<boolean> {
  asking.now?.answer(false)
  return new Promise((done) => {
    asking.now = {
      ...q,
      answer: (yes) => {
        asking.now = null
        done(yes)
      },
    }
  })
}
