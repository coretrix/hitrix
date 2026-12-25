package locker

import (
	"context"
	"time"

	"github.com/coretrix/trixorm"
	tusd "github.com/tus/tusd/v2/pkg/handler"
)

type RedisLocker struct {
	ormService *trixorm.Engine
}

func (locker *RedisLocker) NewLock(id string) (tusd.Lock, error) {
	return &redisLock{id: id, redis: locker.ormService.GetRedis()}, nil
}

type redisLock struct {
	id          string
	redis       *trixorm.RedisCache
	redisLock   *trixorm.Lock
	releaseStop chan struct{}
}

func (lock *redisLock) Lock(ctx context.Context, requestRelease func()) error {
	acquisitionContext, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	releaseChannel := "tusd:upload:release:" + lock.id

	retry := time.NewTicker(50 * time.Millisecond)
	defer retry.Stop()

	for {
		if acquisitionContext.Err() != nil {
			return tusd.ErrLockTimeout
		}

		redisLock, obtained := lock.redis.GetLocker().ObtainContext(
			acquisitionContext, "tusd:upload:lock:"+lock.id, 24*time.Hour, 0,
		)
		if obtained {
			lock.redisLock = redisLock

			break
		}

		if _, err := lock.redis.PublishWithContext(acquisitionContext, releaseChannel, "release"); err != nil {
			if acquisitionContext.Err() != nil {
				return tusd.ErrLockTimeout
			}

			return err
		}

		select {
		case <-acquisitionContext.Done():
			return tusd.ErrLockTimeout
		case <-retry.C:
		}
	}

	if requestRelease == nil {
		return nil
	}

	subscription := lock.redis.Subscribe(releaseChannel)
	if _, err := subscription.Receive(acquisitionContext); err != nil {
		_ = subscription.Close()

		lock.redisLock.Release()
		lock.redisLock = nil

		return err
	}

	stop := make(chan struct{})
	lock.releaseStop = stop
	messages := subscription.Channel()

	go func() {
		defer func() { _ = subscription.Close() }()

		select {
		case <-stop:
		case _, open := <-messages:
			if open {
				requestRelease()
			}
		}
	}()

	return nil
}

func (lock *redisLock) Unlock() error {
	if lock.releaseStop != nil {
		close(lock.releaseStop)
		lock.releaseStop = nil
	}

	if lock.redisLock != nil {
		lock.redisLock.Release()
		lock.redisLock = nil
	}

	return nil
}
