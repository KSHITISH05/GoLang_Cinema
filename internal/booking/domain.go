// ── M2 STEP 1: The Booking type and our first sentinel error ──
// WHY: "domain" = the core ideas of the business (a booking, a seat), with no HTTP or Redis in it.
//      Handlers and stores will both use these types. (C++: a header with your core structs.)
// WHY: package booking: the folder is internal/booking, so the package is booking.
//      Other code will write booking.Booking and booking.ErrSeatAlreadyBooked.
// WHY: time.Time is Go's date+time type. ExpiresAt = when the 2-minute hold runs out.
// WHY: errors.New creates an error value with a message.
//      A "sentinel" error is one shared error value, declared once, that callers compare against:
//          if err == booking.ErrSeatAlreadyBooked { ... reply 409 Conflict ... }
//      (C++: like a named error code constant, e.g. enum Err { SeatAlreadyBooked }.)
// WHY: var (not const): Go constants can only be numbers, strings and bools; an error is a value.
// WHY: Error messages start lowercase and have no full stop; that's the Go convention.
package booking

import (
	"errors"
	"time"
)

// Booking is a seat held for a customer, with an expiration time.
type Booking struct{
	ID string `json:"id"`
	MovieID string `json:"movie_id"`
	SeatID string `json:"seat_id"`
	UserID string `json:"user_id"`
	Status string `json:"status"`
	ExpiresAt time.Time `json:"expires_at"`
}

// var, not const: Go constants can only be numbers, strings and bools. An error is a value, so it's a var.
var ErrSeatAlreadyBooked = errors.New("seat already booked")