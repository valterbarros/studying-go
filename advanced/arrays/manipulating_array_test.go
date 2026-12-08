package arrays

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
)

func TestUsingRepeat(t *testing.T) {
	t.Run("should repeat 3 times a slice", func(t *testing.T) {
		nums := []int{0, 1, 2, 3, 4, 5}
		size := len(nums)

		// repeat nums two times and return a merged of both
		nums = slices.Repeat(nums, 3)

		fmt.Println("len(nums)", len(nums), size, size*3)

		if size*3 != len(nums) {
			t.Error("the size should grow 3 times")
		}
	})

	t.Run("Should instantiate values with fixed value", func(t *testing.T) {
		nums := slices.Repeat([]byte{' '}, 20)

		if len(nums) != 20 {
			t.Error("the size should grow 20 times")
		}
	})
}

func TestUsingCompact(t *testing.T) {
	nums := []int{0, 1, 1, 1, 1, 1, 2, 3, 4, 5}
	size := cap(nums)

	nums = slices.Compact(nums)
	expected := []int{0, 1, 2, 3, 4, 5}

	if slices.Compare(nums, expected) != 0 {
		t.Error("should be different")
	}

	// Keeps same capacity
	if cap(nums) != size {
		t.Error("should decrease the array size since duplicated was removed")
	}
}

func TestUsingConcat(t *testing.T) {
	nums := []int{0, 1, 2, 3, 4, 5}
	nums2 := []int{-1, -2, -3, -4, -5}

	merged := slices.Concat(nums, nums2)

	if len(merged) != len(nums)+len(nums2) {
		t.Error("the merged should have len summed")
	}
}

func TestUsingInsert(t *testing.T) {
	nums := make([]int, 10)
	nums = slices.Insert(nums, 1, 10)

	if nums[1] != 10 {
		t.Error("the 1 element should me moved")
	}
}

func TestUsingReplace(t *testing.T) {
	t.Run("should replace elements", func(t *testing.T) {
		chars := []byte{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'}

		// range 2:3 "c" replace by x and y
		chars = slices.Replace(chars, 2, 3, 'z', 'x')

		if chars[2] != 'z' {
			t.Error("should have inserted the z element")
		}
	})

	t.Run("should insert element at specific place", func(t *testing.T) {
		nums := []int{1, 2, 5}

		// insert 3,4 at 2 and move elements to right
		nums = slices.Replace(nums, 2, 2, 3, 4)

		if nums[2] != 'z' {
			t.Error("should have inserted the z element")
		}
	})
}

func TestUsingClone(t *testing.T) {
	chars := []byte{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'}

	chars2 := slices.Clone(chars)

	if chars[1] != chars2[1] {
		t.Error("should be different because element 1 was moved")
	}

	// not same reference and underline array
	if &chars[1] == &chars2[1] {
		t.Error("element 1 is equal but as is a new array pointers are different")
	}
}

func TestUsingClear(t *testing.T) {
	chars := []byte{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'}
	// len = 2, cap == len(chars)
	clear(chars[1:3])

	if chars[1] != 0 {
		t.Error("the 1 element should be removed")
	}
}

func TestUsingClip(t *testing.T) {
	chars := []byte{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'}
	// len = 2, cap == len(chars)
	chars = chars[2:4]

	size := cap(chars)

	chars = slices.Clip(chars)

	if size == cap(chars) {
		t.Error("the cap was removed with Clip", size)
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
	// The Capacity field is equal to the length of the underlying array,
	// minus the index in the array of the first element of the slice.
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

	t.Run("Should create a new underlying array", func(t *testing.T) {
		chars := []byte{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'}
		// creates a new slice pointing to same underlying array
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
			t.Error("as underlyne array was created pointers should be different")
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
			t.Error("The copy should grow the slice")
		}
	})
}
