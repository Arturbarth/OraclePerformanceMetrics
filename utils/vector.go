package utils

// Extend is deprecated. Use append instead.
// Example: slice = append(slice, element)
// Deprecated: This function will be removed in future versions. Please update your code to use the built-in append function.
func Extend(slice []string, element string) []string {
	n := len(slice)
	if n == cap(slice) {
		newSlice := make([]string, len(slice), 2*len(slice)+1)
		copy(newSlice, slice)
		slice = newSlice
	}
	slice = slice[0 : n+1]
	slice[n] = element
	return slice
}
