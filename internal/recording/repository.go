package recording

import "context"

type Repository interface {
	create(ctx context.Context, in RecordingInputParams) (Recording, error)
}
