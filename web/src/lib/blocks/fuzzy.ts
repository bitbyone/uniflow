// Finding by letters in order, some left out and accents aside: "jkvy" is
// "Jak vyvíjíme".
export interface Hit {
  score: number
  // Which characters of the text matched.
  at: number[]
}

const plain = (t: string) => [...t].map((c) => c.normalize('NFD')[0]!.toLowerCase())

// fuzzy is how well a text matches, best where the letters start words and
// touch; null when it does not.
export function fuzzy(query: string, text: string): Hit | null {
  const want = plain(query).filter((c) => !/\s/.test(c))
  const have = plain(text)
  if (!want.length) return { score: 0, at: [] }
  let best: Hit | null = null
  for (let start = have.indexOf(want[0]!); start >= 0; start = have.indexOf(want[0]!, start + 1)) {
    const at: number[] = []
    let score = 0
    let next = start
    // A jump that lands on no word's start.
    let loose = false
    for (const c of want) {
      const i = have.indexOf(c, next)
      if (i < 0) break
      const word = i === 0 || /[\s\-/._]/.test(have[i - 1]!)
      if (at.length && i !== next && !word) loose = true
      score += (at.length && i === next ? 4 : 0) + (word ? 3 : 0) - (i - next) * 0.3
      at.push(i)
      next = i + 1
    }
    // Letters strewn over a long name are no match.
    if (at.length < want.length || (loose && next - start > 2 * want.length + 2)) continue
    if (!best || score > best.score) best = { score, at }
  }
  return best
}
