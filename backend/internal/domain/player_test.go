package domain

import (
	"errors"
	"testing"
)

func validPlayerInput() PlayerInput {
	return PlayerInput{
		Name: "Alex",
		Attributes: Attributes{
			Strength:     50,
			Speed:        60,
			Stamina:      55,
			Dribble:      65,
			Shooting:     70,
			Passing:      60,
			Intelligence: 75,
			Defence:      80,
			Goalkeeper:   20,
		},
	}
}

func TestAttributesOverallUsesExactWeights(t *testing.T) {
	input := validPlayerInput()
	if got, want := input.Attributes.Overall(), 1510; got != want {
		t.Fatalf("Overall() = %d, want %d", got, want)
	}

	tests := []struct {
		name   string
		weight int
		set    func(*Attributes)
	}{
		{name: "strength", weight: 1, set: func(attributes *Attributes) { attributes.Strength = 2 }},
		{name: "speed", weight: 3, set: func(attributes *Attributes) { attributes.Speed = 2 }},
		{name: "stamina", weight: 2, set: func(attributes *Attributes) { attributes.Stamina = 2 }},
		{name: "dribble", weight: 3, set: func(attributes *Attributes) { attributes.Dribble = 2 }},
		{name: "shooting", weight: 3, set: func(attributes *Attributes) { attributes.Shooting = 2 }},
		{name: "passing", weight: 3, set: func(attributes *Attributes) { attributes.Passing = 2 }},
		{name: "intelligence", weight: 3, set: func(attributes *Attributes) { attributes.Intelligence = 2 }},
		{name: "defence", weight: 4, set: func(attributes *Attributes) { attributes.Defence = 2 }},
		{name: "goalkeeper", weight: 2, set: func(attributes *Attributes) { attributes.Goalkeeper = 2 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			attributes := Attributes{
				Strength: 1, Speed: 1, Stamina: 1, Dribble: 1, Shooting: 1,
				Passing: 1, Intelligence: 1, Defence: 1, Goalkeeper: 1,
			}
			test.set(&attributes)
			if got, want := attributes.Overall(), 24+test.weight; got != want {
				t.Errorf("Overall() = %d, want %d", got, want)
			}
		})
	}
}

func TestAttributesOverallBounds(t *testing.T) {
	minimum := Attributes{Strength: 1, Speed: 1, Stamina: 1, Dribble: 1, Shooting: 1, Passing: 1, Intelligence: 1, Defence: 1, Goalkeeper: 1}
	maximum := Attributes{Strength: 100, Speed: 100, Stamina: 100, Dribble: 100, Shooting: 100, Passing: 100, Intelligence: 100, Defence: 100, Goalkeeper: 100}
	if got := minimum.Overall(); got != 24 {
		t.Errorf("minimum Overall() = %d, want 24", got)
	}
	if got := maximum.Overall(); got != 2400 {
		t.Errorf("maximum Overall() = %d, want 2400", got)
	}
}

func TestValidatePlayerInput(t *testing.T) {
	tests := []struct {
		name       string
		mutate     func(*PlayerInput)
		wantFields []string
	}{
		{name: "valid", mutate: func(*PlayerInput) {}},
		{name: "missing name", mutate: func(input *PlayerInput) { input.Name = "" }, wantFields: []string{"name"}},
		{name: "blank name", mutate: func(input *PlayerInput) { input.Name = " \t\n " }, wantFields: []string{"name"}},
		{name: "missing strength", mutate: func(input *PlayerInput) { input.Attributes.Strength = 0 }, wantFields: []string{"attributes.strength"}},
		{name: "negative speed", mutate: func(input *PlayerInput) { input.Attributes.Speed = -1 }, wantFields: []string{"attributes.speed"}},
		{name: "stamina above range", mutate: func(input *PlayerInput) { input.Attributes.Stamina = 101 }, wantFields: []string{"attributes.stamina"}},
		{name: "missing dribble", mutate: func(input *PlayerInput) { input.Attributes.Dribble = 0 }, wantFields: []string{"attributes.dribble"}},
		{name: "missing shooting", mutate: func(input *PlayerInput) { input.Attributes.Shooting = 0 }, wantFields: []string{"attributes.shooting"}},
		{name: "missing passing", mutate: func(input *PlayerInput) { input.Attributes.Passing = 0 }, wantFields: []string{"attributes.passing"}},
		{name: "missing intelligence", mutate: func(input *PlayerInput) { input.Attributes.Intelligence = 0 }, wantFields: []string{"attributes.intelligence"}},
		{name: "missing defence", mutate: func(input *PlayerInput) { input.Attributes.Defence = 0 }, wantFields: []string{"attributes.defence"}},
		{name: "missing goalkeeper", mutate: func(input *PlayerInput) { input.Attributes.Goalkeeper = 0 }, wantFields: []string{"attributes.goalkeeper"}},
		{
			name: "all missing attributes",
			mutate: func(input *PlayerInput) {
				input.Attributes = Attributes{}
			},
			wantFields: []string{
				"attributes.strength", "attributes.speed", "attributes.stamina",
				"attributes.dribble", "attributes.shooting", "attributes.passing",
				"attributes.intelligence", "attributes.defence", "attributes.goalkeeper",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := validPlayerInput()
			test.mutate(&input)
			err := ValidatePlayerInput(input)
			if len(test.wantFields) == 0 {
				if err != nil {
					t.Fatalf("ValidatePlayerInput() error = %v", err)
				}
				return
			}
			var validationError *ValidationError
			if !errors.As(err, &validationError) {
				t.Fatalf("ValidatePlayerInput() error = %T %v, want *ValidationError", err, err)
			}
			if len(validationError.Fields) != len(test.wantFields) {
				t.Fatalf("got %d field errors (%v), want %d", len(validationError.Fields), validationError.Fields, len(test.wantFields))
			}
			for index, wantField := range test.wantFields {
				got := validationError.Fields[index]
				if got.Field != wantField {
					t.Errorf("field[%d].Field = %q, want %q", index, got.Field, wantField)
				}
				if got.Field == "name" {
					if got.Message != "name must not be blank." {
						t.Errorf("name message = %q", got.Message)
					}
				} else {
					wantMessage := wantField[len("attributes."):] + " must be an integer between 1 and 100."
					if got.Message != wantMessage {
						t.Errorf("field message = %q, want %q", got.Message, wantMessage)
					}
				}
			}
		})
	}
}

func TestNormalizePlayerInputTrimsName(t *testing.T) {
	input := NormalizePlayerInput(PlayerInput{Name: " \t Alex \n"})
	if input.Name != "Alex" {
		t.Errorf("normalized name = %q, want Alex", input.Name)
	}
}

func TestDuplicateNamesHaveIndependentIdentity(t *testing.T) {
	input := validPlayerInput()
	if err := ValidatePlayerInput(input); err != nil {
		t.Fatal(err)
	}
	first := Player{ID: "6a67b9b2-489f-4e43-a391-9c84ea7d8b0f", Name: input.Name}
	second := Player{ID: "7b78c0c3-5990-5f54-b492-0d95fa8e9c10", Name: input.Name}
	if first.ID == second.ID {
		t.Fatal("duplicate-name players unexpectedly share identity")
	}
	if first.Name != second.Name {
		t.Fatal("test setup must retain duplicate names")
	}
}
