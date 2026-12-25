package clock

import (
	"time"
)

type SysClock struct{}

func (c *SysClock) Now() time.Time {
	return time.Now().UTC().Truncate(time.Second)
}

func (c *SysClock) NowPointer() *time.Time {
	return new(time.Now().UTC().Truncate(time.Second))
}

func (c *SysClock) NowInLocation(loc *time.Location) time.Time {
	return c.Now().In(loc)
}

func (c *SysClock) NowInTimeZone() time.Time {
	return time.Now().UTC().Truncate(time.Second)
}
