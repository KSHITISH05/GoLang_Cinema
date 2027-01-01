//^ ── M4 STEP 1: The BookingStore interface and the Service ──
//^ WHY: An interface is a list of method signatures: a CONTRACT.
//^      "Any type that has Book(...) error and ListBookings(...) []Booking IS a BookingStore."
//^      (C++: like an abstract class with pure virtual functions.)
//^ WHY: Go matches interfaces AUTOMATICALLY. MemoryStore never writes ": public BookingStore".
//^      It already has both methods, so it already counts as a BookingStore. In M7, RedisStore will too.
//^ WHY: The Service holds the business rules (e.g. "a hold lasts 2 minutes"). It talks to the
//^      store ONLY through the interface, so it never knows if bookings live in RAM or in Redis.
//^ WHY: NewService(store BookingStore) = dependency injection: you HAND the service its store,
//^      instead of the service creating one itself. Swapping MemoryStore → RedisStore changes ONE line in main.go.
//^ WHY: The interface field is not a pointer (no *). An interface value already holds a pointer inside it.
package booking
import "time"


//^  because all 3 files share package booking, this file can use Booking (from domain.go) without any import. Code outside the folder would write booking.Booking.
//^ ┌─────────┬───────────────────┬────────────────────────────────────────────────────────────────┐
//^ │  Word   │      Meaning      │                              Why                               │
//^ ├─────────┼───────────────────┼────────────────────────────────────────────────────────────────┤
//^ │         │ A keyword: "this  │ Every .go file must start with this line. Go won't compile     │
//^ │ package │ file belongs to a │ without it.                                                    │
//^ │         │  package"         │                                                                │
//^ ├─────────┼───────────────────┼────────────────────────────────────────────────────────────────┤
//^ │         │                   │ It matches the folder internal/booking/. All files in that     │
//^ │ booking │ The package's     │ folder (domain.go, memory_store.go, service.go) say package    │
//^ │         │ name              │ booking, so they're one unit and can use each other's names    │
//^ │         │                   │ freely.                                                        │
//^ └─────────┴───────────────────┴────────────────────────────────────────────────────────────────┘








type BookingStore interface {
	Book(b Booking) error
	ListBookings(movieID string) []Booking
}

//# ┌──────────────┬──────────────────┬────────────────────────────────────────────────────────────┐
//# │     Word     │     Meaning      │                            Why                             │
//# ├──────────────┼──────────────────┼────────────────────────────────────────────────────────────┤
//# │              │ A keyword: "I'm  │ The same word you used for type Movie struct and type      │
//# │ type         │ creating a new   │ MemoryStore struct.                                        │
//# │              │ type"            │                                                            │
//# ├──────────────┼──────────────────┼────────────────────────────────────────────────────────────┤
//# │              │ The new type's   │ Capital B = exported (public), so code outside the package │
//# │ BookingStore │ name             │  (like main.go and handlers) can mention it. The name says │
//# │              │                  │  what it represents: something that stores bookings.       │
//# ├──────────────┼──────────────────┼────────────────────────────────────────────────────────────┤
//# │              │                  │ struct means "a box of data". interface means "a list of   │
//# │ interface    │ The kind of type │ abilities (methods)". There are no fields here, only       │
//# │              │                  │ method signatures.                                         │
//# ├──────────────┼──────────────────┼────────────────────────────────────────────────────────────┤
//# │ {            │ Opens the list   │                                                            │
//# │              │ of methods       │                                                            │
//# // └──────────────┴──────────────────┴────────────────────────────────────────────────────────────┘



