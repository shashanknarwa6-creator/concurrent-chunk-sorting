// shashanksagar Narwa 251ADB118
// Resources used: Claude (Anthropic)
// Claude conversation: https://claude.ai/share/5383fdb3-b069-46a3-863a-8e415f513ebc

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "shashanksagar"
	StudentSurname = "Narwa"
	StudentID      = "251ADB118"
)

// ChunkCount returns ceil(sqrt(n)), but never fewer than 4.
func ChunkCount(n int) int {
	count := 4
	for count*count < n {
		count++
	}
	return count
}

// SplitChunks splits nums into exactly k chunks.
func SplitChunks(nums []int, k int) [][]int {
	if k <= 0 {
		return nil
	}

	chunks := make([][]int, k)
	size := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		chunkSize := size
		if i < extra {
			chunkSize++
		}

		end := start + chunkSize
		chunks[i] = nums[start:end]
		start = end
	}

	return chunks
}

// AI reference (Claude): Asked how to merge two sorted slices
// using two indexes. Used the comparison and remaining-elements approach.
// MergeTwo merges two sorted slices into one new sorted slice.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	result = append(result, a[i:]...)
	result = append(result, b[j:]...)

	return result
}
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}
	cur := chunks
	for len(cur) > 1 {
		var next [][]int
		for i := 0; i < len(cur); i += 2 {
			if i+1 < len(cur) {
				next = append(next, MergeTwo(cur[i], cur[i+1]))
			} else {
				next = append(next, cur[i])
			}
		}
		cur = next
	}
	return cur[0]
}

// AI reference (Claude): Asked how goroutines and sync.WaitGroup
// can sort every chunk concurrently and wait for all of them.
func SortChunks(chunks [][]int, sortFn func([]int)) {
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

// ConcurrentSort returns a new sorted slice without changing nums.
func ConcurrentSort(nums []int) []int {
	data := make([]int, len(nums))
	copy(data, nums)

	k := ChunkCount(len(data))
	chunks := SplitChunks(data, k)

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// AI reference (Claude): Asked how to read integers line by line,
// skip blank lines and report invalid input with the correct line number.
func ParseNumbers(text string) ([]int, error) {
	var nums []int

	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %q is not a valid integer", i+1, line)
		}

		nums = append(nums, n)
	}

	return nums, nil
}
