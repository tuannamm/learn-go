package dog

import (
	"errors"
	"strings"
)

type Dog struct {
	Name string `json:"name"`
}

// constructor
func New(name string) (*Dog, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		return nil, errors.New("Name can not be empty")
	}

	return &Dog{
		Name: name,
	}, nil
}

func (c *Dog) GetName() string {
	return c.Name
}

func (c *Dog) Speak() string {
	return "gâu gâu"
}

func (c *Dog) Eat() string {
	return "An"
}
