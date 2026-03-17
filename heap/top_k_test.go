package heap

import (
	"cmp"
	"testing"

	"github.com/dangdungcntt/dsa-go/utils"
	"github.com/stretchr/testify/require"
)

func TestTopK(t *testing.T) {
	items := []int{1, 2, 4, 33}
	k := 3

	result := TopK(items, k, cmp.Less)

	Sort(result, cmp.Less, utils.SwapFunc(result))

	require.Equal(t, []int{33, 4, 2}, result)
}
