// Matiss Smits G251RDC067
// Resources used: Concurrent Chunk Sorting lab (sections 3 and 6), starter files, ChatGPT (Codex)

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Matiss"
	StudentSurname = "Smits"
	StudentID      = "G251RDC067"
)

// ChunkCount returns the number of chunks required by the lab.
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}
	return int(math.Ceil(math.Sqrt(float64(n))))
}

// SplitChunks puts the larger chunks first.
func SplitChunks(nums []int, k int) [][]int {
	// ChatGPT, Where do the extra numbers go?
	// For 10 numbers and 4 chunks, each gets 2 and the first 2 get one more.
	chunks := make([][]int, k)
	base, extra := len(nums)/k, len(nums)%k
	start := 0
	for i := range chunks {
		end := start + base
		if i < extra {
			end++
		}
		chunks[i] = nums[start:end]
		start = end
	}
	return chunks
}

// MergeTwo combines two sorted slices without changing either one.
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
	return append(merged, b[j:]...)
}

// MergeAll merges pairs until only one sorted slice remains.
func MergeAll(chunks [][]int) []int {
	// ChatGPT, What if there's an odd chunk left?
	// Carry it into the next round so none of its numbers get lost.
	if len(chunks) == 0 {
		return nil
	}
	for len(chunks) > 1 {
		next := make([][]int, 0, (len(chunks)+1)/2)
		for i := 0; i < len(chunks); i += 2 {
			if i+1 == len(chunks) {
				next = append(next, chunks[i])
			} else {
				next = append(next, MergeTwo(chunks[i], chunks[i+1]))
			}
		}
		chunks = next
	}
	return chunks[0]
}

// SortChunks runs one goroutine per chunk and waits for all of them.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// ChatGPT, Why is Wait outside the loop?
	// Waiting inside would finish each sort before starting the next one.
	var wg sync.WaitGroup
	wg.Add(len(chunks))
	for _, chunk := range chunks {
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort sorts a copy of nums.
func ConcurrentSort(nums []int) []int {
	// ChatGPT, Why copy before splitting?
	// The chunks share their backing array and SortChunk sorts in place.
	data := make([]int, len(nums))
	copy(data, nums)
	chunks := SplitChunks(data, ChunkCount(len(data)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per nonblank line.
func ParseNumbers(text string) ([]int, error) {
	// ChatGPT, Do blank lines count for errors?
	// Yes. Use the original line index plus one, even when skipping blanks.
	var nums []int
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
