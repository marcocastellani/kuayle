package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

func (r *ClientRepository) ListDivisions(ctx context.Context, ws, client uuid.UUID) ([]domain.ClientDivision, error) {
	items := []domain.ClientDivision{}
	err := r.commercialTx(ctx, ws, uuid.Nil, "clients:read", func(tx *sqlx.Tx) error {
		return tx.SelectContext(ctx, &items, `SELECT id,name,description FROM commercial_divisions WHERE workspace_id=$1 AND client_id=$2 ORDER BY lower(name),id`, ws, client)
	})
	return items, err
}
func (r *ClientRepository) SaveDivision(ctx context.Context, ws, client uuid.UUID, item domain.ClientDivision, create bool) error {
	return r.commercialTx(ctx, ws, uuid.Nil, "clients:write", func(tx *sqlx.Tx) error {
		query := `UPDATE commercial_divisions SET name=$4,description=$5 WHERE workspace_id=$1 AND client_id=$2 AND id=$3 RETURNING id`
		if create {
			query = `INSERT INTO commercial_divisions(workspace_id,client_id,id,name,description)
   SELECT workspace_id,id,$3,$4,$5 FROM commercial_clients WHERE workspace_id=$1 AND id=$2 RETURNING id`
		}
		var id uuid.UUID
		return tx.GetContext(ctx, &id, query, ws, client, item.ID, item.Name, item.Description)
	})
}
func (r *ClientRepository) ListContacts(ctx context.Context, ws, client uuid.UUID) ([]domain.ClientContact, error) {
	items := []domain.ClientContact{}
	err := r.commercialTx(ctx, ws, uuid.Nil, "clients:read", func(tx *sqlx.Tx) error {
		return tx.SelectContext(ctx, &items, `SELECT id,division_id,first_name,last_name,role,email,phone FROM commercial_contacts WHERE workspace_id=$1 AND client_id=$2 ORDER BY lower(last_name),lower(first_name),id`, ws, client)
	})
	return items, err
}
func (r *ClientRepository) SaveContact(ctx context.Context, ws, client uuid.UUID, item domain.ClientContact, create bool) error {
	return r.commercialTx(ctx, ws, uuid.Nil, "clients:write", func(tx *sqlx.Tx) error {
		scope := ` AND ($4::uuid IS NULL OR EXISTS (SELECT 1 FROM commercial_divisions WHERE workspace_id=$1 AND client_id=$2 AND id=$4)) RETURNING id`
		query := `UPDATE commercial_contacts SET division_id=$4,first_name=$5,last_name=$6,role=$7,email=$8,phone=$9 WHERE workspace_id=$1 AND client_id=$2 AND id=$3`
		if create {
			query = `INSERT INTO commercial_contacts(workspace_id,client_id,id,division_id,first_name,last_name,role,email,phone)
    SELECT workspace_id,id,$3,$4,$5,$6,$7,$8,$9 FROM commercial_clients WHERE workspace_id=$1 AND id=$2`
		}
		var id uuid.UUID
		return tx.GetContext(ctx, &id, query+scope, ws, client, item.ID, item.DivisionID, item.FirstName, item.LastName, item.Role, item.Email, item.Phone)
	})
}
