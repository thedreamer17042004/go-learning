package main

import "fmt"

func main() {

	text := "Go is fun and Go is fast and simple go is great and Go is easy to learn and Go is powerful and Go is efficient and Go is concurrent and Go is expressive and Go is scalable and Go is reliable and Go is productive and Go is versatile and Go is modern and Go is open-source and Go is cross-platform and Go is community-driven and Go is well-documented and Go is widely adopted and Go is continuously evolving"
	counts := countWords(text)

	for word, count := range counts {
		fmt.Printf("%s: %d\n", word, count)
	}

	word, freq := mostFrequent(counts)
	fmt.Printf("Từ xuất hiện nhiều nhất: %q, số lần xuất hiện: %d\n", word, freq)
}
