// BARRY ABDOURAHAMANE 260ADB181
// Resources used: Tour of Go, Go standard library docs; AI (ChatGPT): prompt "explain lab instructions, Go course concepts, and check code snippets" Link: https://chatgpt.com/share/6b1bb6cf-859c-83eb-ba16-67e309a488c9

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "BARRY"
	StudentSurname = "ABDOURAHAMANE"
	StudentID      = "260ADB181"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	// Round up sqrt(n) and keep at least 4 chunks.
	count := int(math.Ceil(math.Sqrt(float64(n))))
	if count < 4 {
		return 4
	}
	return count
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	// First n%k chunks get one extra element.
	chunks := make([][]int, k)
	base := len(nums) / k
	rem := len(nums) % k
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < rem {
			size++
		}
		chunks[i] = nums[start : start+size]
		start += size
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	// Merge two sorted slices without mutating inputs.
	out := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			out = append(out, a[i])
			i++
		} else {
			out = append(out, b[j])
			j++
		}
	}
	out = append(out, a[i:]...)
	out = append(out, b[j:]...)
	return out
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// Merge chunks one by one into a single sorted slice.
	var merged []int
	for _, chunk := range chunks {
		merged = MergeTwo(merged, chunk)
	}
	return merged
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// Run each chunk sort concurrently and wait for completion.
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// Copy input first so sorting chunks never mutates nums.
	copied := make([]int, len(nums))
	copy(copied, nums)
	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// Parse non-empty lines as integers and include 1-based line numbers on error.
	lines := strings.Split(text, "\n")
	var nums []int
	for i, line := range lines {
		lineNum := i + 1
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		n, err := strconv.Atoi(trimmed)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNum, err)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
