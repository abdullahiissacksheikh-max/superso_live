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

//go:embed 015_media_relay_security.sql
var m015 string

//go:embed 016_media_track_drop_counter.sql
var m016 string

//go:embed 017_media_session_capability_snapshot.sql
var m017 string

//go:embed 018_media_usage_drop_counter.sql
var m018 string

//go:embed 019_media_participant_succession.sql
var m019 string

//go:embed 020_media_call_invites.sql
var m020 string

//go:embed 021_media_stage_grant_expiry.sql
var m021 string

//go:embed 022_media_budget_limit.sql
var m022 string

//go:embed 023_media_node_placement.sql
var m023 string

//go:embed 024_media_processing_jobs.sql
var m024 string

//go:embed 025_media_viewer_leases.sql
var m025 string

//go:embed 026_media_regional_scaling.sql
var m026 string

//go:embed 027_media_preferred_region.sql
var m027 string

//go:embed 028_media_e2ee.sql
var m028 string

//go:embed 029_media_rtmp.sql
var m029 string

//go:embed 030_media_ai.sql
var m030 string

//go:embed 031_media_sip.sql
var m031 string

//go:embed 032_worker_events.sql
var m032 string

//go:embed 033_worker_fanout.sql
var m033 string

//go:embed 034_transport_observed.sql
var m034 string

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
	{Name: "media_015", SQL: m015},
	{Name: "media_016", SQL: m016},
	{Name: "media_017", SQL: m017},
	{Name: "media_018", SQL: m018},
	{Name: "media_019", SQL: m019},
	{Name: "media_020", SQL: m020},
	{Name: "media_021", SQL: m021},
	{Name: "media_022", SQL: m022},
	{Name: "media_023", SQL: m023},
	{Name: "media_024", SQL: m024},
	{Name: "media_025", SQL: m025},
	{Name: "media_026", SQL: m026},
	{Name: "media_027", SQL: m027},
	{Name: "media_028", SQL: m028},
	{Name: "media_029", SQL: m029},
	{Name: "media_030", SQL: m030},
	{Name: "media_031", SQL: m031},
	{Name: "media_032", SQL: m032},
	{Name: "media_033", SQL: m033},
	{Name: "media_034", SQL: m034},
}
