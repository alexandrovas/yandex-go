package main

import "fmt"

type Slice[T any] []T

func (s *Slice[T]) Filter(allow func(e T) bool) *Slice[T] {
	var res Slice[T]
	for _, v := range *s {
		if allow(v) {
			res = append(res, v)
		}
	}
	*s = res
	return s
}

func isEven(i int) bool {
	return i%2 == 0
}

func main() {
	list := Slice[int]{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Println(list.Filter(isEven))
}
