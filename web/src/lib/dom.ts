// Reading values off Web Awesome's form elements in event handlers.
export const value = (e: Event) => (e.currentTarget as HTMLInputElement).value
export const values = (e: Event) => (e.currentTarget as unknown as { value: string[] }).value
export const checked = (e: Event) => (e.currentTarget as HTMLInputElement).checked
// A dialog's wa-after-hide handler: the select dropdowns inside it send
// the same event up, and closing one must not close the dialog.
export const onClosed = (f: () => void) => (e: Event) => {
  if (e.target === e.currentTarget) f()
}
