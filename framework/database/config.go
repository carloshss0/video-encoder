package database

const (
	EnvDev  = "dev"
	EnvTest = "test"
)

type Config struct {
	Env         string
	DbType      string
	Dsn         string
	DbTypeTest  string
	DsnTest     string
	Debug       bool
	AutoMigrate bool
}
