package main

type Letter struct {
  rune
  LetterStatus
}

type Word [5]*Letter
func (w Word) Copy() Word {
  var theCopy Word
  for i, l := range w {
    theCopy[i] = &Letter{rune: l.rune, LetterStatus: l.LetterStatus}
  }
  return theCopy
}
func (w Word)String() string {
  ra := make([]rune, 5)
  for i, l := range w {
    ra[i] = l.rune
  }
  return string(ra)
}

