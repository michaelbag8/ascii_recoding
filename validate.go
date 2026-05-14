package main

import (
	"errors"
	"fmt"
)

func ValidateBanner(banner map[rune][]string) error {
	if banner == nil {
		return errors.New("empty file")
	}
	if len(banner) != 95 {
		return errors.New("invalid banner")
	}
	for r := rune(32); r <= 126; r++ {
		if _, ok := banner[r]; !ok {
			return fmt.Errorf("error: invalid character %v", string(r))
		}
		if len(banner[r]) != 8{
			return fmt.Errorf("error: invalid character %v", string(r))
		}
	}
	return nil
}
