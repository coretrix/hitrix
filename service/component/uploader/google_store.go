package uploader

import (
	"github.com/tus/tusd/v2/pkg/gcsstore"
	tusd "github.com/tus/tusd/v2/pkg/handler"
)

type GoogleStore struct {
	store gcsstore.GCSStore
}

func (s *GoogleStore) UseIn(composer *tusd.StoreComposer) {
	s.store.UseIn(composer)
}
