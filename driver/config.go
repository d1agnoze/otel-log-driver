package driver

type loggerConfig struct {
	protocol string // e.g., "http", "grpc"
	endpoint string // e.g., "localhost:4317"
}

func (l *loggerConfig) validate() error {
	panic("NOT IMPLEMENTED")
}

func parseConfig(map[string]string) (*loggerConfig, error) {
	panic("NOT IMPLEMENTED")
}