//# Line 2: Book(b Booking) error
//# This line is one method signature: a requirement, not code.
//# ┌─────────┬─────────────────┬──────────────────────────────────────────────────────────────────┐
//# │  Word   │     Meaning     │                               Why                                │
//# ├─────────┼─────────────────┼──────────────────────────────────────────────────────────────────┤
//# │ Book    │ The method's    │ It must exactly match MemoryStore's method name. Capital B so    │
//# │         │ name            │ other packages can call it.                                      │
//# ├─────────┼─────────────────┼──────────────────────────────────────────────────────────────────┤
//# │ (       │ Opens the       │                                                                  │
//# │         │ inputs          │                                                                  │
//# ├─────────┼─────────────────┼──────────────────────────────────────────────────────────────────┤
//# │ b       │ The parameter's │ Only for readability. In interfaces the name is optional         │
//# │         │  name           │ (Book(Booking) error also works), but it helps readers.          │
//# ├─────────┼─────────────────┼──────────────────────────────────────────────────────────────────┤
//# │ Booking │ The parameter's │ "You give me a Booking to save." That's the struct from          │
//# │         │  type           │ domain.go.                                                       │
//# ├─────────┼─────────────────┼──────────────────────────────────────────────────────────────────┤
//# │ )       │ Closes the      │                                                                  │
//# │         │ inputs          │                                                                  │
//# ├─────────┼─────────────────┼──────────────────────────────────────────────────────────────────┤
//# │ error   │ The return type │ "I tell you whether it worked." nil = success,                   │
//# │         │                 │ ErrSeatAlreadyBooked = taken.                                    │
//# └─────────┴─────────────────┴──────────────────────────────────────────────────────────────────┘

//# Note there's no func keyword and no { body }. An interface only describes the method. The real code lives in memory_store.go.

//# Line 3: ListBookings(movieID string) []Booking
//# ┌──────────────┬──────────────────┬────────────────────────────────────────────────────────────┐
//# │     Word     │     Meaning      │                            Why                             │
//# ├──────────────┼──────────────────┼────────────────────────────────────────────────────────────┤
//# │ ListBookings │ The method's     │ Must match MemoryStore's method exactly.                   │
//# │              │ name             │                                                            │
//# ├──────────────┼──────────────────┼────────────────────────────────────────────────────────────┤
//# │ movieID      │ The parameter's  │ Which movie to list.                                       │
//# │              │ name             │                                                            │
//# ├──────────────┼──────────────────┼────────────────────────────────────────────────────────────┤
//# │ string       │ The parameter's  │ Movie IDs are text, like "inception".                      │
//# │              │ type             │                                                            │
//# ├──────────────┼──────────────────┼────────────────────────────────────────────────────────────┤
//# │ []Booking    │ The return type  │ A slice (list) of Bookings. [] means "a list of". (C++:    │
//# │              │                  │ std::vector<Booking>.)                                     │
//# └──────────────┴──────────────────┴────────────────────────────────────────────────────────────┘

//# The logic of the whole block:

//# "A BookingStore is any type that has a method Book(Booking) error and a method ListBookings(string) []Booking."

//# Go then checks automatically:
//# *MemoryStore has Book(b Booking) error?                 ✅  (memory_store.go)
//# *MemoryStore has ListBookings(movieID string) []Booking? ✅  (memory_store.go)
//# → *MemoryStore IS a BookingStore. No declaration needed.
//# If even one letter of a name or type differs (say ListBooking without the s, or int instead of string), it doesn't match, and Go reports an error where you try to use it.










type Service struct {
	store BookingStore
}
//$ ┌──────────────┬────────────────┬──────────────────────────────────────────────────────────────┐
//$ │     Word     │    Meaning     │                             Why                              │
//$ ├──────────────┼────────────────┼──────────────────────────────────────────────────────────────┤
//$ │ type         │ "Creating a    │                                                              │
//$ │              │ new type"      │                                                              │
//$ ├──────────────┼────────────────┼──────────────────────────────────────────────────────────────┤
//$ │              │                │ Capital S = public. "Service" is the common name for the     │
//$ │ Service      │ Its name       │ business-logic layer, the brain between the HTTP handlers    │
//$ │              │                │ and the storage.                                             │
//$ ├──────────────┼────────────────┼──────────────────────────────────────────────────────────────┤
//$ │ struct       │ A box of data  │ Unlike the interface, this holds real values.                │
//$ │              │ (fields)       │                                                              │
//$ ├──────────────┼────────────────┼──────────────────────────────────────────────────────────────┤
//$ │ {            │ Opens the      │                                                              │
//$ │              │ field list     │                                                              │
//$ ├──────────────┼────────────────┼──────────────────────────────────────────────────────────────┤
//$ │              │                │ Small s = private. Handlers can't reach in and call          │
//$ │ store        │ The field's    │ svc.store.Book(...) directly. They must use the Service's    │
//$ │              │ name           │ own methods (Step 2), so the business rules can't be         │
//$ │              │                │ skipped.                                                     │
//$ ├──────────────┼────────────────┼──────────────────────────────────────────────────────────────┤
//$ │              │ The field's    │ The key decision. The field can hold a *MemoryStore or a     │
//$ │ BookingStore │ type: the      │ future *RedisStore, anything that fits the contract.         │
//$ │              │ interface      │                                                              │
//$ ├──────────────┼────────────────┼──────────────────────────────────────────────────────────────┤
//$ │ }            │ Closes the     │                                                              │
//$ │              │ struct         │                                                              │
//$ └──────────────┴────────────────┴──────────────────────────────────────────────────────────────┘

