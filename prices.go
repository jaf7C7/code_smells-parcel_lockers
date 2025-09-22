package lockers

import "fmt"

var pricePence = map[string]int{
	"XS": 199,
	"S":  299,
	"M":  399,
	"L":  549,
}

func Price(size string) (int, error) {
	if !Supported(size) {
		return 0, fmt.Errorf("no %q lockers", size)
	}
	return pricePence[size], nil
}
