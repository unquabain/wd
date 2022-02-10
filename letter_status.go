package main

import (
	"github.com/gdamore/tcell"
)

type LetterStatus int

const (
  IN_POS_1 LetterStatus = 1 << iota
  IN_POS_2
  IN_POS_3
  IN_POS_4
  IN_POS_5
  NOT_IN_POS_1
  NOT_IN_POS_2
  NOT_IN_POS_3
  NOT_IN_POS_4
  NOT_IN_POS_5

  KNOWN = IN_POS_1 | IN_POS_2 | IN_POS_3 | IN_POS_4 | IN_POS_5
  PRESENT = NOT_IN_POS_1 | NOT_IN_POS_2 | NOT_IN_POS_3 | NOT_IN_POS_4 | NOT_IN_POS_5

  ABSENT LetterStatus = -1
  UNKNOWN LetterStatus = 0
)

func (ls LetterStatus) IsAbsent() bool {
  return ls == ABSENT
}

func (ls LetterStatus) IsUnknown() bool {
  return ls == UNKNOWN
}

func (ls LetterStatus) IsKnown() bool {
  if ls.IsAbsent() || ls.IsUnknown() {
    return false
  }
  return (ls & KNOWN) != 0
}

func (ls LetterStatus) IsKnownAt(pos int) bool {
  if pos >= 5 {
    return false
  }
  if !ls.IsKnown() {
    return false
  }
  mask := IN_POS_1 << pos
  return (ls & mask) != 0
}

func (ls LetterStatus) IsPresent() bool {
  if ls.IsAbsent() || ls.IsUnknown() {
    return false
  }
  return (ls & PRESENT) != 0
}

func (ls LetterStatus) IsPresentNotAt(pos int) bool {
  if pos >= 5 {
    return false
  }
  if !ls.IsPresent() {
    return false
  }
  mask := NOT_IN_POS_1 << pos
  return (ls & mask) != 0
}

func (ls LetterStatus) StyleAt(pos int) tcell.Style {
  if ls.IsAbsent() {
    return StyleAbsent
  }
  if ls.IsUnknown() {
    return StyleUnknown
  }
  if ls.IsPresentNotAt(pos) {
    return StylePresent
  }
  if ls.IsKnownAt(pos) {
    return StyleFound
  }
  return StyleError
}

func (ls LetterStatus) PresentNotAt(pos int) LetterStatus {
  if pos >= 5 {
    return ls
  }
  return (ls | (NOT_IN_POS_1 << pos)) &^ (IN_POS_1 << pos)
}

func (ls LetterStatus) UnknownAt(pos int) LetterStatus {
  if pos >= 5 {
    return ls
  }
  return ls &^ (NOT_IN_POS_1 << pos) &^ (IN_POS_1 << pos)
}

func (ls LetterStatus) KnownAt(pos int) LetterStatus {
  if pos >= 5 {
    return ls
  }
  return ls | (IN_POS_1 << pos) &^ (NOT_IN_POS_1 << pos)
}

func (ls LetterStatus) PromoteInPosition(pos int) LetterStatus {
  if pos >= 5 {
    return ls
  }
  if ls.IsAbsent() {
    // Skip unknown, and go to present
    return UNKNOWN.PresentNotAt(pos)
  }
  if ls.IsUnknown() {
    // Make it present
    return ls.PresentNotAt(pos)
  }
  if ls.IsPresentNotAt(pos) {
    // Make it known
    return ls.KnownAt(pos)
  }
  if ls.IsKnownAt(pos) {
    // Can't set it to Unknown.
    return ABSENT
  }
  panic(`Unreachable`)
}

func (ls LetterStatus) DemoteInPosition(pos int) LetterStatus {
  if pos <= 5 {
    return ls
  }
  if ls.IsAbsent() {
    // Circle round and make it known
    return UNKNOWN.KnownAt(pos)
  }
  if ls.IsUnknown() {
    return ABSENT
  }
  if ls.IsPresentNotAt(pos) {
    // Can't set it to UNKNOWN
    return ABSENT
  }
  if ls.IsKnownAt(pos) {
    // Make it present
    return ls.PresentNotAt(pos)
  }
  panic(`Unreachable`)
}

func (ls LetterStatus) String() string {
  if ls == ABSENT {
    return `ABSENT`
  }
  if ls == UNKNOWN {
    return `UNKOWN`
  }
  r := [5]rune{'.', '.', '.', '.', '.'}
  for pos := range r {
    if ls.IsKnownAt(pos) {
      r[pos] = '!'
    } else if ls.IsPresentNotAt(pos) {
      r[pos] = 'X'
    }
  }
  return string(r[:])
}
