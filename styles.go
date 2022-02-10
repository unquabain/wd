package main

import (
	"github.com/gdamore/tcell"
)

var StyleAbsent = tcell.
  StyleDefault.
  Foreground(tcell.ColorRed).
  Background(tcell.ColorBlack)
var StyleUnknown = tcell.
  StyleDefault.
  Dim(true).
  Background(tcell.ColorDefault).
  Foreground(tcell.ColorDefault)
var StylePresent = tcell.
  StyleDefault.
  Bold(true).
  Foreground(tcell.ColorWhite).
  Background(tcell.ColorYellow)
var StyleFound = tcell.
  StyleDefault.
  Bold(true).
  Foreground(tcell.ColorWhite).
  Background(tcell.ColorGreen)
var StyleError = tcell.
  StyleDefault.
  Bold(true).
  Foreground(tcell.ColorWhite).
  Background(tcell.ColorRed)

