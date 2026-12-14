package repository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

type ClientRepository struct{ db *sqlx.DB }

func NewClientRepository(db *sqlx.DB) *ClientRepository { return &ClientRepository{db: db} }
func (r *ClientRepository) List(ctx context.Context, ws uuid.UUID) ([]domain.Client, error) {
	tx, err := beginRoleChange(ctx, r.db, ws)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	ok, err := managementAllows(ctx, tx, ws, uuid.Nil, "clients:read")
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrRoleGrant
	}
	items := []domain.Client{}
	err = tx.SelectContext(ctx, &items, `SELECT id,name,active,code,vat_number,notes FROM commercial_clients WHERE workspace_id=$1 ORDER BY lower(name),id`, ws)
	if err != nil {
		return nil, err
	}
	return items, tx.Commit()
}
func (r *ClientRepository) Create(ctx context.Context, ws uuid.UUID, item domain.Client) error {
	tx, err := beginRoleChange(ctx, r.db, ws)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ok, err := managementAllows(ctx, tx, ws, uuid.Nil, "clients:write")
	if err != nil {
		return err
	}
	if !ok {
		return ErrRoleGrant
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO commercial_clients(id,workspace_id,name,active,code,vat_number,notes) VALUES ($1,$2,$3,$4,$5,$6,$7)`, item.ID, ws, item.Name, item.Active, item.Code, item.VATNumber, item.Notes)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *ClientRepository) Update(ctx context.Context, ws uuid.UUID, item domain.Client) error {
	tx, err := beginRoleChange(ctx, r.db, ws)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ok, err := managementAllows(ctx, tx, ws, uuid.Nil, "clients:write")
	if err != nil {
		return err
	}
	if !ok {
		return ErrRoleGrant
	}
	result, err := tx.ExecContext(ctx, `UPDATE commercial_clients SET name=$3,active=$4,code=$5,vat_number=$6,notes=$7 WHERE workspace_id=$1 AND id=$2`, ws, item.ID, item.Name, item.Active, item.Code, item.VATNumber, item.Notes)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return tx.Commit()
}
