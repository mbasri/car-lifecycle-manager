package data

import (
	"fmt"
	"time"
	"errors"

	"github.com/google/uuid"
)

var (
	errConstructorEmpty = errors.New("constructor cannot be empty or less than 2 characters")
	errModelEmpty       = errors.New("model cannot be empty or less than 2 characters")
)

type Car struct {
	Id  string `json:"id"`
	Constructor string `json:"constructor"`
	Model string `json:"model"`
	CreationAt string `json:"creation_at"`
	LastUpdate string `json:"last_update"`
}

func NewCar(constructor string, model string) (*Car, error) {

	now := time.Now().Format("2006-01-02 15:04:05.000 -0700")

	if len(constructor) <= 1  {
		return nil, errConstructorEmpty
	}
	if len(model) <= 1 {
		return nil, errModelEmpty
	}

	c := &Car{
		Id: uuid.NewString(),
		Constructor: constructor,
		Model: model,
		CreationAt: now,
		LastUpdate: now,
	}

	return c, nil
}

func (c *Car) UpdateConstructor(constructor string) error {
	if len(constructor) <= 1  {
		return errConstructorEmpty
	}
	c.Constructor = constructor
	c.LastUpdate = time.Now().Format("2006-01-02 15:04:05.000 -0700")
	return nil
}

func (c *Car) UpdateModel(model string) error {
	if len(model) <= 1 {
		return errModelEmpty
	}
	c.Model = model
	c.LastUpdate = time.Now().Format("2006-01-02 15:04:05.000 -0700")
	return nil
}

func GetCar(id string) (*Car, error) {
	return &Car{}, nil
}

func (c *Car) Delete() error {
	return nil
}

func (c *Car)String() string {
	return fmt.Sprintf("Car: %s, Constructor: %s, Model: %s, CreationAt: %s, LastUpdate: %s", c.Id, c.Constructor, c.Model, c.CreationAt, c.LastUpdate)
}