//$ Why no * (pointer) on BookingStore?
//$ store BookingStore     ✅
//$ store *BookingStore    ❌ almost never correct
//$ An interface value is already a small box holding two things: what type is inside and a pointer to the real value:
//$ store (interface value)
//$ ┌───────────────────────┐
//$ │ type:  *MemoryStore   │
//$ │ value: ──────────────────► the real MemoryStore in memory
//$ └───────────────────────┘
//$ It already points to the real store, so adding * would be a pointer to a pointer.

//$ Layers, as a picture:
//$ HTTP request ──► Handler ──► Service ──► BookingStore (interface) ──► MemoryStore / RedisStore
//$                  (M5)        (rules)      (the contract)              (the actual storage)








func NewService(store BookingStore) *Service {
	return &Service{store: store}
}
func (s *Service) ListBookings(movieID string) []Booking {
	return s.store.ListBookings(movieID)
}
//% ┌─────────┬─────────────────────────────────────────────────┬─────────────────────────────────┐
//% │         │           Accept interfaces (inputs)            │    Return structs (outputs)     │
//% ├─────────┼─────────────────────────────────────────────────┼─────────────────────────────────┤
//% │ What    │ Ask for behaviour, not a type                   │ Give back the real type         │
//% ├─────────┼─────────────────────────────────────────────────┼─────────────────────────────────┤
//% │ Why     │ Callers can pass anything that fits: RAM,       │ Callers keep every method and   │
//% │         │ Redis, or fakes                                 │ field                           │
//% ├─────────┼─────────────────────────────────────────────────┼─────────────────────────────────┤
//% │ Analogy │ "Any payment that can pay"                      │ "Give them the real phone,      │
//% │         │                                                 │ unlocked"                       │
//% ├─────────┼─────────────────────────────────────────────────┼─────────────────────────────────┤
//% │ Our     │ NewService(store BookingStore)                  │ NewMemoryStore() *MemoryStore   │
//% │ code    │                                                 │                                 │
//% └─────────┴─────────────────────────────────────────────────┴─────────────────────────────────┘



//% Line 1: func NewService(store BookingStore) *Service {

//% ┌──────────────┬────────────────────┬──────────────────────────────────────────────────────────┐
//% │     Word     │      Meaning       │                           Why                            │
//% ├──────────────┼────────────────────┼──────────────────────────────────────────────────────────┤
//% │ func         │ "A function starts │                                                          │
//% │              │  here"             │                                                          │
//% ├──────────────┼────────────────────┼──────────────────────────────────────────────────────────┤
//% │              │                    │ Go has no constructors. The convention is a normal       │
//% │ NewService   │ The name           │ function named New + the type. Capital N so main.go can  │
//% │              │                    │ call it.                                                 │
//% ├──────────────┼────────────────────┼──────────────────────────────────────────────────────────┤
//% │ (            │ Opens the inputs   │                                                          │
//% ├──────────────┼────────────────────┼──────────────────────────────────────────────────────────┤
//% │ store        │ The parameter's    │ The store we're handing to the service.                  │
//% │              │ name               │                                                          │
//% ├──────────────┼────────────────────┼──────────────────────────────────────────────────────────┤
//% │              │ The parameter's    │ "Accept interfaces". The caller can pass a MemoryStore   │
//% │ BookingStore │ type: the          │ today or a RedisStore in M7. This is dependency          │
//% │              │ interface          │ injection: the Service is given its store instead of     │
//% │              │                    │ creating one.                                            │
//% ├──────────────┼────────────────────┼──────────────────────────────────────────────────────────┤
//% │ )            │ Closes the inputs  │                                                          │
//% ├──────────────┼────────────────────┼──────────────────────────────────────────────────────────┤
//% │              │ The return type: a │ "Return structs". It gives back the real type. A         │
//% │ *Service     │  pointer to a      │ pointer, so the whole program shares one Service.        │
//% │              │ Service            │                                                          │
//% ├──────────────┼────────────────────┼──────────────────────────────────────────────────────────┤
//% │ {            │ Opens the function │                                                          │
//% │              │  body              │                                                          │
//% └──────────────┴────────────────────┴──────────────────────────────────────────────────────────┘

