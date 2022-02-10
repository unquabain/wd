package main

type Scores map[rune]int
func (s Scores) Update(word Word) {
  for _, l := range word {
    s[l.rune]++
  }
}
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

