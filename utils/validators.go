package utils

import (
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/kayprogrammer/socialnet-v4/ent/reaction"
)

// Validates if a date has a correct format (ISO8601)
func DateValidator(fl validator.FieldLevel) bool {
	inputTimeString := fl.Field().String()
	_, err := time.Parse(time.RFC3339, inputTimeString)
	return err == nil
}

// Validates if a reaction value is the correct one
func ReactionTypeValidator(fl validator.FieldLevel) bool {
	reactionValue, ok := fl.Field().Interface().(reaction.Rtype)
	if !ok {
		return false
	}
	switch reactionValue {
	case reaction.RtypeLIKE, reaction.RtypeLOVE, reaction.RtypeHAHA, reaction.RtypeWOW, reaction.RtypeSAD, reaction.RtypeANGRY:
		return true
	}
	return false // Error. Value doesn't match the required
}

// Validates if a file type is accepted
func FileTypeValidator(fl validator.FieldLevel) bool {
	fileType, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}
	_, found := ImageExtensions[fileType]
	return found
}

func ValidateUUID(fl validator.FieldLevel) bool {
	value, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}

	_, err := uuid.Parse(value)
	return err == nil
}

func DistinctField(fl validator.FieldLevel) bool {
	usernamesToRemove, ok := fl.Field().Interface().([]string)
	if !ok {
		return false
	}

	// Create a map to store the elements of usernamesToRemove
	elementsMap := make(map[string]bool)

	parent := fl.Parent()
	if !parent.IsValid() {
		return true
	}

	usernamesToAddField := parent.FieldByName("UsernamesToAdd")
	if !usernamesToAddField.IsValid() {
		return true
	}

	usernamesToAdd, ok := usernamesToAddField.Interface().(*[]string)
	if !ok || usernamesToAdd == nil {
		return true
	}

	// Populate the map with elements from usernamesToRemove
	for _, elem := range usernamesToRemove {
		elementsMap[elem] = true
	}

	// Check if any element from usernamesToAdd is present in the map
	for _, elem := range *usernamesToAdd {
		if elementsMap[elem] {
			return false
		}
	}

	return true
}
