package lockers_test

import (
	"testing"

	lockers "parcel_lockers"
)

func quote(t *testing.T, parcel lockers.Dimensions) string {
	t.Helper()
	got, err := lockers.Quote(parcel)
	if err != nil {
		t.Fatalf("Quote(%v): %v", parcel, err)
	}
	return got
}

func TestALetterSizedParcelGoesInAnExtraSmallLocker(t *testing.T) {
	if got, want := quote(t, lockers.Dimensions{WidthCm: 22, HeightCm: 3, DepthCm: 31}), "Extra small locker: £1.99"; got != want {
		t.Errorf("Quote = %q, want %q", got, want)
	}
}

func TestAFlatParcelGoesInASmallLocker(t *testing.T) {
	if got, want := quote(t, lockers.Dimensions{WidthCm: 30, HeightCm: 8, DepthCm: 40}), "Small locker: £2.99"; got != want {
		t.Errorf("Quote = %q, want %q", got, want)
	}
}

func TestADeeperParcelGoesInAMediumLocker(t *testing.T) {
	if got, want := quote(t, lockers.Dimensions{WidthCm: 30, HeightCm: 15, DepthCm: 40}), "Medium locker: £3.99"; got != want {
		t.Errorf("Quote = %q, want %q", got, want)
	}
}

func TestABulkyParcelGoesInALargeLocker(t *testing.T) {
	if got, want := quote(t, lockers.Dimensions{WidthCm: 35, HeightCm: 30, DepthCm: 50}), "Large locker: £5.49"; got != want {
		t.Errorf("Quote = %q, want %q", got, want)
	}
}

func TestAParcelExactlyTheSizeOfALockerFits(t *testing.T) {
	if got, want := quote(t, lockers.Dimensions{WidthCm: 40, HeightCm: 10, DepthCm: 60}), "Small locker: £2.99"; got != want {
		t.Errorf("Quote = %q, want %q", got, want)
	}
}

func TestRefusesParcelsTooBigForAnyLocker(t *testing.T) {
	if _, err := lockers.Quote(lockers.Dimensions{WidthCm: 80, HeightCm: 80, DepthCm: 80}); err == nil {
		t.Error("Quote for an 80cm cube succeeded, want an error")
	}
}

func TestThereIsNoPriceForAnUnknownSize(t *testing.T) {
	if _, err := lockers.Price("XXL"); err == nil {
		t.Error(`Price("XXL") succeeded, want an error`)
	}
}
