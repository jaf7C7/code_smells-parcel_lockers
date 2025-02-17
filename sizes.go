package lockers

import "slices"

var sizes = []string{"S", "M"}

func Supported(size string) bool {
	return slices.Contains(sizes, size)
}
