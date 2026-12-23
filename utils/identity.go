package utils

import (
	"uuid"
)

func UUID() string {
	return uuid.NewV7().String()
}
