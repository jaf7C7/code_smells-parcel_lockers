package lockers

type Dimensions struct {
	WidthCm, HeightCm, DepthCm int
}

var maxDimensions = map[string]Dimensions{
	"XS": {WidthCm: 25, HeightCm: 5, DepthCm: 35},
	"S":  {WidthCm: 40, HeightCm: 10, DepthCm: 60},
	"M":  {WidthCm: 40, HeightCm: 20, DepthCm: 60},
	"L":  {WidthCm: 40, HeightCm: 40, DepthCm: 60},
}

func Fits(size string, parcel Dimensions) bool {
	limit := maxDimensions[size]
	return parcel.WidthCm <= limit.WidthCm &&
		parcel.HeightCm <= limit.HeightCm &&
		parcel.DepthCm <= limit.DepthCm
}

func SmallestFit(parcel Dimensions) (string, bool) {
	for _, size := range sizes {
		if Fits(size, parcel) {
			return size, true
		}
	}
	return "", false
}
