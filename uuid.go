package main

import (
	"fmt"

	"github.com/google/uuid"
)

func util() {
	generatedUUID := uuid.NewString()
	fmt.Printf("Generated UUID string: %s\n", generatedUUID)

}
