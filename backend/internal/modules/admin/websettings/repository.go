package websettings

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
)

var (
	ErrRevision     = errors.New("settings changed since you opened this editor; reload and try again")
	ErrNoPrevious   = errors.New("there is no previous published version")
	ErrUnknownAsset = errors.New("one or more uploaded images could not be found")
)

type Workspace struct {
	Draft     Settings          `json:"draft"`
	Published *Settings         `json:"published"`
	Previous  *Settings         `json:"previous"`
	Revision  int64             `json:"revision"`
	Assets    map[string]string `json:"assets"`
}

type PublicConfiguration struct {
	Settings Settings          `json:"settings"`
	Assets   map[string]string `json:"assets"`
}

type Repository struct{ DB *database.DB }

type queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func readWorkspace(row *sql.Row) (Workspace, error) {
	var d, p, prev []byte
	w := Workspace{Draft: Defaults()}
	if err := row.Scan(&d, &p, &prev, &w.Revision); err != nil {
		return Workspace{}, err
	}
	if d != nil {
		if err := json.Unmarshal(d, &w.Draft); err != nil {
			return Workspace{}, err
		}
	}
	for _, snapshot := range []struct {
		src  []byte
		dest **Settings
	}{{p, &w.Published}, {prev, &w.Previous}} {
		if snapshot.src == nil {
			continue
		}
		settings := Defaults()
		if err := json.Unmarshal(snapshot.src, &settings); err != nil {
			return Workspace{}, err
		}
		*snapshot.dest = &settings
	}
	return w, nil
}

func resolveAssets(ctx context.Context, db queryer, settings ...Settings) (map[string]string, error) {
	assets := make(map[string]string)
	unique := make(map[uuid.UUID]bool)
	for _, snapshot := range settings {
		for _, id := range snapshot.AssetIDs() {
			parsed, e := uuid.Parse(id)
			if e != nil {
				return nil, e
			}
			unique[parsed] = true
		}
	}
	if len(unique) == 0 {
		return assets, nil
	}
	ids := make([]uuid.UUID, 0, len(unique))
	for id := range unique {
		ids = append(ids, id)
	}
	rows, e := db.QueryContext(ctx, `SELECT id,url FROM website_login_assets WHERE id=ANY($1::uuid[])`, ids)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	for rows.Next() {
		var id, location string
		if e = rows.Scan(&id, &location); e != nil {
			return nil, e
		}
		assets[id] = location
	}
	return assets, rows.Err()
}

func fillAssets(ctx context.Context, db queryer, w *Workspace) error {
	snapshots := []Settings{w.Draft}
	for _, p := range []*Settings{w.Published, w.Previous} {
		if p != nil {
			snapshots = append(snapshots, *p)
		}
	}
	assets, e := resolveAssets(ctx, db, snapshots...)
	if e != nil {
		return e
	}
	w.Assets = assets
	return nil
}

const workspaceQuery = `SELECT draft,published,previous,revision FROM website_login_settings WHERE id=1`

func (r Repository) Get(ctx context.Context) (Workspace, error) {
	w, e := readWorkspace(r.DB.QueryRowContext(ctx, workspaceQuery))
	if e != nil {
		return Workspace{}, e
	}
	if e = fillAssets(ctx, r.DB, &w); e != nil {
		return Workspace{}, e
	}
	return w, nil
}

// PublishedSettings reads the live snapshot only, and never queries draft or history.
// The returned snapshot has private contact details removed.
func (r Repository) PublishedSettings(ctx context.Context) (Settings, error) {
	var raw []byte
	if e := r.DB.QueryRowContext(ctx, `SELECT published FROM website_login_settings WHERE id=1`).Scan(&raw); e != nil {
		return Settings{}, e
	}
	s := Defaults()
	if raw != nil {
		if e := json.Unmarshal(raw, &s); e != nil {
			return Settings{}, e
		}
	}
	return s.Public(), nil
}

func (r Repository) Public(ctx context.Context) (PublicConfiguration, error) {
	s, e := r.PublishedSettings(ctx)
	if e != nil {
		return PublicConfiguration{}, e
	}
	assets, e := resolveAssets(ctx, r.DB, s)
	if e != nil {
		return PublicConfiguration{}, e
	}
	return PublicConfiguration{Settings: s, Assets: assets}, nil
}

type Operation uint8

const (
	Save Operation = iota + 1
	Publish
	Discard
	Restore
)

func (r Repository) Update(ctx context.Context, operation Operation, revision int64, settings *Settings) (Workspace, error) {
	tx, e := r.DB.BeginTx(ctx, nil)
	if e != nil {
		return Workspace{}, e
	}
	defer tx.Rollback()
	w, e := readWorkspace(tx.QueryRowContext(ctx, workspaceQuery+` FOR UPDATE`))
	if e != nil {
		return Workspace{}, e
	}
	if revision != w.Revision {
		return Workspace{}, ErrRevision
	}
	switch operation {
	case Save, Publish:
		if settings == nil {
			return Workspace{}, fmt.Errorf("missing settings")
		}
		// Older clients omit the extension; preserve the draft extension rather
		// than erasing it on a legacy branding edit. Send {} to explicitly clear it.
		if settings.LogoDimensions == nil {
			settings.LogoDimensions = w.Draft.LogoDimensions
		}
		if settings.Favicon == nil {
			settings.Favicon = w.Draft.Favicon
		}
		if settings.Presentation == nil {
			settings.Presentation = w.Draft.Presentation
		}
		assets, e := resolveAssets(ctx, tx, *settings)
		if e != nil {
			return Workspace{}, e
		}
		for _, id := range settings.AssetIDs() {
			if assets[id] == "" {
				return Workspace{}, ErrUnknownAsset
			}
		}
		if id := settings.FaviconID(); id != "" && !IsFaviconAsset(assets[id]) {
			return Workspace{}, fmt.Errorf("%w: choose an image uploaded as a favicon", ErrUnknownAsset)
		}
		w.Draft = *settings
		if operation == Publish {
			w.Previous = w.Published
			live := *settings
			w.Published = &live
		}
	case Discard:
		w.Draft = Defaults()
		if w.Published != nil {
			w.Draft = *w.Published
		}
	case Restore:
		if w.Previous == nil {
			return Workspace{}, ErrNoPrevious
		}
		w.Previous, w.Published = w.Published, w.Previous
		w.Draft = *w.Published
	default:
		return Workspace{}, fmt.Errorf("invalid settings operation")
	}
	// These typed values contain only JSON-compatible fields.
	d, _ := json.Marshal(w.Draft)
	p, _ := json.Marshal(w.Published)
	prev, _ := json.Marshal(w.Previous)
	w.Revision++
	if _, e = tx.ExecContext(ctx, `UPDATE website_login_settings SET draft=$1,published=NULLIF($2::jsonb,'null'::jsonb),previous=NULLIF($3::jsonb,'null'::jsonb),revision=$4 WHERE id=1`, d, p, prev, w.Revision); e != nil {
		return Workspace{}, e
	}
	if e = fillAssets(ctx, tx, &w); e != nil {
		return Workspace{}, e
	}
	if e = tx.Commit(); e != nil {
		return Workspace{}, e
	}
	return w, nil
}
