package samples

import (
	"fmt"
)

// begin
func testingDefer() int {
	// defer is used to run that as last function
	// If run many defer functions, they will be stacked and runned in reverse order
	defer func() {
		fmt.Println("\ndefer fn, use it to clear data")
	}()
	return 1
}

func recoverFunc() {
	// The `r` variable from recover will return the error
	if r := recover(); r != nil {
		fmt.Println("\n\napp was recovered from recoverFunc", r)
	}
}

// ### Init functio
// this function run before main fn used to start resource etc
func init() {
	fmt.Println("runned at init and before main")
}

// end

type FunctionsType struct{}

func (ff FunctionsType) Run() {
	// ### defer keyword

	// defer is used to run that as last function, that is executed before a return from function

	fmt.Println("Testing return: ", testingDefer())

	// output:
	// defer fn, use it to clear data
	// Testing return:  1

	// ### More examples and function capabilities

	// functions are first class citizens in go
	// and can be used just like any other var
	var f = func(text string) string {
		return text
	}
	fmt.Println(f("Hey Jude!"))

	// function can have multi returns
	locale := func() (string, string) {
		return "!Ola! Cabron!", "Hello man"
	}
	esMx, ptBR := locale()
	fmt.Println(esMx, ptBR)

	// Go has shurtcut? yes

	shurt := func() bool {
		fmt.Println("shurt")

		return true
	}
	if true && shurt() {
		fmt.Println("shurtcut")
	}

	// It is possible to create function with named return
	named := func(n1, n2 int) (sum int, sub int) {
		sum = n1 + n2
		sub = n1 - n2
		// note for return with no clause
		return
	}

	sum, sub := named(1, 2)

	fmt.Println("sum and sub: ", sum, sub)

	// It is possible to pass n parameters
	parameters := func(nums ...int) {
		for _, n := range nums {
			fmt.Printf("nums: %d ", n)
		}
	}
	parameters(1, 2, 3)
	// it is possible to call that with array
	parameters([]int{3, 2, 1}...)

	// panic and recover
	recoverFunc := func() {
		if r := recover(); r != nil {
			// r is the error
			fmt.Println("\n\napp was recovered from recoverFunc", r)
		}
	}

	// ### Panic and recover

	// In some manner it is similar to try...catch, defer + recover is basically a catch
	// [update] it is not a good practice to use recover in cases when error is returned as a normal value
	// like `_, err := os.ReadFile` in those cases is better to use just `if err != nil` check

	// It will cause a panic

	// > To force a panic we can call `panic("error here")`

	funcWillPanic := func() int {
		defer recoverFunc()
		// trying to acess a index out of bound
		return []int{1, 2, 3}[50]
	}

	// not Panic because the recover inside defer fn
	funcWillPanic()

	// ### Closure
	// Closure basically is used to "save" vars from outer functions and acess on a inner function
	closure := func(name string) func() { // in that specific case it is using the arg var
		hello := func() {
			fmt.Println("hello " + name)
		}

		return hello
	}

	outer := closure("valter")
	outer()
}
