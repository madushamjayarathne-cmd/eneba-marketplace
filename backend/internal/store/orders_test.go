package store_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/platform"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/store"
	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestVerifyKeyCipherAcceptsSeedKeyAndRejectsForeignKey(t *testing.T) {
	db := testutil.SeededDB(t)
	ctx := context.Background()

	matching, err := platform.NewKeyCipher(testutil.TestKey())
	require.NoError(t, err)
	require.NoError(t, store.NewOrderStore(db, matching).VerifyKeyCipher(ctx))

	foreign, err := platform.NewKeyCipher(bytes.Repeat([]byte("x"), 32))
	require.NoError(t, err)
	require.ErrorContains(t, store.NewOrderStore(db, foreign).VerifyKeyCipher(ctx), "KEY_ENCRYPTION_KEY")
}
