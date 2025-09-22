package lockers

import "fmt"

var labels = map[string]string{
	"XS": "Extra small",
	"S":  "Small",
	"M":  "Medium",
	"L":  "Large",
}

func Quote(parcel Dimensions) (string, error) {
	size, ok := SmallestFit(parcel)
	if !ok {
		return "", fmt.Errorf("parcel %dx%dx%dcm is too big for any locker",
			parcel.WidthCm, parcel.HeightCm, parcel.DepthCm)
	}
	pence, err := Price(size)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s locker: £%d.%02d", labels[size], pence/100, pence%100), nil
}
