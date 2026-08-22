package store

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS templates (
 id TEXT NOT NULL, version INTEGER NOT NULL, name TEXT NOT NULL, status TEXT NOT NULL,
 stages_json TEXT NOT NULL, created_at TEXT NOT NULL, PRIMARY KEY(id, version)
);
CREATE TABLE IF NOT EXISTS batches (
 id TEXT PRIMARY KEY, template_id TEXT NOT NULL, template_version INTEGER NOT NULL,
 status TEXT NOT NULL, started_at TEXT NOT NULL, latest_sample_at TEXT NOT NULL DEFAULT '',
 analysis_version INTEGER NOT NULL DEFAULT 0, released_report_id TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS samples (
 batch_id TEXT NOT NULL, sensor_id TEXT NOT NULL, sequence INTEGER NOT NULL,
 observed_at TEXT NOT NULL, temperature_c REAL NOT NULL, pressure_kpa REAL NOT NULL,
 valve_state TEXT NOT NULL, unit TEXT NOT NULL, deferred INTEGER NOT NULL DEFAULT 0,
 PRIMARY KEY(batch_id, sensor_id, sequence)
);
CREATE TABLE IF NOT EXISTS analyses (
 batch_id TEXT NOT NULL, version INTEGER NOT NULL, status TEXT NOT NULL,
 payload_json TEXT NOT NULL, created_at TEXT NOT NULL, PRIMARY KEY(batch_id, version)
);
CREATE TABLE IF NOT EXISTS reviews (
 id TEXT PRIMARY KEY, batch_id TEXT NOT NULL, sensor_id TEXT NOT NULL, reason TEXT NOT NULL,
 actor TEXT NOT NULL, status TEXT NOT NULL, created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS reports (
 id TEXT PRIMARY KEY, batch_id TEXT NOT NULL, analysis_version INTEGER NOT NULL,
 status TEXT NOT NULL, template_version INTEGER NOT NULL, summary TEXT NOT NULL, created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS audit_events (
 id INTEGER PRIMARY KEY AUTOINCREMENT, batch_id TEXT NOT NULL, action TEXT NOT NULL,
 detail TEXT NOT NULL, created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_samples_batch_time ON samples(batch_id, observed_at);
CREATE INDEX IF NOT EXISTS idx_audit_batch ON audit_events(batch_id, id);
`)
	return err
}
