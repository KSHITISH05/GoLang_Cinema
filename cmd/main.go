// ── M0 STEP 3: Your first Go program ──
// WHY: "package main" tells Go: build this folder into a program you can run.
//      Every .go file must start with a package line. (C++: no equivalent; the file that has main() is the program.)
// WHY: "import" brings in another package. fmt = "format", Go's printing package. (C++: #include <iostream>)
// WHY: func main() is where the program starts. No arguments, no return value.
//      (C++: int main(). Go has no return code here; use os.Exit if you ever need one.)
// WHY: fmt.Println prints a line. Capital P = exported (public) from package fmt.
//      In Go, a capital first letter means public and a small letter means private. (C++: public:/private:)
package main
import "fmt"

func main(){
	fmt.Println("Cinema booking server is running...")
}
