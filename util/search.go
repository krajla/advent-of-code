package util

import "sort"

const (
	SearchLower  = -1
	SearchMatch  = 0
	SearchHigher = 1
)

// BinarySearch probes values in [lo, hi] and returns the smallest v where cmp(v) <= 0.
// cmp returns SearchHigher (>0), SearchLower (<0), or SearchMatch (0).
// If no value matches, it returns hi+1 and false.
func BinarySearch(lo, hi int, cmp func(v int) int) (int, bool) {
	i, found := sort.Find(hi-lo+1, func(k int) int {
		return cmp(lo + k)
	})
	return lo + i, found
}