//% Line 2: return &Service{store: store}

//% Read it right to left:

//% ┌────────────────────────────┬────────────────────────────────────────────────┐
//% │           Piece            │                    Meaning                     │
//% ├────────────────────────────┼────────────────────────────────────────────────┤
//% │ Service{ ... }             │ Build a new Service value                      │
//% ├────────────────────────────┼────────────────────────────────────────────────┤
//% │ store: (left of the colon) │ "Fill the field named store..."                │
//% ├────────────────────────────┼────────────────────────────────────────────────┤
//% │ store (right of the colon) │ "...with the parameter named store."           │
//% ├────────────────────────────┼────────────────────────────────────────────────┤
//% │ &                          │ Take its address, making it a pointer *Service │
//% ├────────────────────────────┼────────────────────────────────────────────────┤
//% │ return                     │ Hand the pointer back to the caller            │
//% └────────────────────────────┴────────────────────────────────────────────────┘

//% Why store: store looks odd: the same word means two different things:
//% &Service{ store  :  store }
//%           └─┬─┘     └─┬─┘
//%      the FIELD     the PARAMETER
//%      (inside the   (what the caller
//%       struct)       passed in)
//% (C++: like a member initializer Service(BookingStore s) : store(s) {}.)

//% Line 3: }

//% Closes the function.

//% ---

//% 🎬 The whole thing in action (what main.go will do in M5)

//% store := booking.NewMemoryStore()   // 1. build the storage   → *MemoryStore
//% svc   := booking.NewService(store)  // 2. hand it to the service
//%                                     //    Go checks: does *MemoryStore fit BookingStore? ✅
//% memory:
//% svc ──► ┌──────────────────────────────┐
//%         │ Service                      │
//%         │  store (interface) ┐         │
//%         └────────────────────┼─────────┘
//%                              ▼
//%                     ┌─────────────────┐
//%                     │ MemoryStore     │
//%                     │  bookings: {}   │
//%                     └─────────────────┘
//% In M7 only line 1 changes (NewRedisStore(...)). Line 2 and the whole Service stay the same. That's the reason this file exists. 🎯

//% ---

//% One-line summary of each block

//% ┌─────────────────────────────────────────┬────────────────────────────────────────────────────┐
//% │                  Block                  │                  One-line meaning                  │
//% ├─────────────────────────────────────────┼────────────────────────────────────────────────────┤
//% │ package booking                         │ This file belongs with domain.go and               │
//% │                                         │ memory_store.go                                    │
//% ├─────────────────────────────────────────┼────────────────────────────────────────────────────┤
//% │ type BookingStore interface {...}       │ The contract: "anything that can Book and          │
//% │                                         │ ListBookings"                                      │
//% ├─────────────────────────────────────────┼────────────────────────────────────────────────────┤
//% │ type Service struct { store             │ The brain, holding some store through the contract │
//% │ BookingStore }                          │                                                    │
//% ├─────────────────────────────────────────┼────────────────────────────────────────────────────┤
//% │ func NewService(...) *Service           │ The factory: hand in a store, get back a ready     │
//% │                                         │ Service                                            │
//% └─────────────────────────────────────────┴────────────────────────────────────────────────────┘









