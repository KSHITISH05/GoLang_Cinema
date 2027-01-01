// ── M5 STEP 1: The Handler type ──
// WHY: The Handler is the HTTP layer: it reads the URL and body, calls the Service,
//      and turns the result into JSON + a status code. It holds NO business rules.
// WHY: It keeps a pointer to the Service (svc *Service), so every request uses the SAME service
//      and therefore the same store. (Same reason as returning *MemoryStore in M3.)
// WHY: *Service, not an interface: there is only one Service type, so an interface would be
//      extra code for nothing. ("Add an interface only when a 2nd implementation appears.")
// WHY: NewHandler = the same constructor pattern as NewMemoryStore and NewService.
// WHY: The layers, all wired together in main.go (M5 Step 4):
//      store := NewMemoryStore() → svc := NewService(store) → h := NewHandler(svc) → routes call h's methods
package booking

 import (                                              
                "encoding/json"
                "errors"
                "net/http"

                "github.com/KSHITISH05/GoLang_Cinema/internal/utils"
          )


type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}





// First, the big picture: why does a Handler exist at all?

// A web request arrives:  POST /movies/inception/seats/A1/hold  {"user_id":"kshitish"}
//         │
//         ▼
// Handler   "I speak HTTP."   Reads the URL and body, picks the status code, writes JSON.
//         │
//         ▼
// Service   "I know the rules."  "held", 2 minutes.
//         │
//         ▼
// Store     "I keep the data."   The map.
// Analogy, a cinema:
// - Handler = the ticket counter clerk, who talks to customers
// - Service = the manager, who knows the rules
// - Store = the register book

// The clerk doesn't make rules. They take your request, ask the manager, and give you the answer. This code creates that clerk and tells them who their manager is.

// ---

// Block 1: the struct

// type Handler struct {
//         svc *Service
// }

// Line 1: type Handler struct {

// ┌─────────┬─────────────────┬──────────────────────────────────────────────────────────────────┐
// │  Word   │     Meaning     │                               Why                                │
// ├─────────┼─────────────────┼──────────────────────────────────────────────────────────────────┤
// │ type    │ "I'm creating a │ Same as Movie, MemoryStore and Service                           │
// │         │  new type"      │                                                                  │
// ├─────────┼─────────────────┼──────────────────────────────────────────────────────────────────┤
// │         │                 │ Capital H = public, so main.go (package main) can use it.        │
// │ Handler │ The type's name │ "Handler" is the standard Go name for "the thing that handles    │
// │         │                 │ HTTP requests".                                                  │
// ├─────────┼─────────────────┼──────────────────────────────────────────────────────────────────┤
// │ struct  │ A box of data   │ It holds one field                                               │
// ├─────────┼─────────────────┼──────────────────────────────────────────────────────────────────┤
// │ {       │ Opens the field │                                                                  │
// │         │  list           │                                                                  │
// └─────────┴─────────────────┴──────────────────────────────────────────────────────────────────┘

// Line 2: svc *Service

// ┌─────────┬───────────────┬────────────────────────────────────────────────────────────────────┐
// │  Word   │    Meaning    │                                Why                                 │
// ├─────────┼───────────────┼────────────────────────────────────────────────────────────────────┤
// │ svc     │ The field's   │ Short for "service", a common Go abbreviation. Small s = private,  │
// │         │ name          │ so code outside package booking can't swap or touch it.            │
// ├─────────┼───────────────┼────────────────────────────────────────────────────────────────────┤
// │ *       │ A pointer     │ Points to the one real Service instead of holding a copy           │
// ├─────────┼───────────────┼────────────────────────────────────────────────────────────────────┤
// │ Service │ The type it   │ The Service you wrote in M4                                        │
// │         │ points to     │                                                                    │
// └─────────┴───────────────┴────────────────────────────────────────────────────────────────────┘

// Why a pointer (*Service) and not a copy (Service)?
// ❌ copy:     Handler ──has its own──► [Service copy] ──► [store copy]
//              main.go's Service      ──► [different store]
//              → the handler and the rest of the program see DIFFERENT bookings 💥

// ✅ pointer:  Handler ──points to──┐
//              main.go ─────────────┴──► [ONE Service] ──► [ONE store]
//              → everyone sees the SAME bookings ✅
// The same reason as in M3: one register book for the whole cinema.

// Why *Service and not an interface, like BookingStore?
// Service     → only 1 type will ever exist   → use the concrete type *Service ✅
// BookingStore → 2 types (Memory, Redis)      → needs an interface ✅
// The rule: add an interface only when you really have 2+ implementations. Otherwise it's extra code with no benefit.

