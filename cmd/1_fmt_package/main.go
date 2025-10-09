package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	/* ================================================== fmt.Print ================================================== */
	fmt.Print("Hello")
	fmt.Print("World")
	fmt.Print("!") // Output: HelloWorld!

	fmt.Print("\n")                     // Add newline
	fmt.Print("Hello ", "World", "!\n") // Output: Hello World!

	/* ================================================== fmt.Println ================================================== */
	fmt.Println("Hello", "World", "!") // Output: Hello World !

	fmt.Println("Line 1")
	fmt.Println("Line 2")

	// fmt.Println can print any type
	name := "Go"
	version := 1.22
	fmt.Println("Language:", name, "Version:", version)
	// Output: Language: Go Version: 1.22

	/* ================================================== fmt.Printf ================================================== */
	fmt.Printf("Hello %s!\n", "World") // Output: Hello World!

	// Common format verbs:
	fmt.Printf("Integer: %d\n", 42)       // %d - decimal integer
	fmt.Printf("Float: %f\n", 3.14159)    // %f - float
	fmt.Printf("String: %s\n", "Golang")  // %s - string
	fmt.Printf("Boolean: %t\n", true)     // %t - boolean
	fmt.Printf("Character: %c\n", 65)     // %c - character (A)
	fmt.Printf("Type: %T\n", 3.14)        // %T - type of variable
	fmt.Printf("Pointer: %p\n", &version) // %p - pointer address

	// Float formatting
	fmt.Printf("Pi (2 decimals): %.2f\n", 3.14159)
	fmt.Printf("Pi (5 decimals): %.5f\n", 3.14159)

	// Combine strings, integers, etc.
	age := 25
	fmt.Printf("%s is %d years old.\n", name, age)

	/* ================================================== fmt.Sprintf ================================================== */
	s1 := fmt.Sprint("Go", "Lang", 2025)
	s2 := fmt.Sprintln("Go", "Lang", 2025) // includes space + newline
	s3 := fmt.Sprintf("Hello, %s! %d + %d = %d", "Gopher", 2, 3, 2+3)
	fmt.Print(s1, "\n", s2, s3, "\n")

	/* ================================================== fmt.Errorf ================================================== */
	err2 := fmt.Errorf("error: invalid user id %d", 123)
	fmt.Println(err2)

	/* ================================================== FORMAT VERBS EXAMPLES ================================================== */
	type User struct {
		Name string
		Age  int
	}
	u := User{"Tí", 21}

	fmt.Printf("%%v  → %v\n", u)  // default
	fmt.Printf("%%+v → %+v\n", u) // include field names
	fmt.Printf("%%#v → %#v\n", u) // Go syntax representation
	fmt.Printf("%%T  → %T\n", u)  // type
	fmt.Printf("%%p  → %p\n", &u)

	/* ================================================== io.Writer ================================================== */
	fmt.Println("\n=== 3. Write to io.Writer ===")
	f, err := os.Create("output.txt")
	if err != nil {
		fmt.Println("Error creating file:", err)
		return
	}
	defer f.Close()
	fmt.Fprint(f, "This is written using Fprint.\n")
	fmt.Fprintf(f, "Current time: %v\n", time.Now())
	fmt.Fprintln(f, "End of file writing example.")
	fmt.Println("→ Written to output.txt")

	/* ================================================== Scan from stdin ================================================== */
	var name2 string
	fmt.Print("Enter your name: ")
	fmt.Scanln(&name2)
	fmt.Printf("Hello, %s!\n", name2)

	/* ================================================== Scan from string ================================================== */
	str := "42  3.14     Go"
	var i int
	var fnum float64
	var word string
	fmt.Sscan(str, &i, &fnum, &word)
	fmt.Printf("Scanned from string → i=%d, f=%.2f, word=%s\n", i, fnum, word)

	str2 := "John 25"
	var user string
	var age2 int
	fmt.Sscanf(str2, "%s %d", &user, &age2)
	fmt.Printf("Sscanf parsed → user=%s, age=%d\n", user, age2)

	/* ================================================== SCAN FROM io.Reader ================================================== */
	r := strings.NewReader("Golang 2025")
	var lang string
	var year int
	fmt.Fscan(r, &lang, &year)
	fmt.Printf("Read from io.Reader → lang=%s, year=%d\n", lang, year)
}
