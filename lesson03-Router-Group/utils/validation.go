package utils

import (
	"fmt"
	"regexp"
	"strconv"
	"uuid"
)

func ValidationRequied(fieldName string, value string) error {
	if value == "" {
		return fmt.Errorf("%s is required", fieldName)
	}

	return nil
}

func ValidationStringLenght(fieldName, value string, min, max int) error {
	if len(value) < min || len(value) > max {
		return fmt.Errorf("%s must between %d and %d", fieldName, min, max)
	}
	return nil
}

func ValidationRegex(fieldName, value string, regex *regexp.Regexp, errorMessage string) error {

	if !regex.MatchString(value) {
		return fmt.Errorf("%s %s", fieldName, errorMessage)
	}
	return nil
}

func ValidationPositiveInt(fieldName, Value string) (int, error) {
	v, err := strconv.Atoi(Value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number", fieldName)
	}

	if v <= 0 {
		return 0, fmt.Errorf("%s must be a positive", fieldName)
	}

	return v, err
}

func ValidationUuid(fieldName, value string) (uuid.UUID, error) {
	uuidValue, err := uuid.Parse(value)

	if err != nil {
		return uuid.Nil(), fmt.Errorf("%s must be a valid Uuid", fieldName)
	}

	return uuidValue, nil
}

func ValidationInlist(fieldName, value string, list map[string]bool) error {
	if !list[value] {
		return fmt.Errorf("%s must be one of: %v", fieldName, keys(list))
	}
	return nil
}

func keys(m map[string]bool) []string {
	k := []string{} //slice
	for key := range m {
		k = append(k, key)
	}
	return k
}
