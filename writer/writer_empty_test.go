package writer

import (
	"testing"

	"github.com/filecoin-project/go-commp-utils/v2/zerocomm"
	"github.com/filecoin-project/go-state-types/abi"
	"github.com/stretchr/testify/require"
)

func TestWriterEmptySum(t *testing.T) {
	w := &Writer{}
	res, err := w.Sum()
	require.NoError(t, err)
	require.Equal(t, int64(0), res.PayloadSize)
	require.Equal(t, abi.PaddedPieceSize(128), res.PieceSize)
	require.Equal(t, zerocomm.ZeroPieceCommitment(abi.PaddedPieceSize(128).Unpadded()).String(), res.PieceCID.String())
}
