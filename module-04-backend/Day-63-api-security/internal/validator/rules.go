package validator

import "regexp"

var PhoneRx = regexp.MustCompile(`^0[79][0-9]{8}$`)

const MaxOrderSantim = 5_000_00
