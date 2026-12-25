package locker

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/coretrix/trixorm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tusd "github.com/tus/tusd/v2/pkg/handler"
)

func testRedisLocker(t *testing.T, address, namespace string) *RedisLocker {
	t.Helper()

	registry := &trixorm.Registry{}
	registry.RegisterRedis(address, namespace, 0)
	validated, closeRegistry, err := registry.Validate()
	require.NoError(t, err)
	t.Cleanup(closeRegistry)

	return &RedisLocker{ormService: validated.CreateEngine()}
}

func TestRedisLockRequestsReleaseAcrossClients(t *testing.T) {
	server := miniredis.RunT(t)
	firstLocker := testRedisLocker(t, server.Addr(), "uploads")
	secondLocker := testRedisLocker(t, server.Addr(), "uploads")
	first, err := firstLocker.NewLock("same-upload")
	require.NoError(t, err)

	releaseRequested := make(chan struct{})

	require.NoError(t, first.Lock(context.Background(), func() { close(releaseRequested) }))
	defer func() { require.NoError(t, first.Unlock()) }()

	second, err := secondLocker.NewLock("same-upload")
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	acquired := make(chan error, 1)
	go func() { acquired <- second.Lock(ctx, nil) }()

	select {
	case <-releaseRequested:
	case <-ctx.Done():
		t.Fatal("contending client did not request release")
	}

	select {
	case err := <-acquired:
		t.Fatalf("second client acquired a lock before release: %v", err)
	default:
	}
	require.NoError(t, first.Unlock())
	require.NoError(t, <-acquired)
	require.NoError(t, second.Unlock())
}

func TestRedisLockCancellationDoesNotStealHeldLock(t *testing.T) {
	server := miniredis.RunT(t)
	locker := testRedisLocker(t, server.Addr(), "uploads")
	first, err := locker.NewLock("same-upload")
	require.NoError(t, err)
	require.NoError(t, first.Lock(context.Background(), nil))
	defer func() { require.NoError(t, first.Unlock()) }()

	second, err := locker.NewLock("same-upload")
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	assert.ErrorIs(t, second.Lock(ctx, nil), tusd.ErrLockTimeout)
	assert.True(t, server.Exists("uploads:tusd:upload:lock:same-upload"))
	require.NoError(t, first.Unlock())
	require.NoError(t, second.Lock(context.Background(), nil))
	require.NoError(t, second.Unlock())
}

func TestRedisLockNamespacesDoNotInterfere(t *testing.T) {
	server := miniredis.RunT(t)
	firstLocker := testRedisLocker(t, server.Addr(), "first")
	secondLocker := testRedisLocker(t, server.Addr(), "second")
	first, err := firstLocker.NewLock("same-upload")
	require.NoError(t, err)
	second, err := secondLocker.NewLock("same-upload")
	require.NoError(t, err)
	require.NoError(t, first.Lock(context.Background(), nil))
	defer func() { require.NoError(t, first.Unlock()) }()

	require.NoError(t, second.Lock(context.Background(), nil))
	require.NoError(t, second.Unlock())
}
