// ── M3 STEP 1: The MemoryStore type and its constructor ──
// WHY: A store keeps bookings somewhere. This first one keeps them in RAM (a map).
//      In M7 we add a RedisStore that does the same job, so the rest of the code won't care which one it uses.
// WHY: Same folder → same package: this file is also "package booking", so it can use Booking directly
//      (no "booking." prefix, no import).
// WHY: map[string]Booking = a key → value table. Key = seat ID ("A1"), value = that seat's Booking.
//      (C++: std::unordered_map<std::string, Booking>.)
// WHY: bookings starts with a small b = private. Only code inside package booking can touch the map directly.
// WHY: Go has no constructors. By convention you write a func NewXxx that builds and returns one.
// WHY: It returns *MemoryStore (a pointer), so everyone shares ONE store instead of copies.
//      &MemoryStore{...} creates the value and gives back its address. (C++: like returning new MemoryStore{...},
//      but Go's garbage collector frees it, so there is no delete.)
// WHY: map[string]Booking{} creates an EMPTY map. A map you never create is nil, and writing to it panics (crashes).
package booking


// Part 1: type MemoryStore struct { ... }
// "Create a new type called MemoryStore, and here's what's inside it."
// It's the same idea as your Movie struct in M1. This one holds one field instead of four
type MemoryStore struct {
	bookings map[string]Booking
	// i created a map called bookings, which maps seat IDs to Booking values. It's private (small b) so only code inside package booking can touch it directly.
    // - Key = string, the seat ID like "A1"
    // - Value = Booking, the struct you wrote in M2
}

func NewMemoryStore() *MemoryStore{
	return &MemoryStore{
		bookings: map[string]Booking{},
	}
}


// MemoryStore
// ┌─────────────────────────────────────────────────────────┐
// │ bookings (map)                                          │
// │ ┌──────┬──────────────────────────────────────────────┐ │
// │ │ key  │ value (Booking)                              │ │
// │ ├──────┼──────────────────────────────────────────────┤ │
// │ │ "A1" │ {UserID:"kshitish", Status:"held", ...}       │ │
// │ │ "B4" │ {UserID:"rahul",    Status:"confirmed", ...}  │ │
// │ └──────┴──────────────────────────────────────────────┘ │
// └─────────────────────────────────────────────────────────┘




// Why wrap the map in a struct?

// Couldn't we just use the map directly? We could, but the struct is a box with a label:
// 1. Later we'll attach methods to it, like store.Book(...) and store.ListBookings().
// 2. In M6 we add a lock (mutex) inside the same box to stop two people grabbing seat A1 at once.
// 3. In M7 a RedisStore does the same job, and the rest of the code won't notice the swap.



// Line 1: func NewMemoryStore() *MemoryStore {

// func  NewMemoryStore  ()            *MemoryStore
//  │         │           │                 │
//  │         │           │                 └─ returns: a POINTER to a MemoryStore
//  │         │           └─ takes no inputs
//  │         └─ the name (capital N = public, so main.go can call it)
//  └─ "a function starts here"

// Why "New..."? Go has no constructors. The convention is to write a normal function named NewXxx that builds the value. Think of it as a factory: you call it and get a ready-to-use store.

// Line 2: return &MemoryStore{
// - MemoryStore{ ... } builds a new MemoryStore value.
// - & means "give me its address", that is, a pointer to it, just like & in C++.
// - return hands that pointer back to whoever called the function.


// Line 3: bookings: map[string]Booking{},
// This fills in the field:
// bookings:   map[string]Booking{}
//    │                │
//    │                └─ create a NEW, EMPTY map (the {} means "with nothing in it")
//    └─ the field name to fill
// Why is this line important? If you skip it, bookings is nil: the map doesn't exist yet. Then the first booking crashes the program:
// panic: assignment to entry in nil map   💥
// Analogy: you hired a receptionist (MemoryStore), but someone has to hand over an actual empty register book (the map). Without it, the receptionist has nothing to write in.


// 🎬 What happens in memory
// main.go:   store := booking.NewMemoryStore()

//            store ──pointer──►  ┌─────────────────────┐
//                                │ MemoryStore         │
//                                │  bookings: {} empty │
//                                └─────────────────────┘
// Why return a pointer (*) instead of a copy?

// ❌ Copy:     handler A ──► [store copy 1]   books A1
//              handler B ──► [store copy 2]   can't see A1 → books it AGAIN 💥 double booking

// ✅ Pointer:  handler A ──┐
//              handler B ──┴─► [ONE store]    B sees A1 is taken ✅
// Every part of the program must look at the same register book. A pointer guarantees that.






//***********************************************************************************************************************************************************************************************************


// ── M3 STEP 2: Book, your first METHOD ──
// WHY: (s *MemoryStore) before the name is the RECEIVER: it attaches Book to MemoryStore,
//      so you call it as store.Book(b). s is like C++'s "this", but you name it yourself.
// WHY: *MemoryStore (pointer receiver): Book changes the store, so it must work on the REAL one, not a copy.
// WHY: key = MovieID + ":" + SeatID, e.g. "inception:A1". Seat A1 in Inception is a different seat
//      from A1 in Dune, so the key needs both.
// WHY: _, exists := s.bookings[key] is the "comma ok" lookup: exists is true if the key is in the map.
//      _ (blank identifier) = "I don't need this value", so Go doesn't complain it's unused.
// WHY: Taken → return our sentinel error. Free → save it and return nil (nil error = success).


func (s *MemoryStore) Book(b Booking) error {
	key := b.MovieID + ":" + b.SeatID
	if _,exists:= s.bookings[key]; exists {
		return ErrSeatAlreadyBooked
	}
	s.bookings[key] = b
	return nil
}

// ── M3 STEP 3: ListBookings, all bookings for one movie ──
// WHY: The seat map page needs "which seats of THIS movie are taken?", so we filter by movieID.
// WHY: var result []Booking declares an empty slice (nil, length 0). append works on it fine.
//      (C++: std::vector<Booking> result;)
// WHY: for _, b := range s.bookings loops over every map entry. range gives key, value;
//      we skip the key with _. (C++: for (auto& [key, b] : bookings))
// WHY: Map order in Go is RANDOM on purpose, so never rely on the order of results.
// WHY: append(result, b) returns a NEW slice header; always assign it back: result = append(...).
//      (C++: like push_back, but you must keep the returned value.)
func (s *MemoryStore) ListBookings(movieID string) []Booking {
	var result []Booking
	for _, b := range s.bookings {
		if b.MovieID == movieID {
			result = append(result, b)
		}
	}
	return result
}

// func (s *MemoryStore) Book(b Booking) error {
//      └──receiver───┘ └name┘└─input─┘ └output┘
// - (s *MemoryStore) is the receiver. It attaches Book to MemoryStore, so you call it as store.Book(b).
// - * (pointer receiver): Book changes the store, so it must work on the real store, not a copy

// _, exists := s.bookings[key]
// value, found := map[key]
//   │      └─ true if the key is in the map, false if not
//   └─ the Booking stored there (we don't need it, so we write _)
// _ is the blank identifier. It means "throw this value away". Without it, Go would complain about an unused variable.

// Why the key is "inception:A1" and not just "A1"
// "inception:A1"  → Kshitish's booking
// "dune:A1"       → Rahul's booking     ← a different movie, so a different seat ✅
// With only "A1", booking A1 for Inception would block A1 for every movie. 💥
