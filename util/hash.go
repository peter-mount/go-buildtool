package util

import "hash/fnv"

const alphabet = "abcdefghijklmnopqrstuvwxyz0123456789"

// SimpleHash takes one or more strings and returns a short, reproducible, alphanumeric hash.
func SimpleHash(parts ...string) string {
	h := fnv.New64a()
	for _, part := range parts {
		_, _ = h.Write([]byte(part))
		// Use a null byte as a separator to prevent collisions between ("a", "bc") and ("ab", "c").
		_, _ = h.Write([]byte{0})
	}
	sum := h.Sum64()

	// Handle the zero case
	if sum == 0 {
		return string(alphabet[0])
	}

	// Encode the uint64 into Base36
	res := make([]byte, 0, 14)
	for sum > 0 {
		res = append(res, alphabet[sum%uint64(len(alphabet))])
		sum /= uint64(len(alphabet))
	}

	return string(res)
}
