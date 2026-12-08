package types

import (
	"testing"
)

type animal interface {
	Talk() string
}

type cat struct {
	name string
}

func (c cat) Talk() string {
	return "meow!"
}

type dog struct {
	name string
}

func (d dog) Talk() string {
	return "au au!"
}

func TestConcreteType(t *testing.T) {
	// start generic interface
	var a animal

	// assign to concrete type dog
	a = dog{}

	// It get an error because name is not part of animal signature
	// a.name
	// To use that we need type assert
	_, ok := a.(dog)

	if !ok {
		t.Error("It is not right type")
	}

	// It is not ok because a is a dog and go nows that
	_, ok2 := a.(cat)

	if ok2 {
		t.Error("It is impossible")
	}

	if a.Talk() != "au au!" {
		t.Error("It is not right talk")
	}
}
