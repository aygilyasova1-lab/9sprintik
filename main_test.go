package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements(t *testing.T) {
	size := 100

	data := generateRandomElements(size)

	require.NotEmpty(t, data)
	require.Equal(t, size, len(data))

	empty := generateRandomElements(0)
	require.Nil(t, empty)
}

func TestMaximum(t *testing.T) {
	require.Equal(t, 0, maximum([]int{}))
	require.Equal(t, 42, maximum([]int{42}))
	require.Equal(t, -1, maximum([]int{-10, -5, -1, -20}))
	require.Equal(t, 5, maximum([]int{5, 5, 5, 5, 5}))
	require.Equal(t, 100, maximum([]int{1, 2, 3, 4, 100}))
	require.Equal(t, 569, maximum([]int{1, 5, 34, 57, 109, 234, 569, 12, 3, 478, 90, 0, 24, 240, 11}))

}

func TestMaxChunks(t *testing.T) {
	require.Equal(t, 0, maximum([]int{}))
	require.Equal(t, 42, maximum([]int{42}))
	require.Equal(t, -1, maximum([]int{-10, -5, -1, -20}))
	require.Equal(t, 5, maximum([]int{5, 5, 5, 5, 5}))
	require.Equal(t, 100, maximum([]int{1, 2, 3, 4, 100}))
	require.Equal(t, 569, maximum([]int{1, 5, 34, 57, 109, 234, 569, 12, 3, 478, 90, 0, 24, 240, 11}))
}