// Line 3: }

// Closes the struct.

// ---

// Block 2: the constructor

// func NewHandler(svc *Service) *Handler {
//         return &Handler{svc: svc}
// }

// Line 1: func NewHandler(svc *Service) *Handler {

// ┌────────────┬──────────────────┬──────────────────────────────────────────────────────────────┐
// │    Word    │     Meaning      │                             Why                              │
// ├────────────┼──────────────────┼──────────────────────────────────────────────────────────────┤
// │ func       │ "A function      │                                                              │
// │            │ starts here"     │                                                              │
// ├────────────┼──────────────────┼──────────────────────────────────────────────────────────────┤
// │ NewHandler │ The name         │ Go has no constructors, so the convention is New + the type  │
// │            │                  │ name. Capital N so main.go can call it.                      │
// ├────────────┼──────────────────┼──────────────────────────────────────────────────────────────┤
// │ (          │ Inputs start     │                                                              │
// ├────────────┼──────────────────┼──────────────────────────────────────────────────────────────┤
// │ svc        │ The parameter's  │ The Service you're handing in                                │
// │            │ name             │                                                              │
// ├────────────┼──────────────────┼──────────────────────────────────────────────────────────────┤
// │            │ The parameter's  │ A pointer to the existing Service. The Handler doesn't       │
// │ *Service   │ type             │ create a Service; it's given one. That's dependency          │
// │            │                  │ injection again.                                             │
// ├────────────┼──────────────────┼──────────────────────────────────────────────────────────────┤
// │ )          │ Inputs end       │                                                              │
// ├────────────┼──────────────────┼──────────────────────────────────────────────────────────────┤
// │ *Handler   │ The return type  │ A pointer to the new Handler. "Return structs": the real     │
// │            │                  │ type.                                                        │
// ├────────────┼──────────────────┼──────────────────────────────────────────────────────────────┤
// │ {          │ Body starts      │                                                              │
// └────────────┴──────────────────┴──────────────────────────────────────────────────────────────┘

// Line 2: return &Handler{svc: svc}

// Read it inside out:
// return   &   Handler{  svc  :  svc  }
//   │      │      │       │        │
//   │      │      │       │        └─ the PARAMETER (the Service that was passed in)
//   │      │      │       └─ the FIELD inside Handler
//   │      │      └─ build a new Handler value
//   │      └─ take its address → a pointer *Handler
//   └─ give it back to the caller

// ┌────────────────┬──────────────────────────────────────────────┐
// │     Piece      │                   Meaning                    │
// ├────────────────┼──────────────────────────────────────────────┤
// │ Handler{ ... } │ Create a new Handler                         │
// ├────────────────┼──────────────────────────────────────────────┤
// │ svc: (left)    │ Fill the field named svc...                  │
// ├────────────────┼──────────────────────────────────────────────┤
// │ svc (right)    │ ...with the parameter named svc              │
// ├────────────────┼──────────────────────────────────────────────┤
// │ &              │ Get its address, so the result is a *Handler │
// ├────────────────┼──────────────────────────────────────────────┤
// │ return         │ Hand it back                                 │
// └────────────────┴──────────────────────────────────────────────┘

// (C++: like return new Handler{svc};, but with no delete needed, because the garbage collector frees it.)

// Line 3: }

// Closes the function.

// ---

// 🎬 How the layers connect (what main.go will do in Step 4)

// store := booking.NewMemoryStore()   // 1. the register book
// svc   := booking.NewService(store)  // 2. the manager, given the book
// h     := booking.NewHandler(svc)    // 3. the clerk, given the manager   ← THIS code
// memory:
// h ──► ┌──────────────┐     ┌──────────────┐     ┌─────────────────┐
//       │ Handler      │     │ Service      │     │ MemoryStore     │
//       │  svc ────────┼────►│  store ──────┼────►│  bookings: {}   │
//       └──────────────┘     └──────────────┘     └─────────────────┘
//         (clerk)              (manager)             (register book)
// Each layer only knows the layer below it:
// - The Handler knows the Service, not the store.
// - The Service knows the store (through the interface), not HTTP.
// - The store knows nothing about either.

// Why this design? When we switch to Redis in M7, only the bottom box changes. The clerk and the manager don't even notice. 🎯

// ---

// Summary

