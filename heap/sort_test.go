package heap

import (
	"cmp"
	"testing"

	"github.com/dangdungcntt/dsa-go/utils"
	"github.com/stretchr/testify/require"
)

func TestSort(t *testing.T) {
	items := []int{1, 2, 4, 33}

	Sort(items, cmp.Less, utils.SwapFunc(items))

	require.Equal(t, []int{33, 4, 2, 1}, items)
}
