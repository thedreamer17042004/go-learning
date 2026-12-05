package main

import "strings"

/*
Bài toán: Đếm tần suất xuất hiện của các từ (Word Counter)
Cho một chuỗi văn bản text. Hãy viết một hàm trong Go thực hiện:

Tách chuỗi thành các từ (không phân biệt chữ hoa, chữ thường).

Đếm số lần xuất hiện của mỗi từ.

Tìm và in ra từ xuất hiện nhiều nhất cùng số lần xuất hiện của nó.

*/

func countWords(text string) map[string]int {
	counts := make(map[string]int)
	words := strings.Fields(strings.ToLower(text))

	for _, word := range words {
		counts[word]++
	}

	return counts
}

func mostFrequent(counts map[string]int) (string, int) {
	maxWord := ""
	maxCount := 0
	for word, count := range counts {
		if count > maxCount {
			maxCount = count
			maxWord = word
		}
	}
	return maxWord, maxCount
}
