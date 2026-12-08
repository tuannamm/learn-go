package cat

import (
	"errors"
	"strings"
)

type Cat struct {
	Name string `json:"name"`
}

func New(name string) (*Cat, error) {

	name = strings.TrimSpace(name)

	if name == "" {
		return nil, errors.New("Name can not be empty")
	}
	return &Cat{
		Name: name,
	}, nil
}

func (c *Cat) GetName() string {
	return c.Name
}

func (c *Cat) Speak() string {
	return "meo meo"
}
