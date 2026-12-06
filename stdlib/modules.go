package stdlib

import "embed"

//go:embed *.nik
var modules embed.FS

// ReadFile reads a bundled Nikium standard library module.
func ReadFile(name string) ([]byte, error) {
	return modules.ReadFile(name)
}
