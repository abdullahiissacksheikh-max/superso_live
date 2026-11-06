// Package migrations registers all media engine SQL migrations.
package migrations

import (
	_ "embed"

	"superso.io/core/internal/migrations"
)

//go:embed 001_media_core.sql
var m001 string

//go:embed 002_media_v2.sql
var m002 string

//go:embed 003_media_participants_v3.sql
var m003 string

//go:embed 004_media_enterprise.sql
var m004 string

//go:embed 005_media_voice_rooms.sql
var m005 string

//go:embed 006_media_collaboration.sql
var m006 string

//go:embed 007_media_stage_management.sql
var m007 string

//go:embed 008_media_permission_engine.sql
var m008 string

//go:embed 009_media_enterprise_v6.sql
var m009 string

//go:embed 010_media_enterprise_v7.sql
var m010 string

//go:embed 011_media_lifecycle_v9.sql
var m011 string

//go:embed 012_media_whiteboard_engine_v030.sql
var m012 string

//go:embed 013_media_feature_removal_cleanup.sql
var m013 string

//go:embed 014_media_platform_integrity.sql
var m014 string

// All contains every media module migration in dependency order.
var All = []migrations.Migration{
	{Name: "media_001", SQL: m001},
	{Name: "media_002", SQL: m002},
	{Name: "media_003", SQL: m003},
	{Name: "media_004", SQL: m004},
	{Name: "media_005", SQL: m005},
	{Name: "media_006", SQL: m006},
	{Name: "media_007", SQL: m007},
	{Name: "media_008", SQL: m008},
	{Name: "media_009", SQL: m009},
	{Name: "media_010", SQL: m010},
	{Name: "media_011", SQL: m011},
	{Name: "media_012", SQL: m012},
	{Name: "media_013", SQL: m013},
	{Name: "media_014", SQL: m014},
}
