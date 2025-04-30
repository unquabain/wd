package util

func EarliestNonRecurring(input []rune) rune {
  occurrances := make(map[rune]bool)
  for _, r := range input {
    _, b := occurrances[r]
    occurrances[r] = b
  }

  for _, r := range input {
    if !occurrances[r] {
      return r
    }
  }
  return 0
}
