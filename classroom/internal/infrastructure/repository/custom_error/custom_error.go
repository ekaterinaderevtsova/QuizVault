package customerror

import (
	"classroom/internal/domain"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func HandleErrorWithContext(ctx context.Context, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.WrapError(ctx, err, domain.Conflict)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.WrapError(ctx, err, domain.NotFound)
	}
	return domain.WrapError(ctx, err, domain.InternalError)
}
