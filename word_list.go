package main
import (
  _ "embed"
  "strings"
)
//go:embed data/answers.txt
var answersFile string

type WordList struct {
  list []Word
  Alphabet
  Scores
}

func NewWordList(data string) *WordList {
  wl := new(WordList)
  wl.Alphabet = NewAlphabet()
  lines := strings.Fields(data)
  wl.list = make([]Word, len(lines))
  for i, word := range lines {
    var raword [5]rune
    copy(raword[:], []rune(strings.ToUpper(word)))
    wl.list[i] = wl.Alphabet.GetWord(raword)
  }
  return wl
}

func (wl *WordList) IsLetterValid(pos int, letter *Letter) bool {
  if letter.IsKnownAt(pos) {
    return true
  }
  // No data. Automatically valid
  if letter.IsUnknown() {
    return true
  }
  // Letter doesn't appear in the word
  if letter.IsAbsent() {
    return false
  }
  // Letter appears in the word, but not at this position.
  if letter.IsPresent() || letter.IsKnown() {
    return !letter.IsPresentNotAt(pos)
  }
  return false
}

func (wl *WordList) IsWordValid(word Word) bool {
  mhl := wl.Alphabet.MustHaveLetters()
  uniqueLetters := make(map[*Letter]bool)

  // Each Letter must be valid
  for pos, letter := range word {
    if !wl.IsLetterValid(pos, letter) {
      return false
    }
    uniqueLetters[letter] = true
  }

  // It must have all the required letters
  for _, l := range mhl {
    if !uniqueLetters[l] {
      return false
    }
    // Known letters must be in the right spot.
    if ! l.IsKnown() {
      continue
    }
    // We have to allow for multiple instances of a letter.
    foundInRightSpot := false
    for pos, wl := range word {
      if wl == l && wl.IsKnownAt(pos) {
        foundInRightSpot = true
        break
      }
    }
    if !foundInRightSpot {
      return false
    }
  }
  return true
}

func (wl *WordList) NextGuess() Word {
  scores := make(Scores)
  candidates := make([]Word, 0, len(wl.list))
  for _, word := range wl.list {
    if wl.IsWordValid(word) {
      candidates = append(candidates, word)
      scores.Update(word)
    }
  }
  var winner Word
  var winningScore int
  for _, word := range candidates {
    score := scores.Score(word)
    if score > winningScore {
      winner = word
      winningScore = score
    }
  }
  return winner
}

