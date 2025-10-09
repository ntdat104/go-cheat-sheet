package main

import (
	"fmt"
	"strings"
	"unicode"
)

func main() {
	s := " Hello, GoLang! "

	fmt.Println("==== 1. Comparison ====")
	fmt.Println(strings.Compare("a", "b"))     // -1
	fmt.Println(strings.EqualFold("Go", "go")) // true

	fmt.Println("\n==== 2. Contains & Searching ====")
	fmt.Println(strings.Contains(s, "Go"))                 // true
	fmt.Println(strings.ContainsAny("team", "i"))          // false
	fmt.Println(strings.ContainsRune("gopher", 'p'))       // true
	fmt.Println(strings.HasPrefix("gopher", "go"))         // true
	fmt.Println(strings.HasSuffix("filename.txt", ".txt")) // true
	fmt.Println(strings.Index("hello", "l"))               // 2
	fmt.Println(strings.IndexAny("team", "aeiou"))         // 1
	fmt.Println(strings.IndexByte("hello", 'o'))           // 4
	fmt.Println(strings.IndexRune("héllo", 'é'))           // 1
	fmt.Println(strings.LastIndex("hello", "l"))           // 3
	fmt.Println(strings.LastIndexAny("hello", "ol"))       // 4
	fmt.Println(strings.LastIndexByte("hello", 'l'))       // 3

	fmt.Println("\n==== 3. Splitting & Joining ====")
	fmt.Println(strings.Split("a,b,c", ","))          // [a b c]
	fmt.Println(strings.SplitN("a,b,c", ",", 2))      // [a b,c]
	fmt.Println(strings.SplitAfter("a,b,c", ","))     // [a, b, c]
	fmt.Println(strings.SplitAfterN("a,b,c", ",", 2)) // [a, b,c]
	fmt.Println(strings.Fields("  foo bar  baz "))    // [foo bar baz]
	fmt.Println(strings.FieldsFunc("a,b;c", func(r rune) bool {
		return r == ',' || r == ';'
	})) // [a b c]
	fmt.Println(strings.Join([]string{"a", "b", "c"}, "-")) // a-b-c

	fmt.Println("\n==== 4. Case Conversion ====")
	fmt.Println(strings.ToLower("GoLang")) // golang
	fmt.Println(strings.ToUpper("GoLang")) // GOLANG
	fmt.Println(strings.ToTitle("go"))     // GO
	fmt.Println(strings.ToLowerSpecial(unicode.TurkishCase, "İSTANBUL"))
	fmt.Println(strings.ToUpperSpecial(unicode.TurkishCase, "istanbul"))
	fmt.Println(strings.ToTitleSpecial(unicode.TurkishCase, "istanbul"))

	fmt.Println("\n==== 5. Counting ====")
	fmt.Println(strings.Count("cheese", "e")) // 3

	fmt.Println("\n==== 6. Replacement ====")
	fmt.Println(strings.Replace("oink oink oink", "oink", "moo", 2)) // moo moo oink
	fmt.Println(strings.ReplaceAll("foo", "o", "e"))                 // fee
	fmt.Println(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) {
			return unicode.ToUpper(r)
		}
		return r
	}, "Hello, Go!")) // HELLO, GO!

	fmt.Println("\n==== 7. Trimming ====")
	fmt.Println(strings.Trim("!!hello!!", "!"))    // hello
	fmt.Println(strings.TrimSpace("  hello  "))    // hello
	fmt.Println(strings.TrimPrefix("hello", "he")) // llo
	fmt.Println(strings.TrimSuffix("hello", "lo")) // hel
	fmt.Println(strings.TrimLeft("xxHi", "x"))     // Hi
	fmt.Println(strings.TrimRight("Hi!!", "!"))    // Hi
	fmt.Println(strings.TrimFunc("123abc456", func(r rune) bool {
		return unicode.IsDigit(r)
	})) // abc
	fmt.Println(strings.TrimLeftFunc("123abc", unicode.IsDigit))  // abc
	fmt.Println(strings.TrimRightFunc("abc123", unicode.IsDigit)) // abc

	fmt.Println("\n==== 8. Repetition ====")
	fmt.Println(strings.Repeat("ab", 3)) // ababab

	fmt.Println("\n==== 9. Builder & Reader ====")
	var b strings.Builder
	b.WriteString("Hello")
	b.WriteRune(',')
	b.WriteString(" Go")
	fmt.Println(b.String()) // Hello, Go

	r := strings.NewReader("Hello Reader")
	buf := make([]byte, 5)
	n, _ := r.Read(buf)
	fmt.Println(string(buf[:n])) // Hello

	fmt.Println("\n==== 10. Replacer ====")
	replacer := strings.NewReplacer("<", "&lt;", ">", "&gt;")
	fmt.Println(replacer.Replace("a<b>c")) // a&lt;b&gt;c

	fmt.Println("\n==== 11. Other Utilities ====")
	fmt.Println(strings.Clone("hello")) // hello
	before, after, found := strings.Cut("a=b", "=")
	fmt.Println(before, after, found) // a b true
}
