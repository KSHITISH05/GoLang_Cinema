// ── M0 STEP 3: Your first Go program ──
// WHY: "package main" tells Go: build this folder into a program you can run.
//      Every .go file must start with a package line. (C++: no equivalent; the file that has main() is the program.)
// WHY: "import" brings in another package. fmt = "format", Go's printing package. (C++: #include <iostream>)
// WHY: func main() is where the program starts. No arguments, no return value.
//      (C++: int main(). Go has no return code here; use os.Exit if you ever need one.)
// WHY: fmt.Println prints a line. Capital P = exported (public) from package fmt.
//      In Go, a capital first letter means public and a small letter means private. (C++: public:/private:)
package main
import (
	"fmt"
	"log"
	"net/http"//  net/http is Go's built-in web server package. You need no framework (no Express, no Boost.Beast); the standard library is enough.
    "github.com/KSHITISH05/GoLang_Cinema/internal/utils"
	"github.com/KSHITISH05/GoLang_Cinema/internal/booking"
)

// ── M1 STEP 2a: The Movie struct (type it ABOVE func main, outside any function) ──
// WHY: A struct groups related fields into one type. (C++: struct Movie { std::string id; ... };)
// WHY: Fields start with a CAPITAL letter so package json can see them (exported).
//      A small-letter field would be private, and json would silently skip it.
// WHY: The `json:"id"` part is a struct tag: a label that tells json which key name to use.
//      Without it, the JSON key would be "ID". With it, the key is "id". (C++: no equivalent.)
type Movie struct {
	ID string `json:"id"`
	Title string `json:"title"`
	Rows int `json:"rows"`
	SeatsPerRow int `json:"seats_per_row"`
}

func main(){
	fmt.Println("Cinema booking server is running...")
    mux := http.NewServeMux()
	mux.HandleFunc("GET /movies", func(w http.ResponseWriter, r *http.Request) {
		// ── M1 STEP 2b: Reply with JSON (REPLACE the Fprintln line with these lines) ──
		// WHY: []Movie{...} is a slice literal: a list of Movies created in place. (C++: std::vector<Movie>{...})
		// WHY: The Content-Type header tells the client "this reply is JSON, not plain text".
		// WHY: json.NewEncoder(w) writes JSON straight into the reply. Encode turns Go values into JSON text.
		 movies := []Movie{
                        {ID: "inception", Title: "Inception", Rows: 5, SeatsPerRow: 8},
                        {ID: "dune", Title: "Dune: Part Two", Rows: 4, SeatsPerRow: 6},
                }

				 if err := utils.WriteJSON(w, http.StatusOK, movies); err != nil {
					log.Println("write movies:", err)
				}


		// ── M1 STEP 4: Use the helper ──
		// WHY: REPLACE the 2 lines above (Header().Set and Encode) with one call.
		//      http.StatusOK is the named constant for 200.
		// WHY: If writing fails, we log it. We can't send an error reply, because
		//      the status is already sent. (Go: never silently ignore an error.)
	})

	// ── M5 STEP 4: Wire the layers together and register the routes ──
	// WHY: This is where the 3 layers are built, bottom to top, and handed to each other
	//      (dependency injection): store → service → handler. In M7 only the first line changes.
	// WHY: h.HoldSeat WITHOUT () is a "method value": we hand the router the function itself,
	//      bound to h, instead of calling it now. The router calls it later, once per request.
	//      (C++: like std::bind(&Handler::HoldSeat, h) or a lambda capturing h.)
	// WHY: {movieID} and {seatID} in the pattern are what r.PathValue reads in the handler.
	// WHY: These lines go BEFORE ListenAndServe, because ListenAndServe blocks forever.
	store := booking.NewMemoryStore()
	svc := booking.NewService(store)
	h := booking.NewHandler(svc)

	mux.HandleFunc("POST /movies/{movieID}/seats/{seatID}/hold", h.HoldSeat)
	mux.HandleFunc("GET /movies/{movieID}/seats", h.ListSeats)

	log.Fatal(http.ListenAndServe(":8080", mux))
	


// 	Why one space matters: a Go route pattern has this shape:
// "[METHOD] [HOST]/path"
// "GET /movies"   → METHOD = GET, any host, path = /movies   ✅
// "GET/movies"    → no method; HOST = "GET", path = /movies   ❌
// Without the space, Go thinks GET is a website name (like example.com). Your route then only answers requests sent to a site called "GET". Your curl asked localhost, so nothing matched, and you got 404 page not found ("no room for this visitor").

// 	What each line means:
// ┌──────────────────────────────────────────┬───────────────────────────────────────────────────┐
// │                   Line                   │                      Meaning                      │
// ├──────────────────────────────────────────┼───────────────────────────────────────────────────┤
// │ mux := http.NewServeMux()                │ Create the router (the reception desk). :=        │
// │                                          │ declares and assigns (C++: auto).                 │
// ├──────────────────────────────────────────┼───────────────────────────────────────────────────┤
// │ mux.HandleFunc("GET /movies", func(...)  │ "When someone asks for GET /movies, run this      │
// │ {                                        │ function." The function is written inline (C++: a │
// │                                          │  lambda).                                         │
// ├──────────────────────────────────────────┼───────────────────────────────────────────────────┤
// │ fmt.Fprintln(w, "movies will go here")   │ Write this text into the reply w.                 │
// ├──────────────────────────────────────────┼───────────────────────────────────────────────────┤
// │ })                                       │ } closes the function and ) closes HandleFunc(.   │
// ├──────────────────────────────────────────┼───────────────────────────────────────────────────┤
// │ log.Fatal(http.ListenAndServe(":8080",   │ Start the server on port 8080 using our router.   │
// │ mux))                                    │ If it fails, print the error and exit.            │
// └──────────────────────────────────────────┴───────────────────────────────────────────────────┘

	// ── M1 STEP 1: A web server that answers GET /movies ──
	// WHY: A ServeMux matches each incoming URL to the function that handles it.
	//      Think of it as a reception desk that sends each visitor to the right room.
	//      (C++: like std::map<std::string, std::function<void(Request, Response)>>.)
	// WHY: "GET /movies" = method + path. Go 1.22+ understands the method part.
	// WHY: The handler gets w (where you write the reply) and r (the incoming request).
	//      r is a pointer (*http.Request) so Go doesn't copy the whole request. (C++: const Request*)
	// WHY: ListenAndServe blocks forever, serving requests. It only returns if it fails
	//      (e.g. port 8080 is already in use). log.Fatal prints that error and exits.

	
}
