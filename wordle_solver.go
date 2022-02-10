package main

import (
  "fmt"
  "math/rand"
  "time"
)

func getAnswers() *WordList {
  return NewWordList(answersFile)
}

func main() {
  rand.Seed(time.Now().UnixNano())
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

