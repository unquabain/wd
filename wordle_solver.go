package main

import "fmt"

func getAnswers() *WordList {
  return NewWordList(answersFile)
}

func main() {
  wl := getAnswers()
  ui, err := NewUI(wl)
  if err != nil {
    fmt.Println(err)
    return
  }
  defer ui.Close()
  err = ui.GameLoop()
  if err != nil {
    fmt.Println(err)
  }
}