// ┌──────────────────────────────────┬───────────────────────────────────────────────────────────┐
// │               Line               │                     One-line meaning                      │
// ├──────────────────────────────────┼───────────────────────────────────────────────────────────┤
// │ type Handler struct {            │ Create the "ticket counter clerk" type                    │
// ├──────────────────────────────────┼───────────────────────────────────────────────────────────┤
// │ svc *Service                     │ The clerk remembers which manager to ask (a pointer to    │
// │                                  │ the one real Service)                                     │
// ├──────────────────────────────────┼───────────────────────────────────────────────────────────┤
// │ func NewHandler(svc *Service)    │ A factory: "give me a manager, and I'll give you a ready  │
// │ *Handler {                       │ clerk"                                                    │
// ├──────────────────────────────────┼───────────────────────────────────────────────────────────┤
// │ return &Handler{svc: svc}        │ Build the clerk, attach the manager, return a pointer     │
// └──────────────────────────────────┴───────────────────────────────────────────────────────────┘















// WHY: holdRequest describes the JSON the client sends: {"user_id": "kshitish"}.
//      Small h = private: only this package needs it.
// WHY: func (h *Handler) HoldSeat(w, r) has the exact handler shape from M1, so the router can call it.
// WHY: json.NewDecoder(r.Body).Decode(&req) reads JSON FROM the request into req
//      (the opposite of Encode in M1). &req = "here's the address, fill it in".
//      (C++: like passing Booking& so the function can write into it.)
// WHY: err != nil → the body wasn't valid JSON. req.UserID == "" → user_id is missing.
//      || = "or". Either way the CLIENT made a mistake → 400 Bad Request.
// WHY: map[string]string{"error": "..."} becomes {"error":"..."}, a simple JSON error reply.
// WHY: return after the error reply, so the function stops. (Nothing else may be written after it.)

type holdRequest struct {
	UserID string `json:"user_id"`
}

func (h *Handler) HoldSeat(w http.ResponseWriter, r *http.Request) {
	var req holdRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == "" {
		utils.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "user_id is required"})
		return
	}

	// ── M5 STEP 2b: HoldSeat handler, part 2: read the URL, call the service, reply ──
	// WHY: r.PathValue("movieID") reads the {movieID} part of the route pattern (Go 1.22+).
	//      Route "POST /movies/{movieID}/seats/{seatID}/hold" + URL /movies/inception/seats/A1/hold
	//      → movieID = "inception", seatID = "A1".
	// WHY: b, err := ... receives BOTH return values of Service.HoldSeat.
	// WHY: errors.Is(err, ErrSeatAlreadyBooked) asks "is this error our sentinel?" → 409 Conflict.
	//      (Better than err == ... because it still works if the error gets wrapped later.)
	// WHY: err.Error() gives the error's text: "seat already booked".
	// WHY: Any OTHER error is our fault (the server's) → 500, and we don't leak details to the client.
	// WHY: Success → 201 Created ("a new hold was made") + the booking as JSON.
	movieID := r.PathValue("movieID")
	seatID := r.PathValue("seatID")

	b, err := h.svc.HoldSeat(movieID, seatID, req.UserID)
	if errors.Is(err, ErrSeatAlreadyBooked) {
		utils.WriteJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	utils.WriteJSON(w, http.StatusCreated, b)
}

// ── M5 STEP 3: ListSeats handler: which seats of this movie are taken? ──
// WHY: GET /movies/{movieID}/seats → read movieID from the URL, ask the Service, reply 200 + JSON list.
// WHY: No body to decode: a GET request only asks for data, it doesn't send any.
// WHY: If nothing is booked, ListBookings returns a nil slice, and json turns nil into null.
//      A frontend expects a list, so we swap nil for an empty slice → json writes [] instead of null.
func (h *Handler) ListSeats(w http.ResponseWriter, r *http.Request) {
	movieID := r.PathValue("movieID")
	bookings := h.svc.ListBookings(movieID)
	if bookings == nil {
		bookings = []Booking{}
	}
	utils.WriteJSON(w, http.StatusOK, bookings)
}