//& ── M4 STEP 2: Service methods, the business rules ──
//& FIRST: under "package booking", add:  import "time"
//& WHY: HoldSeat returns TWO values: (Booking, error). Go functions can return several values.
//&      On success: the booking + nil. On failure: an empty Booking{} + the error.
//&      (C++: like returning std::pair<Booking, Error>, but built into the language.)
//& WHY: movieID, seatID, userID string = three parameters of the same type; "string" is written once.
//& WHY: The RULES live here, not in the store: status "held", and the hold lasts 2 minutes.
//&      time.Now().Add(2 * time.Minute) = "now + 2 minutes". time.Minute is a Duration constant.
//& WHY: s.store.Book(b): the service calls the store THROUGH THE INTERFACE. It doesn't know it's a MemoryStore.
//& WHY: ListBookings just passes the call through to the store. Handlers talk to the Service only,
//&      never to the store directly.
func (s *Service) HoldSeat(movieID, seatID, userID string) (Booking, error) {
	b := Booking{
		MovieID:   movieID,
		SeatID:    seatID,
		UserID:    userID,
		Status:    "held",
		ExpiresAt: time.Now().Add(2 * time.Minute),
	}
	if err := s.store.Book(b); err != nil {
		return Booking{}, err
	}
	return b, nil
}
//& First, the big picture of what this function does:
//& A customer clicks seat A1 for Inception
//&         │
//&         ▼
//& HoldSeat("inception", "A1", "kshitish")
//&         │ 1. build a Booking with the RULES (status "held", expires in 2 min)
//&         │ 2. ask the store to save it
//&         │ 3. report back: the booking ✅, or the error ❌

//& ---

//& Line 1: the signature

//& func (s *Service) HoldSeat(movieID, seatID, userID string) (Booking, error) {

//& ┌───────────────┬────────────────┬────────────────────────────────────────────────────────────┐
//& │     Word      │    Meaning     │                      Why we wrote it                       │
//& ├───────────────┼────────────────┼────────────────────────────────────────────────────────────┤
//& │ func          │ "A function    │ Every function or method begins with it.                   │
//& │               │ starts here"   │                                                            │
//& ├───────────────┼────────────────┼────────────────────────────────────────────────────────────┤
//& │ (s *Service)  │ The receiver   │ Attaches HoldSeat to Service, so a handler calls           │
//& │               │                │ svc.HoldSeat(...).                                         │
//& ├───────────────┼────────────────┼────────────────────────────────────────────────────────────┤
//& │               │ The receiver's │ Like C++'s this, but you choose the name. Go convention is │
//& │ s             │  name          │  the type's first letter, lowercase. We need s to reach    │
//& │               │                │ the store: s.store.                                        │
//& ├───────────────┼────────────────┼────────────────────────────────────────────────────────────┤
//& │ *Service      │ A pointer      │ Works on the one real Service, not a copy. It's also the   │
//& │               │ receiver       │ rule from M3: if one method uses *, all do.                │
//& ├───────────────┼────────────────┼────────────────────────────────────────────────────────────┤
//& │ HoldSeat      │ The method's   │ Capital H = public, so handlers in another package can     │
//& │               │ name           │ call it. The name says what it does: hold a seat.          │
//& ├───────────────┼────────────────┼────────────────────────────────────────────────────────────┤
//& │ (             │ Inputs start   │                                                            │
//& ├───────────────┼────────────────┼────────────────────────────────────────────────────────────┤
//& │ movieID,      │ 3 parameter    │ Everything needed to hold a seat: which movie, which seat, │
//& │ seatID,       │ names          │  who.                                                      │
//& │ userID        │                │                                                            │
//& ├───────────────┼────────────────┼────────────────────────────────────────────────────────────┤
//& │ string        │ Their type     │ Written once for all 3. Go's shortcut for movieID string,  │
//& │               │                │ seatID string, userID string.                              │
//& ├───────────────┼────────────────┼────────────────────────────────────────────────────────────┤
//& │ )             │ Inputs end     │                                                            │
//& ├───────────────┼────────────────┼────────────────────────────────────────────────────────────┤
//& │ (Booking,     │ Two return     │ Go can return several values. The caller gets the booking  │
//& │ error)        │ values         │ and whether it worked. (C++: like std::pair<Booking,       │
//& │               │                │ Error>.)                                                   │
//& ├───────────────┼────────────────┼────────────────────────────────────────────────────────────┤
//& │ {             │ Body starts    │                                                            │
//& └───────────────┴────────────────┴────────────────────────────────────────────────────────────┘

