package main

import (
  "fmt"
	"github.com/gdamore/tcell"
  "errors"
)

var (
  ErrQuit = errors.New(`Shutting Down`)
  ErrUserQuit = fmt.Errorf(`%w: Goodbye`, ErrQuit)
  ErrUserWon = fmt.Errorf(`Congratulations. %w`, ErrQuit)
  ErrUserLost = fmt.Errorf(`You Lost. %w`, ErrQuit)
)

type UIMovement int
const (
  MOVE_INVALID UIMovement = iota
  MOVE_UP
  MOVE_DOWN
  MOVE_RIGHT
  MOVE_LEFT
  MOVE_ENTER
)

type LetterResult int
const (
  LRAbsent LetterResult = iota
  LRPresent
  LRFound
)

func (lr LetterResult) Style() tcell.Style {
  switch lr {
  case LRAbsent:
    return StyleUnknown
  case LRPresent:
    return StylePresent
  case LRFound:
    return StyleFound
  default:
    return StyleError
  }
}

func (lr LetterResult) Status(pos int, ls LetterStatus) LetterStatus {
  switch lr {
  case LRAbsent:
    return ABSENT
  case LRPresent:
    return ls.PresentNotAt(pos)
  case LRFound:
    return ls.KnownAt(pos)
  default:
    return ABSENT
  }
}

type LetterSuggestion struct{
  *Letter
  LetterResult
}

type Suggestion[5]LetterSuggestion

func (s *Suggestion) FromWord(word Word) {
  for i, l := range word {
    (*s)[i].Letter = l
    (*s)[i].LetterResult = LRAbsent
  }
}

func (s Suggestion) IsWinner() bool {
  for _, ls := range s {
    if ls.LetterResult != LRFound {
      return false
    }
  }
  return true
}

type UI struct {
  tcell.Screen
  y int
  *WordList
}

func NewUI(wl *WordList) (*UI, error) {
  ui := new(UI)
  var err error
  ui.Screen, err = tcell.NewScreen()
  if err != nil {
    err = fmt.Errorf(`could not initialize UI: %w`, err)
    return nil, err
  }
  err = ui.Screen.Init()
  if err != nil {
    err = fmt.Errorf(`could not initialize UI: %w`, err)
    return nil, err
  }
  ui.Screen.SetStyle(tcell.StyleDefault.Foreground(tcell.ColorDefault).Background(tcell.ColorDefault))
  ui.Screen.Clear()
  ui.Screen.Sync()
  ui.WordList = wl
  return ui, nil
}

func (ui *UI) Close() {
  ui.Screen.Fini()
}

func (ui *UI) Print(x, y int, style tcell.Style, text string) int {
  for i, r := range []rune(text) {
    ui.Screen.SetContent(x + i, y, r, nil, style)
  }
  ui.Screen.Show()
  return len(text)
}

func (ui *UI) Printf(x, y int, style tcell.Style, format string, args... interface{}) int {
  text := fmt.Sprintf(format, args...)
  return ui.Print(x, y, style, text)
}

func (ui *UI) PrintPreamble() {
  var x, y int
  ui.Print(x, y, tcell.StyleDefault, `This is a Wordle Guesser. The word below is the statistically most likely word.`)
  y++
  ui.Print(x, y, tcell.StyleDefault, `Use the arrow keys to change the status of the letters.`)
  y++
  x += ui.Print(x, y, StyleUnknown, `X`)
  ui.Print(x, y, tcell.StyleDefault, ` The status of this letter is unknown.`)
  x, y = 0, y+1
  x += ui.Print(x, y, StylePresent, `X`)
  ui.Print(x, y, tcell.StyleDefault, ` This letter is in the word, but not at this position.`)
  x, y = 0, y+1
  x += ui.Print(x, y, StyleFound, `X`)
  ui.Print(x, y, tcell.StyleDefault, ` This letter is in the word, and at this position.`)
  x, y = 0, y+1
  ui.Print(x, y, tcell.StyleDefault, `Good Luck!`)
  ui.y = y+1
}

func (ui *UI) DisplaySuggestion(sug Suggestion) {
  for pos, lsug := range sug {
    ui.Screen.SetContent(pos, ui.y, lsug.Letter.rune, nil, lsug.LetterResult.Style())
  }
}

func (ui *UI) GetMovement() (UIMovement, error) {
  for {
    ev := ui.Screen.PollEvent()
    switch ev := ev.(type) {
    case *tcell.EventResize:
      ui.Screen.Sync()
    case *tcell.EventKey:
      key := ev.Key()
      switch key {
      case tcell.KeyEscape, tcell.KeyCtrlC:
        return MOVE_INVALID, ErrUserQuit
      case tcell.KeyEnter:
        return MOVE_ENTER, nil
      case tcell.KeyUp:
        return MOVE_UP, nil
      case tcell.KeyDown:
        return MOVE_DOWN, nil
      case tcell.KeyLeft:
        return MOVE_LEFT, nil
      case tcell.KeyRight:
        return MOVE_RIGHT, nil
      case tcell.KeyRune:
        // Respond to VI keys and WASD keys
        switch ev.Rune() {
        case 'k', 'w':
          return MOVE_UP, nil
        case 'j', 's':
          return MOVE_DOWN, nil
        case 'l', 'd', ' ':
          return MOVE_RIGHT, nil
        case 'h', 'a':
          return MOVE_LEFT, nil
        }
      }
    }
  }
}
func (ui *UI) GetAnyKey() {
  for {
    ev := ui.Screen.PollEvent()
    switch ev.(type) {
    case *tcell.EventResize:
      ui.Screen.Sync()
    case *tcell.EventKey:
      return
    }
  }
}

func (ui *UI) TakeTurn() error {
  var cursor int
  var sugg Suggestion
  word := ui.WordList.NextGuess() 
  (&sugg).FromWord(word) 
  for {
    ui.DisplaySuggestion(sugg)
    ui.Screen.ShowCursor(cursor, ui.y)
    ui.Screen.Show()
    movement, err := ui.GetMovement()
    if err != nil {
      return err
    }
    switch movement {
    case MOVE_INVALID:
      return fmt.Errorf(`invalid movement %v`)
    case MOVE_ENTER:
      ui.y++
      if sugg.IsWinner() {
        return ErrUserWon
      }
      for pos, ls := range sugg {
        word[pos].LetterStatus = ls.Status(pos, word[pos].LetterStatus)
      }
      return nil
    case MOVE_LEFT:
      if cursor > 0 {
        cursor--
      }
    case MOVE_RIGHT:
      if cursor < 4 {
        cursor++
      }
    case MOVE_DOWN:
      lr := sugg[cursor].LetterResult - 1
      if lr < 0 {
        lr = 2
      }
      sugg[cursor].LetterResult = lr
    case MOVE_UP:
      lr := sugg[cursor].LetterResult + 1
      if lr >= 3 {
        lr = 0
      }
      sugg[cursor].LetterResult = lr
    }
  }
}

func (ui *UI) GameLoop() error {
  ui.PrintPreamble()
  for {
    err := ui.TakeTurn()
    if err != nil {
      if errors.Is(err, ErrQuit) {
        style := tcell.StyleDefault
        if errors.Is(err, ErrUserWon) {
          style = StyleFound
        } else if errors.Is(err, ErrUserLost) {
          style = StyleError
        }
        ui.Printf(0, ui.y, style, `%v`, err)
        ui.GetAnyKey()
        return nil
      }
      ui.Printf(0, ui.y, StyleError, `%v`, err)
      return err
    }
  }
}
