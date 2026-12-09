package main

import (
	"fmt"

	"namntt/interface/cat"
	"namntt/interface/dog"
)

type Animal interface {
	Speak() string
	GetName() string
}

type AnimalPlus interface {
	Animal
	Eat() string
}

func MakeSound(a Animal) {
	fmt.Println(a.Speak())
}

func Introduce(a Animal) {
	fmt.Println(a.GetName())
}

func Eat(a AnimalPlus) {
	fmt.Println(a.Eat())
}

func main() {
	cho, err := dog.New("Ngu")
	if err != nil {
		panic((err))
	}
	MakeSound(cho)
	Introduce(cho)

	meo, err := cat.New("Oc cho")
	if err != nil {
		panic((err))
	}
	MakeSound(meo)
	Introduce(meo)

}
