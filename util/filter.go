package util

type Filterable interface {
  Len() int
  Swap(i, j int)
  Filter(i int) bool
}

func Filter(f Filterable) int {
  var part int
  l := f.Len()
  for i := 0; i < l; i++ {
    if f.Filter(i) {
      f.Swap(part, i)
      part++
    }
  }
  return part
}