//& Why two return values? The caller needs both answers:
//& ✅ success → (the booking with its expiry time, nil)   → the handler shows "held until 7:32 pm"
//& ❌ failure → (empty booking, ErrSeatAlreadyBooked)    → the handler shows "seat taken"

//& ---

//& Lines 2–8: build the Booking

//&         b := Booking{
//&                 MovieID:   movieID,
//&                 SeatID:    seatID,
//&                 UserID:    userID,
//&                 Status:    "held",
//&                 ExpiresAt: time.Now().Add(2 * time.Minute),
//&         }

//& b := Booking{

//& ┌─────────┬────────────────────────┬───────────────────────────────────────────────────────────┐
//& │  Word   │        Meaning         │                            Why                            │
//& ├─────────┼────────────────────────┼───────────────────────────────────────────────────────────┤
//& │ b       │ A new variable         │ Short for "booking". Short names are normal in Go when    │
//& │         │                        │ the scope is small.                                       │
//& ├─────────┼────────────────────────┼───────────────────────────────────────────────────────────┤
//& │ :=      │ Declare + assign       │ Creates b and works out its type (Booking) for you. (C++: │
//& │         │                        │  auto b = Booking{...};)                                  │
//& ├─────────┼────────────────────────┼───────────────────────────────────────────────────────────┤
//& │ Booking │ The struct type from   │ We're creating one Booking value.                         │
//& │         │ domain.go              │                                                           │
//& ├─────────┼────────────────────────┼───────────────────────────────────────────────────────────┤
//& │ {       │ Start filling the      │ This is a struct literal: create it and fill the fields   │
//& │         │ fields                 │ in one go.                                                │
//& └─────────┴────────────────────────┴───────────────────────────────────────────────────────────┘

//& The field lines

//& The pattern on each line is FieldName: value,:
//& MovieID:   movieID,
//& └─FIELD─┘  └VALUE┘ └ comma is REQUIRED on every line, even the last one

//& ┌───────────────────────┬───────────────┬─────────────┬────────────────────────────────────────┐
//& │                       │  Left side    │ Right side  │                                        │
//& │         Line          │ (the struct's │ (the value) │                  Why                   │
//& │                       │     field)    │             │                                        │
//& ├───────────────────────┼───────────────┼─────────────┼────────────────────────────────────────┤
//& │ MovieID: movieID,     │ Booking's     │ the movieID │ Copy what the caller gave us into the  │
//& │                       │ MovieID field │  parameter  │ booking.                               │
//& ├───────────────────────┼───────────────┼─────────────┼────────────────────────────────────────┤
//& │ SeatID: seatID,       │ SeatID field  │ seatID      │ Which seat. This plus the movie makes  │
//& │                       │               │ parameter   │ the map key "inception:A1".            │
//& ├───────────────────────┼───────────────┼─────────────┼────────────────────────────────────────┤
//& │ UserID: userID,       │ UserID field  │ userID      │ Who holds it. Needed later to check    │
//& │                       │               │ parameter   │ that only they can confirm it (M10).   │
//& ├───────────────────────┼───────────────┼─────────────┼────────────────────────────────────────┤
//& │                       │               │             │ ⭐ A business rule. A new booking      │
//& │ Status: "held",       │ Status field  │ the fixed   │ always starts as "held", not yet paid. │
//& │                       │               │ text "held" │  Later it becomes "confirmed". The     │
//& │                       │               │             │ caller can't choose this.              │
//& ├───────────────────────┼───────────────┼─────────────┼────────────────────────────────────────┤
//& │ ExpiresAt:            │ ExpiresAt     │ now + 2     │ ⭐ A business rule. The hold lasts     │
//& │ time.Now().Add(2 *    │ field         │ minutes     │ exactly 2 minutes.                     │
//& │ time.Minute),         │               │             │                                        │
//& └───────────────────────┴───────────────┴─────────────┴────────────────────────────────────────┘

//& Why the capital/lowercase pairs like MovieID: movieID? Capital MovieID is the field in the struct (public, so JSON can see it). Lowercase movieID is the parameter (a local variable). It's the same idea as store: store in NewService.

//& Breaking down time.Now().Add(2 * time.Minute)

