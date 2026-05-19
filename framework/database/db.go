package database

import (
	"github.com/carloshss0/video_encoder/domain"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/sqlite"
	_ "github.com/lib/pq"
)

func NewDbTest() (*gorm.DB, error) {

	return Connect(Config{
		Env:         EnvTest,
		DbTypeTest:  "sqlite3",
		DsnTest:     ":memory:",
		Debug:       true,
		AutoMigrate: true,
	})

}

func Connect(cfg Config) (*gorm.DB, error) {
	var (
		db     *gorm.DB
		err    error
		dbType string
		dsn    string
	)

	if cfg.Env == EnvTest {
		dbType = cfg.DbTypeTest
		dsn = cfg.DsnTest
	} else {
		dbType = cfg.DbType
		dsn = cfg.Dsn
	}

	db, err = gorm.Open(dbType, dsn)

	if err != nil {
		return nil, err
	}

	if cfg.Debug {
		db.LogMode(true)
	}

	if cfg.AutoMigrate {
		if err := db.AutoMigrate(&domain.Video{}, &domain.Job{}).Error; err != nil {
			return nil, err
		}

		if db.Dialect().GetName() != "sqlite3" {
			db.Model(domain.Job{}).AddForeignKey(
				"video_id", "videos(id)", "CASCADE", "CASCADE",
			)
		}
	}

	return db, nil
}
