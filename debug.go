package main

import (
  "log"
  "os"
)

var debugger *log.Logger
func Debugger() *log.Logger {
  if debugger != nil {
    return debugger
  }
  outfile, err :=
    os.OpenFile(
      `wordle_solver_debug.log`,
      os.O_WRONLY|os.O_CREATE|os.O_TRUNC,
      0644,
    )
  if err != nil {
    panic(err)
  }
  debugger = log.New(
    outfile,
    ``,
    0,
  )
  return debugger
}

func Debug(format string, args... interface{}) {
  Debugger().Printf(format, args...)
}