//& Read it left to right:
//& time      .Now()        .Add(          2 * time.Minute        )
//&  │          │             │            └──────┬──────┘
//&  │          │             │           a Duration of 2 minutes
//&  │          │             └─ "add this much time to it"
//&  │          └─ "the current date and time" → e.g. 7:30:00 pm
//&  └─ the time package (that's why we wrote  import "time")

//& result: 7:32:00 pm

//& ┌────────────────┬─────────────────────────────────────────────────────────────────────────────┐
//& │     Piece      │                                   Meaning                                   │
//& ├────────────────┼─────────────────────────────────────────────────────────────────────────────┤
//& │ time           │ Go's built-in package for dates and times                                   │
//& ├────────────────┼─────────────────────────────────────────────────────────────────────────────┤
//& │ .Now()         │ Returns the current moment as a time.Time                                   │
//& ├────────────────┼─────────────────────────────────────────────────────────────────────────────┤
//& │ .Add(...)      │ A method on time.Time: returns a new time, shifted forward                  │
//& ├────────────────┼─────────────────────────────────────────────────────────────────────────────┤
//& │ time.Minute    │ A constant of type time.Duration, equal to 1 minute                         │
//& ├────────────────┼─────────────────────────────────────────────────────────────────────────────┤
//& │ 2 *            │ 2 minutes. Go makes you write the unit, so Add(2) would mean 2 nanoseconds. │
//& │ time.Minute    │  😄                                                                         │
//& └────────────────┴─────────────────────────────────────────────────────────────────────────────┘

//& }

//& Closes the struct literal. Now b holds the complete booking:
//& b = Booking{ ID:"", MovieID:"inception", SeatID:"A1", UserID:"kshitish",
//&              Status:"held", ExpiresAt: 7:32:00 pm }
//& ID is empty because we didn't set it. Unset fields get their zero value ("" for strings, 0 for numbers). We'll add real IDs with uuid in M7.

//& ---

//& Lines 9–11: save it, and stop if it fails

//&         if err := s.store.Book(b); err != nil {
//&                 return Booking{}, err
//&         }

//& if err := s.store.Book(b); err != nil {

//& This line does two things, separated by the ;:
//& if   err := s.store.Book(b)   ;   err != nil   {
//&      └──── 1. RUN this ───┘        └ 2. CHECK ┘

//& ┌──────────┬────────────────────┬──────────────────────────────────────────────────────────────┐
//& │   Word   │      Meaning       │                             Why                              │
//& ├──────────┼────────────────────┼──────────────────────────────────────────────────────────────┤
//& │ if       │ A condition starts │                                                              │
//& ├──────────┼────────────────────┼──────────────────────────────────────────────────────────────┤
//& │ err      │ A new variable for │ Book returns an error, and we keep it here.                  │
//& │          │  the result        │                                                              │
//& ├──────────┼────────────────────┼──────────────────────────────────────────────────────────────┤
//& │ :=       │ Declare + assign   │ err exists only inside this if, which keeps it tidy.         │
//& ├──────────┼────────────────────┼──────────────────────────────────────────────────────────────┤
//& │ s        │ The receiver (our  │                                                              │
//& │          │ Service)           │                                                              │
//& ├──────────┼────────────────────┼──────────────────────────────────────────────────────────────┤
//& │ .store   │ The Service's      │ The interface BookingStore.                                  │
//& │          │ private field      │                                                              │
//& ├──────────┼────────────────────┼──────────────────────────────────────────────────────────────┤
//& │          │ Call the store's   │ ⭐ The Service doesn't know it's a MemoryStore. It just      │
//& │ .Book(b) │ Book method        │ calls Book through the interface. In M7 the same line calls  │
//& │          │                    │ Redis.                                                       │
//& ├──────────┼────────────────────┼──────────────────────────────────────────────────────────────┤
//& │ ;        │ Separator          │ "Statement first, then the condition"                        │
//& ├──────────┼────────────────────┼──────────────────────────────────────────────────────────────┤
//& │ err !=   │ The condition      │ "Is there an error?" nil means no error.                     │
//& │ nil      │                    │                                                              │
//& ├──────────┼────────────────────┼──────────────────────────────────────────────────────────────┤
//& │ {        │ What to do if      │                                                              │
//& │          │ there's an error   │                                                              │
//& └──────────┴────────────────────┴──────────────────────────────────────────────────────────────┘

