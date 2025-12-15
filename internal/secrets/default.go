package secrets

import (
	"log/slog"

	config_secrets "github.com/UiP9AV6Y/go-config-secrets"
	"github.com/UiP9AV6Y/go-config-secrets/secretsdir"
	"github.com/UiP9AV6Y/go-config-secrets/secretsfunc"
)

func InitDefault(envPrefix string, logger *slog.Logger) {
	if envPrefix != "" {
		logger.Info("using environment variables as secret source", "prefix", envPrefix)
		config_secrets.SetDefault(secretsfunc.NewEnv(envPrefix))
	} else if m, err := secretsdir.NewSystemd(); err == nil {
		logger.Info("using SystemD credentials as secret source")
		config_secrets.SetDefault(m)
	} else if m, err := secretsdir.NewContainer(); err == nil {
		logger.Info("using container secrets as secret source")
		config_secrets.SetDefault(m)
	}
}
