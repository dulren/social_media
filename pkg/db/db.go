package db

import (
	"go/socialMedia/configs"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Db struct {
	*gorm.DB
}

func NewDb(conf *configs.Config) (*Db, error) {
	var (
		db  *gorm.DB
		err error
	)

	for i := 0; i < 10; i++ {
		db, err = gorm.Open(postgres.Open(conf.Db.Dsn), &gorm.Config{})
		if err == nil {
			return &Db{db}, nil // успех — выходим
		}
		time.Sleep(2 * time.Second)
	}
	return nil, err
}
