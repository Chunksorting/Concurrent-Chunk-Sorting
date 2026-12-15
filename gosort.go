// Fabian Dehnbostel 260AIM015
// Resources used: GO Website https://go.dev/ YouTube https://www.youtube.com/watch?v=SOLcD9oHVfY

package main

import(
	"math"
	"sync"
	"strconv"
    "strings"
	"fmt"
    
) 

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Fabian"
	StudentSurname = "Dehnbostel"
	StudentID      = "260AIM015"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	
    if n <= 16 {
        return 4
    }

    return int(math.Ceil(math.Sqrt(float64(n))))
}
	

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	
	if k <= 0 {
		return nil
	}

	basis := len(nums) / k
	rest := len(nums) % k

	chunks := make([][]int, k)

	start := 0

	for i:= 0; i< k; i++{

		size := basis

		if i< rest{

			size++
		}

		chunks[i] = make([]int, size)
		
		copy(chunks[i], nums[start:start+size])

		start += size
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	
	merged := make ([]int, 0, len(a)+len(b))

	i := 0
	j:= 0

	for i < len(a) && j < len(b) {

		if a[i] <= b[j] {

			merged = append(merged, a[i])
			i++
		} else{

			merged = append(merged, b[j])
			j++
		}
	}

	merged = append(merged, a[i:]...)
	merged = append(merged, b[j:]...)

	return merged
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	

	results := []int{}

	for _, chunk := range chunks{

		results = MergeTwo(results, chunk)
	}
	return results
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {

	// I watched the YouTube video here. https://www.youtube.com/watch?v=SOLcD9oHVfY 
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
	
	if len(nums) == 0 {
		return [] int{}
	}

	k:= ChunkCount(len(nums))
	chunks := SplitChunks(nums,k)

	SortChunks(chunks, SortChunk)


	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	
	lines := strings.Split(text, "\n")
	
	numbers := []int{}

	for i, line:= range lines{

		line = strings.TrimSpace(line)

		if line == ""{
			continue
		}


		number, err := strconv.Atoi(line)
		if err != nil{
			return nil, fmt.Errorf("invalid number on line %d: %w", i+1, err)

		}
		

		numbers = append(numbers, number)
	}

	return numbers, nil
}
