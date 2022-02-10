package main

type Alphabet [26]*Letter
func NewAlphabet() Alphabet {
  var a Alphabet
  for i := range a {
    a[i] = &Letter{rune: 'A' + rune(i)}
  }
  return a
}

func (a Alphabet) GetWord(letters [5]rune) Word {
  var word Word
  for i, r := range letters {
    if r < 'A' || r > 'Z' {
      panic(r)
    }
    word[i] = a[r - 'A']
  }
  return word
}

func (a Alphabet) MustHaveLetters() []*Letter {
  mhl := make([]*Letter, 0, len(a))
  for i, l := range a {
    if l.LetterStatus > 0 {
      mhl = append(mhl, a[i])
    }
  }
  return mhl
}

