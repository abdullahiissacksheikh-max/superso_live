package observer

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strings"
)

// Dir is the same-host transport: the authority spool and records directory.
type Dir struct {
	Spool, Records *os.Root
	Max            int
}

var offerName = regexp.MustCompile(`^[a-z][a-z-]{0,63}-[0-9a-f]{64}\.json$`)

func (d Dir) Offers(ctx context.Context) ([]Offer, error) {
	f, e := d.Spool.Open(".")
	if e != nil {
		return nil, e
	}
	defer f.Close()
	limit := d.Max
	if limit <= 0 || limit > 4096 {
		limit = 4096
	}
	entries, _ := f.ReadDir(limit)
	var out []Offer
	for _, ent := range entries {
		name := ent.Name()
		if !ent.Type().IsRegular() || !offerName.MatchString(name) {
			continue
		}
		raw, e := d.Spool.ReadFile(name)
		var o Offer
		if e != nil || len(raw) > 512<<10 || json.Unmarshal(raw, &o) != nil || o.Purpose+"-"+o.Binding+".json" != name {
			_ = d.Spool.Remove(name)
			continue
		}
		out = append(out, o)
	}
	return out, nil
}

func (d Dir) Done(ctx context.Context, o Offer) error {
	return d.Spool.Remove(o.Purpose + "-" + o.Binding + ".json")
}

// Publish replaces a record atomically (rename), never edits it in place.
func (d Dir) Publish(ctx context.Context, name string, record []byte) error {
	if !offerName.MatchString(name) || strings.Contains(name, "/") {
		return errors.New("name")
	}
	tmp := ".observer-" + name
	_ = d.Records.Remove(tmp)
	f, e := d.Records.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if e != nil {
		return e
	}
	_, we := f.Write(record)
	se := f.Sync()
	ce := f.Close()
	if we != nil || se != nil || ce != nil {
		_ = d.Records.Remove(tmp)
		return errors.New("write")
	}
	return d.Records.Rename(tmp, name)
}
