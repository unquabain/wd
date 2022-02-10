package main

type Scores map[rune]int
func (s Scores) Update(word Word) {
  for _, l := range word {
    s[l.rune]++
  }
}

// Score gives a numeric score to the word based on how common its letters
// are. Each letter is counted only once, so a higher score goes to words
// that don't have repeated letters.
//
// The algorithm doesn't take into account the position of the letters, and
// could be improved by, e.g., giving a higher score to words with an 'E' at
// the end, if that is the most common place 'E's are found.
func (s Scores) Score(word Word) int {
  var score int
  seen := make(map[rune]bool)
  for _, l := range word {
    if seen[l.rune] {
      continue
    }
    seen[l.rune] = true
    score += s[l.rune]
  }
  return score
}
