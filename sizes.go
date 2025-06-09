package lockers

import "slices"

var sizes = []string{"S", "M", "L"}

func Supported(size string) bool {
	return slices.Contains(sizes, size)
}
