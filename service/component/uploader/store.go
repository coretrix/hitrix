package uploader

import (
	tusd "github.com/tus/tusd/v2/pkg/handler"
)

type Store interface {
	UseIn(composer *tusd.StoreComposer)
}