//! ════════════════ M5 STEP 2a EXPLAINED: holdRequest + HoldSeat (part 1) ════════════════
//!
//! BIG PICTURE: the client sends  POST /movies/inception/seats/A1/hold  with body {"user_id":"kshitish"}.
//! This code READS that body and CHECKS it. If it's broken or empty → reply 400 and stop.
//! (Cinema analogy: the clerk checks you filled in your name on the form before going to the manager.)
//!
//! ── type holdRequest struct { ──
//!   type         → "I'm creating a new type"
//!   holdRequest  → its name. small h = PRIVATE: only package booking uses it (main.go never needs it)
//!   struct       → a box of data
//!   {            → opens the field list
//! WHY a struct? Decode needs a Go "shape" to pour the JSON into. This struct IS the shape of the body.
//!
//! ── UserID string `json:"user_id"` ──
//!   UserID             → field name. CAPITAL U = exported, so package json can SEE it and fill it.
//!                        (A small u would be invisible to json → it would stay "" forever!)
//!   string             → the user id is text, like "kshitish"
//!   `json:"user_id"`   → struct tag: "in the JSON, this field is called user_id"
//!                        JSON {"user_id":"kshitish"}  ──Decode──►  req.UserID = "kshitish"
//!
//! ── } ── closes the struct
//!
//! ── func (h *Handler) HoldSeat(w http.ResponseWriter, r *http.Request) { ──
//!   func                 → a function starts
//!   (h *Handler)         → RECEIVER: attaches HoldSeat to Handler, called as h.HoldSeat.
//!                          h = the Handler (like C++ "this"); * = work on the one real Handler
//!   HoldSeat             → name. CAPITAL H = public, so main.go can register it as a route (Step 4)
//!   w http.ResponseWriter → the "pen": where we WRITE the reply (status code, headers, JSON)
//!   r *http.Request       → the "letter": everything the client SENT (URL, headers, body)
//!                          * = pointer, so the whole request isn't copied
//!   {                    → body starts
//! WHY this exact shape? It's the same (w, r) shape as the M1 handler. The router (ServeMux)
//! only accepts functions shaped like this, so it can call h.HoldSeat for every matching request.
//! NOTE: no return value. A handler "answers" by writing into w, not by returning something.
//!
//! ── var req holdRequest ──
//!   var          → declare a variable
//!   req          → its name (short for "request")
//!   holdRequest  → its type, the struct above
//! WHY var and not :=? We have no value to assign yet. var gives the ZERO VALUE: req.UserID = "".
//! Decode will fill it in on the next line.
//!
//! ── if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == "" { ──
//! Read it in 3 parts:   if  [1. RUN]  ;  [2. CHECK]  {
//!   json              → the encoding/json package (that's why we imported it)
//!   .NewDecoder(...)  → create a JSON READER
//!   r.Body            → ...that reads from the request body (the {"user_id":"kshitish"} text)
//!   .Decode(&req)     → read the JSON and pour it INTO req
//!   &req              → the ADDRESS of req, so Decode can write into OUR variable.
//!                       Without &, Decode would fill a copy and req would stay empty.
//!                       (C++: passing holdRequest& instead of holdRequest)
//!   err :=            → Decode returns an error: nil if the JSON was fine
//!   ;                 → separator: "first run that, then check this"
//!   err != nil        → CHECK 1: was the JSON broken? e.g. body = {user_id: oops
//!   ||                → "OR" (same as C++)
//!   req.UserID == ""  → CHECK 2: valid JSON but no user_id? e.g. body = {}
//!   {                 → if EITHER check is true, run the block below
//! Encode (M1) vs Decode (M5):
//!   Encode:  Go value ──► JSON text   (we SEND a reply)
//!   Decode:  JSON text ──► Go value   (we READ a request)
//!
//! ── utils.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "user_id is required"}) ──
//!   utils.WriteJSON       → YOUR helper from M1 Step 3 (sets header, status, writes JSON)
//!   w                     → write into the reply
//!   http.StatusBadRequest → the constant 400 = "the CLIENT sent something wrong"
//!   map[string]string{…}  → a quick key→value map, no struct needed
//!   "error": "user_id…"   → becomes the JSON {"error":"user_id is required"}
//! WHY 400? The mistake is the client's (missing or broken data), not the server's (that'd be 500).
//! WHY not check WriteJSON's error here? We're already on the failure path, and we can't send a
//! second reply. The M1 handler logs it; here we keep it short.
//!
//! ── return ──
//! Leave the function NOW. The reply is already written; nothing else may be written after it.
//! Without return, the code would carry on and try to book the seat anyway. 💥
//!
//! ── } } ── closes the if, then closes the function
//!
//! 🎬 THE FLOW, 3 CASES:
//!   body {"user_id":"kshitish"}  → Decode ok, UserID filled → skip the if → (Step 2b: book the seat)
//!   body {}                      → Decode ok, UserID ""     → 400 {"error":"user_id is required"} → stop
//!   body {oops                   → Decode fails, err != nil → 400 {"error":"user_id is required"} → stop