//& (C++17 equivalent: if (auto err = store->Book(b); err != nullptr) { ... }.)

//& return Booking{}, err

//& ┌───────────┬──────────────────────────┬───────────────────────────────────────────────────────┐
//& │   Word    │         Meaning          │                          Why                          │
//& ├───────────┼──────────────────────────┼───────────────────────────────────────────────────────┤
//& │ return    │ Leave the function now   │ Stop here, because the seat is taken.                 │
//& ├───────────┼──────────────────────────┼───────────────────────────────────────────────────────┤
//& │           │ An empty Booking, with   │ We must return two values, as promised in the         │
//& │ Booking{} │ every field at its zero  │ signature. There's no real booking, so we send an     │
//& │           │ value                    │ empty one.                                            │
//& ├───────────┼──────────────────────────┼───────────────────────────────────────────────────────┤
//& │ ,         │ Separates the 2 return   │                                                       │
//& │           │ values                   │                                                       │
//& ├───────────┼──────────────────────────┼───────────────────────────────────────────────────────┤
//& │           │                          │ Pass it up unchanged, for example                     │
//& │ err       │ The error from the store │ ErrSeatAlreadyBooked. The handler (M5) checks it and  │
//& │           │                          │ replies 409 Conflict.                                 │
//& └───────────┴──────────────────────────┴───────────────────────────────────────────────────────┘

//& }

//& Closes the if.

//& The logic here is called "return early": handle the error first and leave. If we get past this block, everything worked. This is the standard Go style, with no deep if/else nesting.

//& ---

//& Line 12: success

//&         return b, nil

//& ┌────────┬─────────────────┬───────────────────────────────────────────────────────────────────┐
//& │  Word  │     Meaning     │                                Why                                │
//& ├────────┼─────────────────┼───────────────────────────────────────────────────────────────────┤
//& │ return │ Leave the       │                                                                   │
//& │        │ function        │                                                                   │
//& ├────────┼─────────────────┼───────────────────────────────────────────────────────────────────┤
//& │ b      │ The booking we  │ The caller gets the full booking, including ExpiresAt, so the     │
//& │        │ built           │ website can show a 2-minute countdown. ⏱️                         │
//& ├────────┼─────────────────┼───────────────────────────────────────────────────────────────────┤
//& │ nil    │ No error        │ This tells the caller "it worked".                                │
//& └────────┴─────────────────┴───────────────────────────────────────────────────────────────────┘

//& Line 13: }

//& Closes the function.

//& ---

//& 🎬 The full flow, twice

//& Kshitish holds A1 first:
//& HoldSeat("inception","A1","kshitish")
//&   b = {inception, A1, kshitish, "held", 7:32pm}
//&   s.store.Book(b) → map has no "inception:A1" → saves it → returns nil
//&   err == nil → skip the if
//&   return b, nil                                  ✅ "Seat A1 held until 7:32 pm"
//& Rahul tries A1 a second later:
//& HoldSeat("inception","A1","rahul")
//&   b = {inception, A1, rahul, "held", 7:32pm}
//&   s.store.Book(b) → map HAS "inception:A1" → returns ErrSeatAlreadyBooked
//&   err != nil → enter the if
//&   return Booking{}, ErrSeatAlreadyBooked         ❌ "Sorry, seat A1 is taken"

//& ---

//& Why this logic lives in the Service, not the store or the handler

//& Handler (M5)  → HTTP only: read the URL, call the service, send JSON + status code
//& Service (M4)  → RULES: "held", 2 minutes        ← HoldSeat lives here
//& Store   (M3)  → STORAGE only: save / check / list
//& If the 2-minute rule lived in the store, you'd have to write it twice (MemoryStore and RedisStore). In the Service it's written once and works with any store.



//^ // The usual reading order for humans is:
//^ // 1. package + import
//^ // 2. types (interfaces, structs)      ← "what things exist"
//^ // 3. constructor  NewXxx()            ← "how to create one"
//^ // 4. methods      func (s *Xxx) ...   ← "what it can do"
//^ // That's a style habit for readability, not a requirement.