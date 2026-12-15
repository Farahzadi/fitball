package domain

import (
	"fmt"
	"math"
	"strings"
)

// Attributes contains every required player rating. JSON numbers are decoded
// by the HTTP layer so missing and non-integer values become validation errors.
type Attributes struct {
	Strength     int `json:"strength"`
	Speed        int `json:"speed"`
	Stamina      int `json:"stamina"`
	Dribble      int `json:"dribble"`
	Shooting     int `json:"shooting"`
	Passing      int `json:"passing"`
	Intelligence int `json:"intelligence"`
	Defence      int `json:"defence"`
	Goalkeeper   int `json:"goalkeeper"`
}

type PlayerInput struct {
	Name       string     `json:"name"`
	Attributes Attributes `json:"attributes"`
}

type Player struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Attributes Attributes `json:"attributes"`
	Overall    float64    `json:"overall"`
}

type FieldError struct {
	Field   string
	Message string
}

type ValidationError struct {
	Fields []FieldError
}

func (err *ValidationError) Error() string {
	return "one or more player fields are invalid"
}

type attributeDefinition struct {
	name   string
	weight int
	value  func(Attributes) int
}

var attributeDefinitions = []attributeDefinition{
	{name: "strength", weight: 1, value: func(attributes Attributes) int { return attributes.Strength }},
	{name: "speed", weight: 3, value: func(attributes Attributes) int { return attributes.Speed }},
	{name: "stamina", weight: 2, value: func(attributes Attributes) int { return attributes.Stamina }},
	{name: "dribble", weight: 3, value: func(attributes Attributes) int { return attributes.Dribble }},
	{name: "shooting", weight: 3, value: func(attributes Attributes) int { return attributes.Shooting }},
	{name: "passing", weight: 3, value: func(attributes Attributes) int { return attributes.Passing }},
	{name: "intelligence", weight: 3, value: func(attributes Attributes) int { return attributes.Intelligence }},
	{name: "defence", weight: 4, value: func(attributes Attributes) int { return attributes.Defence }},
	{name: "goalkeeper", weight: 2, value: func(attributes Attributes) int { return attributes.Goalkeeper }},
}

// NormalizePlayerInput applies the storage rule shared by create and update.
func NormalizePlayerInput(input PlayerInput) PlayerInput {
	input.Name = strings.TrimSpace(input.Name)
	return input
}

func ValidatePlayerInput(input PlayerInput) error {
	fields := make([]FieldError, 0)
	if strings.TrimSpace(input.Name) == "" {
		fields = append(fields, FieldError{Field: "name", Message: "name must not be blank."})
	}
	for _, attribute := range attributeDefinitions {
		value := attribute.value(input.Attributes)
		if value < 1 || value > 10 {
			fields = append(fields, FieldError{
				Field:   "attributes." + attribute.name,
				Message: fmt.Sprintf("%s must be an integer between 1 and 10.", attribute.name),
			})
		}
	}
	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

// Overall returns the weighted average on a 1.0-10.0 scale, rounded half up.
func (attributes Attributes) Overall() float64 {
	weightedTotal := 0
	for _, attribute := range attributeDefinitions {
		weightedTotal += attribute.value(attributes) * attribute.weight
	}
	return math.Round(float64(weightedTotal)/24.0*10) / 10
}
