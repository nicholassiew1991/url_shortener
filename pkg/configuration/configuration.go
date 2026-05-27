package configuration

type Configuration interface {
	Get(key string) any
	GetInt(key string) int
	GetString(key string) string
}
