// Anna Berzina 221RDB123
// https://chatgpt.com/share/6b1e78d6-f8b0-83ed-b2d6-6080245d8b72
package main

import "sync"

const (
	StudentName    = "Anna"
	StudentSurname = "Berzina"
	StudentID      = "221RDB123"
)

func ChunkCount(n int) int {
	k := 4
	// grow k until k*k >= n, so k = ceil(sqrt(n)) (and at least 4)
	for k*k < n {
		k++
	}
	return k
}

func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	size := len(nums) / k  //every chunk gets at least this
	extra := len(nums) % k //the first `extra` chunks get 1etxra
	start := 0
	for i := 0; i < k; i++ {
		end := start + size
		if i < extra {
			end++
		}
		chunks[i] = nums[start:end]
		start = end
	}
	return chunks
}

// used ai to get idea on merging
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
	//one slice is used up append whatever is left of other
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

func MergeAll(chunks [][]int) []int { //mergeall merges sorted chunks into one sorted slice
	result := []int{}
	for _, chunk := range chunks { //merge the next chunk intosorted result
		result = MergeTwo(result, chunk)
	}
	return result
}

// used ai here understand and get idea to code for groutine and the understand of syntax
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1) // before starting goroutine
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait() // waiting till goroutine has called Done
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// TODO
	return nil
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// TODO
	return nil, nil
}
