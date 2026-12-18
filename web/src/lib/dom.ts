// Reading values off Web Awesome's form elements in event handlers.
export const value = (e: Event) => (e.currentTarget as HTMLInputElement).value
export const checked = (e: Event) => (e.currentTarget as HTMLInputElement).checked
