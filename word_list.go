package main
import (
  _ "embed"
  "strings"
  "math/rand"
  "github.com/Unquabain/wordle_solver/util"
)
//go:embed data/answers.txt
var answersFile string

type WordList struct {
  list []Word
  Alphabet
  Scores
}

func (wl WordList) Len() int {
  return len(wl.list)
}

func (wl WordList) Swap(i, j int) {
  wl.list[i], wl.list[j] = wl.list[j], wl.list[i]
}

func (wl WordList) Filter(i int) bool {
  return wl.IsWordValid(wl.list[i])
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
  validTop := util.Filter(wl)
  wl.list = wl.list[:validTop]
  for _, word := range wl.list {
    scores.Update(word)
  }
  winners := make([]Word, 0)
  var winningScore int
  for _, word := range wl.list {
    score := scores.Score(word)
    if score > winningScore {
      winners = make([]Word, 1)
      winners[0] = word
      winningScore = score
    } else if score == winningScore {
      winners = append(winners, word)
    }
  }
  if len(winners) <= 0 {
    panic(`In the game of life, there are no winners. Also: in this game of Wordle.`)
  }
  return winners[rand.Intn(len(winners))]
}

