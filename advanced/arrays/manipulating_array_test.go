package arrays

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
)

// TODO: read https://go.dev/blog/slices
// TODO: add slices.Concat
// TODO: add slices.Insert
// TODO: add slices.Compact
// TODO: add slices.Replace
// TODO: add slices.Compare
// TODO: add slices.Repeat

func TestUsingClone(t *testing.T) {
	chars := []byte{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'}

	chars2 := slices.Clone(chars)

	fmt.Println("chars2", chars2, chars)

	if chars[1] != chars2[1] {
		t.Error("should be different")
	}

	// not same reference and underline array
	if &chars[1] == &chars2[1] {
		t.Error("should be equal")
	}
}

func TestUsingClear(t *testing.T) {
	chars := []byte{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'}
	// len = 2, cap == len(chars)
	clear(chars[1:3])

	fmt.Println("chars", chars, cap(chars), len(chars))

	if chars[1] != 0 {
		t.Error("should be cleared")
	}
}

func TestUsingClip(t *testing.T) {
	chars := []byte{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'}
	// len = 2, cap == len(chars)
	chars = chars[2:4]

	size := cap(chars)
	fmt.Println("chars", cap(chars))

	chars = slices.Clip(chars)

	if size == cap(chars) {
		t.Error("should be different", size)
	}
}

func TestUsingMake(t *testing.T) {
	t.Run("should instantiate the slice with cap==len", func(t *testing.T) {
		size := 5
		nums := make([]int, size)

		if len(nums) != size || cap(nums) != size {
			t.Error("cap should be greater since a element was removed from length but not from cap")
		}

		for _, item := range nums {
			// make instantiate the array with all zeroes
			if item != 0 {
				t.Error("all elmement should be zero")
			}
		}
	})

	t.Run("should instantiate the slice with cap!=len", func(t *testing.T) {
		size := 5
		nums := make([]int, size, 10)

		if len(nums) == cap(nums) {
			t.Error("cap should be different")
		}

		for _, item := range nums {
			// make instantiate the array with all zeroes
			if item != 0 {
				t.Error("all elmement should be zero")
			}
		}
	})
}

func TestUsingAppend(t *testing.T) {
	chars := []byte{}

	// remove the 2 element "c"
	chars = append(chars[:2], chars[3:]...)

	if len(chars) == cap(chars) {
		t.Error("cap should be greater since a element was removed from length but not from cap")
	}

	if bytes.Contains(chars, []byte{'c'}) {
		t.Error("should remove the c")
	}
}

func TestUsingDelete(t *testing.T) {
	chars := []byte{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'}

	// remove the 2 element "c"
	chars = slices.Delete(chars, 2, 3)

	if len(chars) == cap(chars) {
		t.Error("cap should be greater since a element was removed from length but not from cap")
	}

	if bytes.Contains(chars, []byte{'c'}) {
		t.Error("should remove the c")
	}
}

func TestUsingSubSlice(t *testing.T) {
	t.Run("should reduce cap by start index when slicing from index 1", func(t *testing.T) {
		chars := []byte{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'}
		sub := chars[1:3]

		if string(sub) != "bc" {
			t.Error("should be bc")
		}

		// The cap is cap(sub) - 1
		if cap(sub) != 8 && len(sub) == 2 {
			t.Error("cap from sub-slice is not same from original slice")
		}
	})

	t.Run("should len and cap be the same when using third parameter limit", func(t *testing.T) {
		chars := []byte{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'}

		if cap(chars[1:3:3]) != len(chars[1:3:3]) {
			t.Error("cap from sub-slice is the exatly the subslice len")
		}
	})

	t.Run("Should create a new underline array", func(t *testing.T) {
		chars := []byte{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'}
		// creates a new slice pointing to same underline array
		chars2 := chars

		chars2[1] = 'x'

		// Same memory address pointer
		if &chars[1] != &chars2[1] {
			t.Error("should be equal")
		}

		chars = slices.Grow(chars, 50)

		fmt.Println("message", len(chars), cap(chars))

		chars[0] = 'z'

		if &chars[0] == &chars2[0] {
			t.Error("should be equal")
		}
	})
}

func TestUsingCopy(t *testing.T) {
	t.Run("Should move element on element to right", func(t *testing.T) {
		chars := []byte{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'}
		size := len(chars)

		// Append a space to add new item
		chars = append(chars, ' ')

		// Dest, source
		copy(chars[1:], chars)

		if size == len(chars) {
			t.Error("The size is equal")
		}
	})
}
