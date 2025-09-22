package lockers

import "slices"

var sizes = []string{"XS", "S", "M", "L"}

func Supported(size string) bool {
	return slices.Contains(sizes, size)
}
