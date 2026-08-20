package audit

import (
	"errors"
	"example.com/observatory-notebook/internal/store"
)

func IsPersistenceConflict(err error) bool { return errors.Is(err, store.ErrConflict) }
