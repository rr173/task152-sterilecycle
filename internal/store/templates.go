package store

import (
	"context"
	"encoding/json"
	"fmt"

	"sterilecycle/internal/model"
)

func (s *Store) CreateTemplate(ctx context.Context, t model.Template) error {
	payload, err := json.Marshal(t.Stages)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO templates(id,version,name,status,stages_json,created_at) VALUES(?,?,?,?,?,?)`,
		t.ID, t.Version, t.Name, t.Status, string(payload), nowText(t.CreatedAt))
	if err != nil {
		return fmt.Errorf("create template: %w", err)
	}
	return nil
}

func (s *Store) LatestTemplate(ctx context.Context, id string) (model.Template, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id,version,name,status,stages_json,created_at FROM templates WHERE id=? ORDER BY version DESC LIMIT 1`, id)
	return scanTemplate(row)
}

func (s *Store) GetTemplate(ctx context.Context, id string, version int) (model.Template, error) {
	if version == 0 {
		return s.LatestTemplate(ctx, id)
	}
	row := s.db.QueryRowContext(ctx, `SELECT id,version,name,status,stages_json,created_at FROM templates WHERE id=? AND version=?`, id, version)
	return scanTemplate(row)
}

func (s *Store) ListTemplates(ctx context.Context) ([]model.Template, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,version,name,status,stages_json,created_at FROM templates ORDER BY id,version`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Template
	for rows.Next() {
		t, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) ListTemplateVersions(ctx context.Context, id string) ([]model.Template, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,version,name,status,stages_json,created_at FROM templates WHERE id=? ORDER BY version DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Template
	for rows.Next() {
		item, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, notFound(fmt.Errorf("template %s", id))
	}
	return out, nil
}

func (s *Store) SetTemplateStatus(ctx context.Context, id string, version int, status model.TemplateStatus) error {
	r, err := s.db.ExecContext(ctx, `UPDATE templates SET status=? WHERE id=? AND version=?`, status, id, version)
	if err != nil {
		return err
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		return notFound(fmt.Errorf("template %s", id))
	}
	return nil
}

type rowScanner interface{ Scan(...any) error }

func scanTemplate(row rowScanner) (model.Template, error) {
	var t model.Template
	var raw, created string
	if err := row.Scan(&t.ID, &t.Version, &t.Name, &t.Status, &raw, &created); err != nil {
		return t, notFound(err)
	}
	if err := json.Unmarshal([]byte(raw), &t.Stages); err != nil {
		return t, err
	}
	var err error
	t.CreatedAt, err = parseTime(created)
	return t, err
}
