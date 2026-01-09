package core

import (
	"sync"
)

var sqliteConfLoadOnce sync.Once

type sqliteCoreDB struct {
	File string `yaml:"file" mapstructure:"file" default:"./db/main.db"`
}
type sqliteDBURLParams struct {
	JournalMode       string `default:"WAL"`     // `yaml:"_journal_mode" mapstructure:"_journal_mode"`
	BusyTimeout       int    `default:"5000"`    // `yaml:"_busy_timeout" mapstructure:"_busy_timeout"`
	ForeignKeys       bool   `default:"true"`    // `yaml:"_foreign_keys" mapstructure:"_foreign_keys"`
	AutoVacuum        int    `default:"1"`       // `yaml:"_auto_vacuum" mapstructure:"_auto_vacuum"`
	Cache             string `default:"private"` // `yaml:"_cache" mapstructure:"_cache"`
	CaseSensitiveLike bool   `default:"false"`   // `yaml:"_case_sensitive_like" mapstructure:"_case_sensitive_like"`
}
type sqliteDBConfigParams struct {
	PrepareStmt            bool `yaml:"PrepareStmt" mapstructure:"PrepareStmt" default:"true"`
	DisableAutomaticPing   bool `yaml:"DisableAutomaticPing,omitempty" mapstructure:"DisableAutomaticPing,omitempty" default:"false"`
	SkipDefaultTransaction bool `yaml:"SkipDefaultTransaction,omitempty" mapstructure:"SkipDefaultTransaction,omitempty" default:"false"`
	DryRun                 bool `yaml:"DryRun,omitempty" mapstructure:"DryRun,omitempty" default:"false"`
}

type sqliteDB struct {
	DB             sqliteCoreDB         `yaml:"db" mapstructure:"db"`
	DBURLParams    sqliteDBURLParams    `yaml:"dbURLParams" mapstructure:"dbURLParams"`
	DBConfigParams sqliteDBConfigParams `yaml:"dbConfigParams" mapstructure:"dbConfigParams"`
}
