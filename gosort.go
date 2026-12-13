// Akram Mammedov 251ADB131
// Resources used: ChatGPT (OpenAI), assistance in this conversation; Go standard library documentation.
// AI assistance: implementation guidance for the seven required functions. Add this conversation's share URL here before submission.

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces.
const (
	StudentName    = "Akram"
	StudentSurname = "Mammedov"
	StudentID      = "251ADB131"
)

// ChunkCount returns ceil(sqrt(n)), but never fewer than 4.
func ChunkCount(n int) int {
	if n <= 0 {
		return 4
	}
	count := int(math.Ceil(math.Sqrt(float64(n))))
	if count < 4 {
		return 4
	}
	return count
}

// SplitChunks divides nums into exactly k chunks, with larger chunks first.
// The result uses independent slices, so sorting a chunk cannot alter nums.
func SplitChunks(nums []int, k int) [][]int {
	if k <= 0 {
		return [][]int{}
	}

	chunks := make([][]int, k)
	baseSize := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		size := baseSize
		if i < extra {
			size++
		}
		chunks[i] = make([]int, size)
		copy(chunks[i], nums[start:start+size])
		start += size
	}
	return chunks
}

// MergeTwo merges two sorted slices into a new sorted slice without modifying
// either input. It uses two indexes to select the next smallest value.
func MergeTwo(a, b []int) []int {
	merged := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			merged = append(merged, a[i])
			i++
		} else {
			merged = append(merged, b[j])
			j++
		}
	}
	merged = append(merged, a[i:]...)
	merged = append(merged, b[j:]...)
	return merged
}

// MergeAll combines all sorted chunks by repeatedly using MergeTwo.
func MergeAll(chunks [][]int) []int {
	result := []int{}
	for _, chunk := range chunks {
		result = MergeTwo(result, chunk)
	}
	return result
}

// SortChunks starts one goroutine per chunk and waits for every sort to finish.
// WaitGroup coordinates completion; each goroutine works on a distinct chunk.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	wg.Add(len(chunks))

	for _, chunk := range chunks {
		go func(current []int) {
			defer wg.Done()
			sortFn(current)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort copies nums before splitting, so the caller's slice is unchanged.
func ConcurrentSort(nums []int) []int {
	copied := make([]int, len(nums))
	copy(copied, nums)

	chunks := SplitChunks(copied, ChunkCount(len(copied)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers parses one integer per line and reports the original line number
// for the first invalid non-blank line.
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	numbers := make([]int, 0, len(lines))

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		number, err := strconv.Atoi(trimmed)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, trimmed)
		}
		numbers = append(numbers, number)
	}
	return numbers, nil
}
